// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
)

// None of these trusts anything: the trust-store path needs an administrator
// and would change the machine running the test. They cover what install-ca
// decides before it gets there.

func TestInstallCAArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"help", []string{"--help"}, exitOK},
		{"stray argument", []string{"now"}, exitUsage},
		{"unknown flag", []string{"--force"}, exitUsage},
		{"two actions", []string{"--uninstall", "--print-fingerprint"}, exitUsage},
		{"for-user with cert", []string{"--for-user", "op", "--cert", "x.crt"}, exitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := installCACommand(t.Context(), tt.args, &stdout, &stderr); got != tt.want {
				t.Errorf("install-ca %v = %d, want %d (stderr %q)", tt.args, got, tt.want, stderr.String())
			}
		})
	}
}

// The reason install-ca is offered at all must be what --help says, and it
// must send a browser user to the web UI's download, which needs no sudo.
func TestInstallCAHelpSaysWhy(t *testing.T) {
	var stdout, stderr bytes.Buffer
	installCACommand(t.Context(), []string{"--help"}, &stdout, &stderr)
	for _, want := range []string{"system\ntrust store", "Settings > Daemon > Trust this\ncertificate"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help does not say %q:\n%s", want, stdout.String())
		}
	}
}

// An uninstall has only the record to go by once the service has replaced its
// certificate.
func TestInstallCARecordsWhatTheServiceHadTrusted(t *testing.T) {
	opts, err := cliOptions(filepath.Join(t.TempDir(), httpserver.DefaultCertFileName))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"linux":   "/var/lib/trellis-trust",
		"windows": filepath.Join(os.Getenv("ProgramData"), "Trellis", "trust"),
	}[runtime.GOOS]
	if opts.Record.Dir != want {
		t.Errorf("record directory = %q, want %q", opts.Record.Dir, want)
	}
}

// A data directory that cannot be used is an error only for what needs the
// certificate: an uninstall ends the recorded trust without it.
func TestServiceCertificateOfARefusedDataDirectory(t *testing.T) {
	refused := errors.New("the data directory is refused")
	locator, source := serviceCertificate("", refused)
	if source == nil {
		t.Fatal("no source, so install-ca would look in the working directory")
	}
	opts := truststore.CAOptions{Product: "trellis", Locator: locator, Source: source, Cert: certOptions()}
	if err := truststore.PrintFingerprint(io.Discard, opts); !errors.Is(err, refused) || !strings.Contains(err.Error(), refused.Error()) {
		t.Errorf("PrintFingerprint = %v, want %v", err, refused)
	}
	if _, source = serviceCertificate(t.TempDir(), nil); source != nil {
		t.Error("a usable data directory has a source of its own")
	}
}

// Run as the operator, install-ca names the exact file for the sudo run,
// because sudo would resolve the data directory against root's home.
func TestInstallCAPrintsTheAdminCommandWithThePath(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("only an unprivileged macOS or Linux run prints the administrator command; this one would change the trust store")
	}
	dataDir := t.TempDir() + "/Application Support/Trellis"
	t.Setenv(envDataDir, dataDir)
	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatalf("listen (generates the certificate): %v", err)
	}
	_ = ln.Close()
	certPath := certLocator(dataDir).Resolve().CertPath
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "install-ca --cert '" + certPath + "'"},
		{[]string{"--uninstall"}, "install-ca --uninstall --cert '" + certPath + "'"},
	} {
		var out, errOut bytes.Buffer
		if code := installCACommand(t.Context(), tc.args, &out, &errOut); code != exitOK {
			t.Fatalf("install-ca %v exit %d: %s", tc.args, code, errOut.String())
		}
		if !strings.Contains(out.String(), tc.want) || !strings.Contains(out.String(), "sudo ") {
			t.Errorf("install-ca %v printed %q, want the sudo command carrying %q", tc.args, out.String(), tc.want)
		}
	}
}

// Before Trellis has ever started there is no certificate; the operator is
// told to start it, not handed a command that will fail.
func TestInstallCABeforeTheCertificateExists(t *testing.T) {
	t.Setenv(envDataDir, t.TempDir())
	var errOut bytes.Buffer
	if code := installCACommand(t.Context(), []string{"--print-fingerprint"}, &bytes.Buffer{}, &errOut); code != exitFailure {
		t.Fatalf("exit %d, want %d", code, exitFailure)
	}
	if !strings.Contains(errOut.String(), "start "+startHint) {
		t.Errorf("stderr %q, want the start-Trellis-first next step", errOut.String())
	}
}

// /__version and install-ca --print-fingerprint report the same digest, which
// is how an operator checks the certificate they trusted is the one served.
func TestServedFingerprintMatchesInstallCA(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	served := ln.Fingerprint()
	certFile := ""
	if runtime.GOOS == "windows" {
		// The temp directory is in a user's profile, and install-ca finds a
		// certificate by itself only where SYSTEM and Administrators alone can write.
		certFile = certLocator(dataDir).Resolve().CertPath
	}
	opts, err := caOptions(certFile)
	if err != nil {
		t.Fatal(err)
	}
	var printed bytes.Buffer
	if err := truststore.PrintFingerprint(&printed, opts); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(printed.String()) != served || served == "" {
		t.Errorf("install-ca prints %q, /__version would serve %q", printed.String(), served)
	}
}

func TestInstallCAWithACertificateOfTheOperators(t *testing.T) {
	servedDir, dataDir := t.TempDir(), t.TempDir()
	t.Setenv(envTLSCert, "")
	t.Setenv(envTLSKey, "")
	var fingerprint string
	for _, dir := range []string{dataDir, servedDir} {
		ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		fingerprint = ln.Fingerprint()
		_ = ln.Close()
	}
	served := certLocator(servedDir).Resolve().CertPath
	t.Setenv(envDataDir, dataDir)
	t.Setenv(envTLSCert, served)
	t.Setenv(envTLSKey, filepath.Join(filepath.Dir(served), httpserver.DefaultKeyFileName))

	var out, errOut bytes.Buffer
	if code := installCACommand(t.Context(), []string{"--print-fingerprint"}, &out, &errOut); code != exitOK || strings.TrimSpace(out.String()) != fingerprint {
		t.Errorf("exit %d, printed %q, want the served certificate's %s", code, &out, fingerprint)
	}
	errOut.Reset()
	code := installCACommand(t.Context(), []string{"--new-certificate"}, &out, &errOut)
	if code != exitFailure || !strings.Contains(errOut.String(), served) {
		t.Errorf("--new-certificate: exit %d, %q; want it refused, naming %s", code, &errOut, served)
	}
	for _, dir := range []string{dataDir, servedDir} {
		if _, err := os.Stat(certLocator(dir).Resolve().CertPath); err != nil {
			t.Errorf("--new-certificate deleted a certificate: %v", err)
		}
	}
}

// Anyone who can write to the certificate's directory could swap in one of
// their own, so install-ca trusts nothing from it. --cert is the operator's
// own choice of file and is not second-guessed.
func TestInstallCARefusesADirectoryOthersCanWriteTo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows directories have no group-write bit")
	}
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatal(err)
	}
	_ = ln.Close()
	certPath := certLocator(dataDir).Resolve().CertPath
	if err := os.Chmod(filepath.Dir(certPath), 0o770); err != nil { // #nosec G302 -- the loose mode is what is refused
		t.Fatal(err)
	}
	fingerprint := func(certFile string) error {
		opts, optsErr := caOptions(certFile)
		if optsErr != nil {
			t.Fatal(optsErr)
		}
		return truststore.PrintFingerprint(io.Discard, opts)
	}
	var refused *httpserver.UntrustedError
	if err := fingerprint(""); !errors.As(err, &refused) || !strings.Contains(err.Error(), serviceAccount+" service account") {
		t.Errorf("err = %v, want a refusal that names who may own the directory", err)
	}
	if err := fingerprint(certPath); err != nil {
		t.Errorf("--cert: %v", err)
	}
}

// A pair from before roots constrained its CA (an unconstrained
// CA:TRUE with keyCertSign) is replaced on the next start, so what install-ca
// finds afterwards can vouch only for Trellis's own names.
func TestListenReplacesAnUnconstrainedCertificate(t *testing.T) {
	dataDir := t.TempDir()
	dir := filepath.Join(dataDir, certDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	old := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "trellisd"},
		DNSNames:              hostNames(),
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, old, old, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPath := filepath.Join(dir, httpserver.DefaultCertFileName)
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, httpserver.DefaultKeyFileName),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}

	// install-ca refuses it outright: trusted, its key could vouch for any site.
	if _, err := checkTrustable(certPath); err == nil || !strings.Contains(err.Error(), "not safe to trust") {
		t.Errorf("checkTrustable accepted an unconstrained CA: %v", err)
	}

	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	_ = ln.Close()

	authority, err := truststore.ValidateCertFile(certPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(authority.Raw, der) {
		t.Fatal("the unconstrained certificate is still in place")
	}
	if !authority.PermittedDNSDomainsCritical || !authority.MaxPathLenZero {
		t.Errorf("replacement is not name-constrained: critical=%v maxPathLenZero=%v",
			authority.PermittedDNSDomainsCritical, authority.MaxPathLenZero)
	}

	// What replaced it is one install-ca accepts.
	if _, err := checkTrustable(certPath); err != nil {
		t.Errorf("checkTrustable refused the constrained replacement: %v", err)
	}
}

// Only the generated CA is ever trusted: a leaf is refused too, whatever it
// names.
func TestCheckTrustableRefusesALeaf(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "trellisd"}, DNSNames: []string{"localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "leaf.crt")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := checkTrustable(path); err == nil {
		t.Error("checkTrustable accepted a leaf")
	}
}

// A CA is trustable only as roots generates it for this host: one
// generated for other names is refused, even with the right common name.
func TestCheckTrustableNeedsThisHostsNames(t *testing.T) {
	if _, err := checkTrustable(writeCert(t, certOptions())); err != nil {
		t.Errorf("checkTrustable refused this host's certificate: %v", err)
	}
	other := certOptions()
	other.DNSNames = []string{"localhost", "bank.example"}
	if _, err := checkTrustable(writeCert(t, other)); err == nil {
		t.Error("checkTrustable accepted a CA constrained to another site")
	}
}

// A daemon bound to one routable address serves a certificate naming it, and
// install-ca, reading the same TRELLIS_ADDR, trusts exactly that certificate:
// the daemon and install-ca build their options from one function, so the
// address cannot drift between them. One generated for another address, or
// for this address when install-ca was not told about it, is refused.
func TestCheckTrustableFollowsTheBindAddress(t *testing.T) {
	t.Setenv(envAddr, "192.0.2.10:8446")
	served := certOptions()
	if len(served.IPAddresses) != 1 || !served.IPAddresses[0].Equal(net.ParseIP("192.0.2.10")) {
		t.Fatalf("IPAddresses = %v, want [192.0.2.10]", served.IPAddresses)
	}
	opts, err := caOptions(writeCert(t, served))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(opts.Cert.IPAddresses, served.IPAddresses, net.IP.Equal) {
		t.Errorf("install-ca expects %v, the daemon serves %v", opts.Cert.IPAddresses, served.IPAddresses)
	}
	if _, err := checkTrustable(writeCert(t, served)); err != nil {
		t.Errorf("checkTrustable refused the certificate for the bind address: %v", err)
	}

	elsewhere := certOptions()
	elsewhere.IPAddresses = []net.IP{net.ParseIP("192.0.2.99")}
	if _, err := checkTrustable(writeCert(t, elsewhere)); err == nil {
		t.Error("checkTrustable accepted a certificate for an address this host does not bind")
	}

	t.Setenv(envAddr, "")
	if _, err := checkTrustable(writeCert(t, served)); err == nil {
		t.Error("checkTrustable accepted a bind address install-ca was not told about")
	}
}

func TestCertIPAddresses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		addr string
		want string
	}{
		{"", ""},
		{"127.0.0.1:8446", ""},
		{"[::1]:8446", ""},
		{"0.0.0.0:8446", ""},
		{"[::]:8446", ""},
		{"224.0.0.1:8446", ""},
		{"trellis.local:8446", ""},
		{"not an address", ""},
		{"192.0.2.10:8446", "192.0.2.10"},
		{"[2001:db8::10]:8446", "2001:db8::10"},
	}
	for _, tt := range tests {
		got := certIPAddresses(tt.addr)
		switch {
		case tt.want == "" && got != nil:
			t.Errorf("certIPAddresses(%q) = %v, want none", tt.addr, got)
		case tt.want != "" && (len(got) != 1 || !got[0].Equal(net.ParseIP(tt.want))):
			t.Errorf("certIPAddresses(%q) = %v, want [%s]", tt.addr, got, tt.want)
		}
	}
}
