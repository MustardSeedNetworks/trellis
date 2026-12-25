// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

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
	served := ln.Fingerprint()
	_ = ln.Close()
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
func TestOperatorCommandDropsToTheOperator(t *testing.T) {
	cmd := operatorCommand(t.Context(), "/Users/op", 501, 20, "--receive-pair")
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
	cert, err := truststore.ValidateCertFile(filepath.Join(generatedPair(t), httpserver.DefaultCertFileName))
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
	old, err := truststore.ValidateCertFile(writeCert(t, renamed))
	if err != nil {
		t.Fatal(err)
	}
	if err := acceptTrellis(old); err != nil {
		t.Errorf("acceptTrellis refused a record from an earlier hostname: %v", err)
	}
}

// fakeSecurity puts a security(1) in front of macOS's own that keeps its
// certificates in store and writes down what changes them, so the computer's own
// trust store is neither read nor changed.
func fakeSecurity(t *testing.T) (store string, changes func() string) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	bin, store := t.TempDir(), t.TempDir()
	log := filepath.Join(bin, "log")
	script := `#!/bin/sh
verb=$1
for last; do :; done
case $verb in
find-certificate) exec cat "` + store + `"/*.pem ;;
add-trusted-cert) cp "$last" "` + store + `/added.pem" ;;
esac
echo "$verb" >>"` + log + `"
`
	if err := os.WriteFile(filepath.Join(bin, "security"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	chmod(t, filepath.Join(bin, "security"), 0o700)
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return store, func() string {
		data, _ := os.ReadFile(log)
		return strings.Join(strings.Fields(string(data)), " ")
	}
}

// The new certificate is trusted before the old one is removed: macOS asks for a
// password when the last trusted one goes, and nobody may be there to give it.
// One Trellis trusts for another account stays.
func TestTrustRecordedTrustsBeforeItRemoves(t *testing.T) {
	store, changes := fakeSecurity(t)
	dataDir, record := installedPair(t)
	other, _ := installedPair(t)
	for name, dir := range map[string]string{"old.pem": dataDir, "other.pem": other} {
		if err := os.WriteFile(filepath.Join(store, name), truststore.PEM(anchorOf(t, dir)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	renewed, _ := installedPair(t)

	var out bytes.Buffer
	if err := trustRecorded(t.Context(), &out, record, servedBy(t, renewed)); err != nil {
		t.Fatal(err)
	}
	if got, want := changes(), "add-trusted-cert remove-trusted-cert delete-certificate"; got != want {
		t.Errorf("changes to the trust store: %s; want %s", got, want)
	}
	if recorded, _, err := record.Read(acceptTrellis); err != nil || len(recorded) != 1 || !recorded[0].Equal(anchorOf(t, renewed)) {
		t.Errorf("the record names %d certificates, %v; want the new one", len(recorded), err)
	}
	if want := "Still trusted: SHA-256 " + truststore.Fingerprint(anchorOf(t, other)); !strings.Contains(out.String(), want) {
		t.Errorf("output lacks %q:\n%s", want, out.String())
	}
}

// Root removes what it recorded, whatever the operator's data directory holds.
func TestUninstallRecorded(t *testing.T) {
	store, changes := fakeSecurity(t)
	dataDir, record := installedPair(t)
	if err := os.WriteFile(filepath.Join(store, "old.pem"), truststore.PEM(anchorOf(t, dataDir)), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time nothing is recorded
		if err := uninstallRecorded(t.Context(), io.Discard, record); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := changes(), "remove-trusted-cert delete-certificate"; got != want {
		t.Errorf("changes to the trust store: %s; want %s", got, want)
	}
	if recorded, _, err := record.Read(acceptTrellis); err != nil || len(recorded) != 0 {
		t.Errorf("the record still names %d certificates, %v", len(recorded), err)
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

// installedPair is what an earlier package install left: the pair in the
// operator's data directory and root's record of its authority.
func installedPair(t *testing.T) (dataDir string, record truststore.Record) {
	t.Helper()
	// securedir follows no link; macOS's temp directory sits under one.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pair, err := readPair(generatedPair(t))
	if err != nil {
		t.Fatal(err)
	}
	dataDir = filepath.Join(dir, "Trellis")
	if err := receivePair(bytes.NewReader(pair), dataDir); err != nil {
		t.Fatal(err)
	}
	record = truststore.Record{Dir: filepath.Join(dir, "trust")}
	if err := record.Write([]*x509.Certificate{anchorOf(t, dataDir)}); err != nil {
		t.Fatal(err)
	}
	return dataDir, record
}

func servedBy(t *testing.T, dataDir string) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := printServed(&out, io.Discard, dataDir); err != nil {
		t.Fatalf("printServed: %v", err)
	}
	return out.Bytes()
}

func anchorOf(t *testing.T, dataDir string) *x509.Certificate {
	t.Helper()
	chain, err := parseChain(servedBy(t, dataDir))
	if err != nil {
		t.Fatal(err)
	}
	return httpserver.Anchor(chain)
}

func chmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// An upgrade over a pair that is recorded, still valid and trusted changes no
// byte of the pair or the record.
func TestKeepPairOnUpgrade(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the operator's half refuses root")
	}
	dataDir, record := installedPair(t)
	read := func() string {
		var all []byte
		for _, f := range []string{
			filepath.Join(dataDir, certDirName, httpserver.DefaultCertFileName),
			filepath.Join(dataDir, certDirName, httpserver.DefaultKeyFileName),
			filepath.Join(record.Dir, "trusted-root.crt"),
		} {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, b...)
		}
		return string(all)
	}
	before := read()
	served := func() ([]byte, error) { return servedBy(t, dataDir), nil }
	trusted := func(context.Context, string, string) bool { return true }

	var out bytes.Buffer
	kept, err := keepPair(t.Context(), &out, record, t.TempDir(), served, trusted)
	if err != nil || !kept {
		t.Fatalf("keepPair = %v, %v, want the pair kept", kept, err)
	}
	if read() != before {
		t.Error("keeping the pair changed it or its record")
	}
	if !strings.Contains(out.String(), "Kept Trellis's certificate") {
		t.Errorf("output = %q", out.String())
	}
}

// An old certificate whose trust could not be removed stays on the record next to
// the one Trellis serves, and does not cost the pair.
func TestKeepPairBesideAnOldCertificate(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the operator's half refuses root")
	}
	dataDir, record := installedPair(t)
	old, _ := installedPair(t)
	if err := record.Write([]*x509.Certificate{anchorOf(t, old), anchorOf(t, dataDir)}); err != nil {
		t.Fatal(err)
	}
	served := func() ([]byte, error) { return servedBy(t, dataDir), nil }
	trusted := func(context.Context, string, string) bool { return true }
	if kept, err := keepPair(t.Context(), io.Discard, record, t.TempDir(), served, trusted); err != nil || !kept {
		t.Errorf("keepPair = %v, %v, want the pair kept", kept, err)
	}
}

// Every pair that would not serve is replaced instead: none of these reaches
// the trust store.
func TestKeepPairReplacesWhatWouldNotServe(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the operator's half refuses root")
	}
	served := func(dataDir string) func() ([]byte, error) {
		return func() ([]byte, error) {
			var out bytes.Buffer
			err := printServed(&out, io.Discard, dataDir)
			return out.Bytes(), err
		}
	}
	keyIn := func(dataDir string) string {
		return filepath.Join(dataDir, certDirName, httpserver.DefaultKeyFileName)
	}
	keyMode := func(mode os.FileMode) func(*testing.T, string, truststore.Record) {
		return func(t *testing.T, dataDir string, _ truststore.Record) { chmod(t, keyIn(dataDir), mode) }
	}
	cases := map[string]func(t *testing.T, dataDir string, record truststore.Record){
		"nothing recorded": func(t *testing.T, _ string, record truststore.Record) {
			if err := record.Remove(); err != nil {
				t.Fatal(err)
			}
		},
		"another pair recorded": func(t *testing.T, _ string, record truststore.Record) {
			other, _ := installedPair(t)
			if err := record.Write([]*x509.Certificate{anchorOf(t, other)}); err != nil {
				t.Fatal(err)
			}
		},
		"for an earlier hostname": func(t *testing.T, _ string, record truststore.Record) {
			opts := certOptions()
			opts.DNSNames = []string{"localhost", "old-name.local"}
			old, err := httpserver.SelfSignedCertificate(opts)
			if err != nil {
				t.Fatal(err)
			}
			authority, err := x509.ParseCertificate(old.Certificate[1])
			if err != nil {
				t.Fatal(err)
			}
			if err := record.Write([]*x509.Certificate{authority}); err != nil {
				t.Fatal(err)
			}
		},
		"no key": func(t *testing.T, dataDir string, _ truststore.Record) {
			if err := os.Remove(keyIn(dataDir)); err != nil {
				t.Fatal(err)
			}
		},
		"a key of another pair": func(t *testing.T, dataDir string, _ truststore.Record) {
			other, _ := installedPair(t)
			if err := os.Rename(keyIn(other), keyIn(dataDir)); err != nil {
				t.Fatal(err)
			}
		},
		"a key others can read":  keyMode(0o644),
		"a key others can write": keyMode(0o666),
		"a folder others can write": func(t *testing.T, dataDir string, _ truststore.Record) {
			chmod(t, filepath.Join(dataDir, certDirName), 0o777)
		},
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			dataDir, record := installedPair(t)
			spoil(t, dataDir, record)
			trusted := func(context.Context, string, string) bool {
				t.Error("asked whether a pair that is not kept is trusted")
				return true
			}
			var log bytes.Buffer
			kept, err := keepPair(t.Context(), &log, record, t.TempDir(), served(dataDir), trusted)
			if err != nil || kept {
				t.Errorf("keepPair = %v, %v, want a new pair", kept, err)
			}
			if !strings.Contains(log.String(), "Making a new certificate for Trellis: ") {
				t.Errorf("the log gives no reason: %q", log.String())
			}
		})
	}
}

// An operator's process that fails or never answers costs the pair, and the
// installer's log says so.
func TestKeepPairWithoutAnAnswer(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the operator's half refuses root")
	}
	_, record := installedPair(t)
	served := func() ([]byte, error) { return nil, errors.New("no answer within 20s") }
	var log bytes.Buffer
	kept, err := keepPair(t.Context(), &log, record, t.TempDir(), served, nil)
	if err != nil || kept || !strings.Contains(log.String(), "no answer within 20s") {
		t.Errorf("keepPair = %v, %v, log %q", kept, err, log.String())
	}
}

// Trellis goes on serving a pair that covers more than this host needs, so it
// is kept while it is trusted; it cannot be trusted anew.
func TestKeepPairThatCoversMore(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the operator's half refuses root")
	}
	t.Setenv(envAddr, "192.0.2.10:8446")
	dataDir, record := installedPair(t)
	t.Setenv(envAddr, "")
	served := func() ([]byte, error) { return servedBy(t, dataDir), nil }
	for _, trusted := range []bool{true, false} {
		kept, err := keepPair(t.Context(), &bytes.Buffer{}, record, t.TempDir(), served,
			func(context.Context, string, string) bool { return trusted })
		if err != nil || kept != trusted {
			t.Errorf("trusted %v: keepPair = %v, %v", trusted, kept, err)
		}
	}
}

func TestKeepPairNearExpiry(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		left time.Duration
		want bool
	}{
		{-time.Hour, true},
		{29 * 24 * time.Hour, true},
		{31 * 24 * time.Hour, false},
	} {
		if got := dueForRenewal(&x509.Certificate{NotAfter: now.Add(tc.left)}, now); got != tc.want {
			t.Errorf("dueForRenewal with %v left = %v, want %v", tc.left, got, tc.want)
		}
	}
}

// Whoever can write root's record folder could choose what root trusts, so the
// install stops there.
func TestKeepPairStopsAtARecordOthersCanWrite(t *testing.T) {
	_, record := installedPair(t)
	chmod(t, record.Dir, 0o777)
	kept, err := keepPair(t.Context(), &bytes.Buffer{}, record, t.TempDir(), nil, nil)
	if err == nil || kept || !strings.Contains(err.Error(), "nothing was changed") {
		t.Errorf("keepPair = %v, %v, want it to stop", kept, err)
	}
}

func TestReadServed(t *testing.T) {
	for name, tc := range map[string]struct{ script, want, err string }{
		"prints":    {script: "echo served; echo reason >&2", want: "served\n"},
		"fails":     {script: "exit 3", err: "exit status 3"},
		"never end": {script: "exec sleep 60", err: "no answer within 20s"},
		"floods":    {script: "exec yes", err: "larger than a certificate"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			var log bytes.Buffer
			cmd := exec.CommandContext(ctx, "/bin/sh")
			cmd.Stdin = strings.NewReader(tc.script)
			got, err := readServed(ctx, cmd, &log)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Errorf("err = %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil || string(got) != tc.want || log.String() != "reason\n" {
				t.Errorf("got %q, log %q, %v", got, log.String(), err)
			}
		})
	}
}

// An operator's process cannot flood root's installer log or send it a
// terminal escape.
func TestOperatorLog(t *testing.T) {
	var out bytes.Buffer
	log := &operatorLog{w: &out, left: 20}
	for _, p := range []string{"one\x1b[2J\r\n", "two\u009b\x00\n", strings.Repeat("x", 100), "more"} {
		if n, err := log.Write([]byte(p)); n != len(p) || err != nil {
			t.Fatalf("Write(%q) = %d, %v", p, n, err)
		}
	}
	if want := "one[2J\ntwo\nxxxx"; out.String() != want {
		t.Errorf("log = %q, want %q", out.String(), want)
	}
}

// macOS itself judges the certificate Trellis serves. Trusting one changes the
// computer, so that half runs only where CI asks for it, on a runner.
func TestTrustedBySystem(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	dir := generatedPair(t)
	chainFile, err := readFileIn(dir, httpserver.DefaultCertFileName)
	if err != nil {
		t.Fatal(err)
	}
	chain, err := parseChain(chainFile)
	if err != nil {
		t.Fatal(err)
	}
	server, err := writeScratchCert(dir, "server", truststore.PEM(chain[0]))
	if err != nil {
		t.Fatal(err)
	}
	authority, err := writeScratchCert(dir, "authority", truststore.PEM(httpserver.Anchor(chain)))
	if err != nil {
		t.Fatal(err)
	}
	if trustedBySystem(t.Context(), server, authority) {
		t.Fatal("a certificate nobody trusted counts as trusted")
	}
	if os.Getenv("TRELLIS_TEST_TRUST_STORE") == "" {
		t.Skip("TRELLIS_TEST_TRUST_STORE is not set, so nothing is trusted here")
	}
	if out, err := exec.CommandContext(t.Context(), "sudo", "-n", "security", "add-trusted-cert", "-d", "-r", "trustRoot",
		"-k", "/Library/Keychains/System.keychain", authority).CombinedOutput(); err != nil {
		t.Fatalf("trust the authority: %v %s", err, out)
	}
	t.Cleanup(func() {
		// t.Context() is already done here.
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if out, err := exec.CommandContext(ctx, "sudo", "-n", "security", "remove-trusted-cert", "-d", authority).CombinedOutput(); err != nil {
			t.Errorf("the trust this test added stays: %v %s", err, out)
		}
		if trustedBySystem(ctx, server, authority) {
			t.Error("the certificate is still trusted after its trust was removed")
		}
	})
	if !trustedBySystem(t.Context(), server, authority) {
		t.Error("the certificate is not trusted after its authority was")
	}
}

// A certificate on the record that is not Trellis's own is named and has no
// say in whether the pair is kept.
func TestKeepPairBesideAForeignCertificate(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the operator's half refuses root")
	}
	foreign, err := httpserver.SelfSignedCertificate(httpserver.CertOptions{CommonName: "seed"})
	if err != nil {
		t.Fatal(err)
	}
	authority, err := x509.ParseCertificate(foreign.Certificate[len(foreign.Certificate)-1])
	if err != nil {
		t.Fatal(err)
	}
	dataDir, record := installedPair(t)
	served := func() ([]byte, error) { return servedBy(t, dataDir), nil }
	trusted := func(context.Context, string, string) bool { return true }
	for _, tc := range []struct {
		name string
		list []*x509.Certificate
		kept bool
		says string
	}{
		{"next to Trellis's", []*x509.Certificate{authority, anchorOf(t, dataDir)}, true, "Kept Trellis's certificate"},
		{"alone", []*x509.Certificate{authority}, false, "no earlier install trusted one"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := record.Write(tc.list); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			kept, err := keepPair(t.Context(), &out, record, t.TempDir(), served, trusted)
			if err != nil || kept != tc.kept {
				t.Errorf("keepPair = %v, %v, want kept %v", kept, err, tc.kept)
			}
			for _, want := range []string{"not Trellis's own; its trust is left as it is: SHA-256 " + truststore.Fingerprint(authority), tc.says} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output lacks %q:\n%s", want, out.String())
				}
			}
		})
	}
}
