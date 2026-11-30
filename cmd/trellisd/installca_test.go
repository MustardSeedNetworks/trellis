// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"strings"
	"testing"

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

// The reason install-ca is offered at all must be what --help leads with.
func TestInstallCAHelpSaysWhy(t *testing.T) {
	var stdout, stderr bytes.Buffer
	installCACommand(t.Context(), []string{"--help"}, &stdout, &stderr)
	if !strings.Contains(stdout.String(), "Lets your browser open Trellis without a security warning") {
		t.Errorf("help does not say why:\n%s", stdout.String())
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

	served, err := servedFingerprint(dataDir)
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
