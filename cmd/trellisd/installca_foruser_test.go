// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"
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
	served, err := servedFingerprint(dataDir)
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

// Root's record of what it trusted lives in a directory only root can write;
// anything else is refused, since upgrade and uninstall act on those bytes.
func TestTrustRecordsMustBeRootsAlone(t *testing.T) {
	dir := t.TempDir()
	if os.Geteuid() == 0 {
		// Root owns it here, so make it writable by others instead.
		f, err := os.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		chmodErr := f.Chmod(0o777)
		_ = f.Close()
		if chmodErr != nil {
			t.Fatal(chmodErr)
		}
	}
	if _, err := openTrustRecords(dir); err == nil {
		t.Fatal("openTrustRecords accepted a directory root does not own alone")
	}
}

// The record is root's own copy of the trusted bytes, replacing an older one.
func TestWriteRecordKeepsTheTrustedBytes(t *testing.T) {
	scratch := generatedPair(t)
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if err := root.WriteFile("trusted-op.crt", []byte("older"), 0o644); err != nil {
		t.Fatal(err)
	}
	certPath := filepath.Join(scratch, httpserver.DefaultCertFileName)
	if err := writeRecord(root, "trusted-op.crt", certPath); err != nil {
		t.Fatalf("writeRecord: %v", err)
	}
	want, _ := os.ReadFile(certPath)
	got, _ := os.ReadFile(filepath.Join(dir, "trusted-op.crt"))
	if !bytes.Equal(got, want) {
		t.Error("the record does not hold the trusted certificate")
	}
}

func TestInstallForUserNeedsRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root")
	}
	err := installForUser(t.Context(), &bytes.Buffer{}, "nobody")
	if err == nil || !strings.Contains(err.Error(), "as yourself") {
		t.Errorf("err = %v, want the run-it-as-yourself next step", err)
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
