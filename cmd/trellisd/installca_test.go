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
	"runtime"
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
