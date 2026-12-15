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
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"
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
		{"service with for-user", []string{"--service", "--for-user", "op"}, exitUsage},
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

func TestNeedsAdminCommand(t *testing.T) {
	tests := []struct {
		goos     string
		euid     int
		certFile string
		want     bool
	}{
		{"darwin", 501, "", true},
		{"linux", 1000, "", true},
		{"darwin", 0, "", false},
		{"linux", 1000, "/x/server.crt", false},
		{"windows", -1, "", false},
	}
	for _, tt := range tests {
		if got := needsAdminCommand(tt.goos, tt.euid, tt.certFile); got != tt.want {
			t.Errorf("needsAdminCommand(%s, %d, %q) = %v, want %v", tt.goos, tt.euid, tt.certFile, got, tt.want)
		}
	}
}

// Run as the operator, install-ca names the exact file for the sudo run,
// because sudo would resolve the data directory against root's home.
func TestInstallCAPrintsTheAdminCommandWithThePath(t *testing.T) {
	dataDir := t.TempDir() + "/Application Support/Trellis"
	t.Setenv(envDataDir, dataDir)
	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatalf("listen (generates the certificate): %v", err)
	}
	_ = ln.Close()
	opts, err := caOptions("")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := printAdminCommand(&out, opts, false); err != nil {
		t.Fatalf("printAdminCommand: %v", err)
	}
	certPath := certLocator(dataDir).Resolve().CertPath
	if want := "install-ca --cert " + shellQuote(certPath); !strings.Contains(out.String(), want) {
		t.Errorf("output %q does not carry %q", out.String(), want)
	}
	if !strings.Contains(out.String(), "sudo ") {
		t.Errorf("output %q does not say to use sudo", out.String())
	}

	out.Reset()
	if err := printAdminCommand(&out, opts, true); err != nil || !strings.Contains(out.String(), "install-ca --uninstall --cert") {
		t.Errorf("uninstall command = %q (%v)", out.String(), err)
	}
}

// Before Trellis has ever started there is no certificate; the operator is
// told to start it, not handed a sudo command that will fail.
func TestInstallCABeforeTheCertificateExists(t *testing.T) {
	t.Setenv(envDataDir, t.TempDir())
	opts, err := caOptions("")
	if err != nil {
		t.Fatal(err)
	}
	err = printAdminCommand(&bytes.Buffer{}, opts, false)
	if err == nil || !strings.Contains(err.Error(), "start "+startHint) {
		t.Errorf("err = %v, want the start-Trellis-first next step", err)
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

	served, err := servedFingerprint(servedCertPath(dataDir))
	if err != nil {
		t.Fatalf("servedFingerprint: %v", err)
	}
	opts, err := caOptions("")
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

func TestShellQuote(t *testing.T) {
	tests := map[string]string{
		"/usr/local/bin/trellisd": "/usr/local/bin/trellisd",
		"/Users/op/Library/Application Support/Trellis/certs/server.crt": "'/Users/op/Library/Application Support/Trellis/certs/server.crt'",
		"/tmp/it's": `'/tmp/it'\''s'`,
	}
	for in, want := range tests {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

// A pair from before foundation constrained its CA (an unconstrained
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
		DNSNames:              certDNSNames(),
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
	if err := checkTrustable(certPath); err == nil || !strings.Contains(err.Error(), "not safe to trust") {
		t.Errorf("checkTrustable accepted an unconstrained CA: %v", err)
	}

	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	_ = ln.Close()

	raw, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(raw)
	served, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(served.Raw, der) {
		t.Fatal("the unconstrained certificate is still in place")
	}
	if !served.PermittedDNSDomainsCritical || !served.MaxPathLenZero {
		t.Errorf("replacement is not name-constrained: critical=%v maxPathLenZero=%v",
			served.PermittedDNSDomainsCritical, served.MaxPathLenZero)
	}

	// What replaced it is one install-ca accepts.
	if err := checkTrustable(certPath); err != nil {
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
	if err := checkTrustable(path); err == nil {
		t.Error("checkTrustable accepted a leaf")
	}
}

// A CA is trustable only as foundation generates it for this host: one
// generated for other names is refused, even with the right common name.
func TestCheckTrustableNeedsThisHostsNames(t *testing.T) {
	write := func(opts httpserver.CertOptions) string {
		pair, err := httpserver.SelfSignedCertificate(opts)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "server.crt")
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]}), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if err := checkTrustable(write(certOptions())); err != nil {
		t.Errorf("checkTrustable refused this host's certificate: %v", err)
	}
	other := certOptions()
	other.DNSNames = []string{"localhost", "bank.example"}
	if err := checkTrustable(write(other)); err == nil {
		t.Error("checkTrustable accepted a CA constrained to another site")
	}
}
