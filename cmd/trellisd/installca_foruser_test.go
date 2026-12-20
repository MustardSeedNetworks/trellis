// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
)

// generatedPair is a pair from the daemon's own certificate options, in a
// fresh directory, as --for-user's root half generates it.
func generatedPair(t *testing.T) string {
	t.Helper()
	scratch := t.TempDir()
	if _, err := httpserver.EnsureCertificate(nil,
		filepath.Join(scratch, httpserver.DefaultCertFileName),
		filepath.Join(scratch, httpserver.DefaultKeyFileName), certOptions()); err != nil {
		t.Fatal(err)
	}
	return scratch
}

// The operator's half stores the pair intact and private, and their daemon
// then serves exactly that certificate rather than replacing it: the trusted
// fingerprint is the served one.
func TestReceivePairIsWhatTheDaemonServes(t *testing.T) {
	scratch := generatedPair(t)
	pair, err := readPair(scratch)
	if err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(t.TempDir(), "Trellis")

	if err := receivePair(bytes.NewReader(pair), dataDir); err != nil {
		t.Fatalf("receivePair: %v", err)
	}
	for _, d := range []string{dataDir, filepath.Join(dataDir, certDirName)} {
		if info, err := os.Stat(d); err != nil || info.Mode().Perm() != 0o700 {
			t.Errorf("%s is not private: %v %v", d, info.Mode().Perm(), err)
		}
	}
	for _, f := range []string{httpserver.DefaultCertFileName, httpserver.DefaultKeyFileName} {
		info, err := os.Stat(filepath.Join(dataDir, certDirName, f))
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v, want 0600", f, info.Mode().Perm(), err)
		}
	}

	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatalf("listen over the received pair: %v", err)
	}
	_ = ln.Close()
	served, err := servedFingerprint(servedCertPath(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	opts, err := caOptions(filepath.Join(scratch, httpserver.DefaultCertFileName))
	if err != nil {
		t.Fatal(err)
	}
	var printed bytes.Buffer
	if err := truststore.PrintFingerprint(&printed, opts); err != nil {
		t.Fatal(err)
	}
	if trusted := strings.TrimSpace(printed.String()); served != trusted {
		t.Errorf("the daemon serves %s, root trusted %s: the pair was regenerated", served, trusted)
	}
}

// A link the operator planted where the certificate goes is replaced, not
// written through: the write lands in a new file renamed over the name.
func TestReceivePairReplacesAPlantedLink(t *testing.T) {
	pair, err := readPair(generatedPair(t))
	if err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	dir := filepath.Join(dataDir, certDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dir, httpserver.DefaultCertFileName)); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(victim, filepath.Join(dir, httpserver.DefaultKeyFileName)); err != nil {
		t.Fatal(err)
	}

	if err := receivePair(bytes.NewReader(pair), dataDir); err != nil {
		t.Fatalf("receivePair: %v", err)
	}
	if got, _ := os.ReadFile(victim); string(got) != "untouched" {
		t.Errorf("the link target was written: %q", got)
	}
	if info, _ := os.Lstat(filepath.Join(dir, httpserver.DefaultCertFileName)); info.Mode()&os.ModeSymlink != 0 {
		t.Error("the certificate is still the planted link")
	}
}

func TestReceivePairRefusesGarbage(t *testing.T) {
	if err := receivePair(strings.NewReader("not pem"), t.TempDir()); err == nil {
		t.Error("receivePair accepted input with no PEM pair")
	}
}

// The operator's half runs as the operator, with their home and nothing else
// of root's environment.
func TestReceivePairCommandDropsToTheOperator(t *testing.T) {
	cmd := receivePairCommand(t.Context(), "/Users/op", 501, 20)
	cred := cmd.SysProcAttr.Credential
	if cred == nil || cred.Uid != 501 || cred.Gid != 20 {
		t.Fatalf("credential = %+v, want uid 501 gid 20", cred)
	}
	if strings.Join(cmd.Env, " ") != "HOME=/Users/op PATH=/usr/bin:/bin" {
		t.Errorf("env = %v, want only HOME and PATH", cmd.Env)
	}
	if got := strings.Join(cmd.Args[1:], " "); got != "install-ca --receive-pair" {
		t.Errorf("args = %q", got)
	}
}

// Root removes trust only for a recorded certificate that is Trellis's own:
// the daemon's common name and name-constrained. Anything else in the record
// is refused, so a planted record cannot aim root's removal elsewhere.
func TestAcceptTrellis(t *testing.T) {
	own, err := readFileIn(generatedPair(t), httpserver.DefaultCertFileName)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(own)
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := acceptTrellis(cert); err != nil {
		t.Errorf("acceptTrellis refused Trellis's own certificate: %v", err)
	}
	other := *cert
	other.Subject.CommonName = "seed"
	if err := acceptTrellis(&other); err == nil {
		t.Error("acceptTrellis accepted another product's certificate")
	}
	loose := *cert
	loose.PermittedDNSDomainsCritical = false
	if err := acceptTrellis(&loose); err == nil {
		t.Error("acceptTrellis accepted an unconstrained CA")
	}
	// A record made before the hostname changed is still Trellis's own, so
	// its trust is still removed.
	renamed := certOptions()
	renamed.DNSNames = []string{"localhost", "old-name.local"}
	pair, err := httpserver.SelfSignedCertificate(renamed)
	if err != nil {
		t.Fatal(err)
	}
	old, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := acceptTrellis(old); err != nil {
		t.Errorf("acceptTrellis refused a record from an earlier hostname: %v", err)
	}
}

// Fail closed: a record that is not Trellis's own stops the install before
// anything is trusted, and the record is left as it was.
func TestTrustRecordedFailsClosedOnAForeignRecord(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	record := truststore.Record{Dir: dir}
	foreign, err := httpserver.SelfSignedCertificate(httpserver.CertOptions{CommonName: "seed"})
	if err != nil {
		t.Fatal(err)
	}
	foreignPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: foreign.Certificate[0]})
	if err := record.Write(foreignPEM); err != nil {
		t.Fatal(err)
	}
	own, err := readFileIn(generatedPair(t), httpserver.DefaultCertFileName)
	if err != nil {
		t.Fatal(err)
	}

	err = trustRecorded(t.Context(), &bytes.Buffer{}, record, own)
	if err == nil || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("trustRecorded over a foreign record = %v, want it to stop", err)
	}
	if _, _, found, readErr := record.Read(func(*x509.Certificate) error { return nil }); !found || readErr != nil {
		t.Errorf("the old record was not kept (found=%v, %v)", found, readErr)
	}
}

func TestUninstallForUserNeedsRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root")
	}
	if err := uninstallForUser(t.Context(), &bytes.Buffer{}, "nobody"); err == nil {
		t.Error("uninstallForUser ran without root")
	}
}

// With no record there is nothing to remove, and no error.
func TestUntrustRecordedWithNoRecord(t *testing.T) {
	// securedir follows no link; macOS's temp directory sits under one.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := untrustRecorded(t.Context(), &bytes.Buffer{}, truststore.Record{Dir: dir}, t.TempDir()); err != nil {
		t.Errorf("untrustRecorded with no record: %v", err)
	}
}

func TestInstallForUserNeedsRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root")
	}
	want := "as yourself"
	if runtime.GOOS != "darwin" {
		want = "macOS installer"
	}
	err := installForUser(t.Context(), &bytes.Buffer{}, "nobody")
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want it to say %q", err, want)
	}
}

func TestReceivePairRefusesRoot(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("only meaningful as root")
	}
	if err := receivePair(strings.NewReader(""), t.TempDir()); err == nil {
		t.Error("receivePair ran as root")
	}
}
