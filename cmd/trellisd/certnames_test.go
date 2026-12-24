// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
)

// bindAddresses is each way to say where trellisd listens, and whether other
// computers then reach it, by this host's name among others.
var bindAddresses = []struct {
	name, addr string
	reachable  bool
}{
	{"default", "", false},
	{"loopback", "127.0.0.1:8446", false},
	{"IPv6 loopback", "[::1]:8446", false},
	{"localhost", "localhost:8446", false},
	{"one fixed address", "192.0.2.10:8446", true},
	{"every IPv4 address", "0.0.0.0:8446", true},
	{"every IPv6 address", "[::]:8446", true},
	{"every address", ":8446", true},
}

// plantPair makes a data directory with a pair made for opts, as an earlier
// start left it, and returns its fingerprint too.
func plantPair(t *testing.T, opts httpserver.CertOptions) (dataDir, fingerprint string) {
	t.Helper()
	// securedir follows no link; macOS's temp directory sits under one.
	dataDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	loc := certLocator(dataDir).Resolve()
	if _, err := httpserver.EnsureCertificate(nil, loc.CertPath,
		filepath.Join(loc.Dir, httpserver.DefaultKeyFileName), opts); err != nil {
		t.Fatal(err)
	}
	return dataDir, generatedAnchor(dataDir)
}

func TestCertificateNamesTheHostOnlyWhenReachable(t *testing.T) {
	host, err := os.Hostname()
	if err != nil || host == "" || host == "localhost" {
		t.Skip("this computer has no name of its own")
	}
	for _, tt := range bindAddresses {
		want := []string{"localhost"}
		if tt.reachable {
			want = append(want, host)
		}
		if got := certDNSNames(tt.addr); !slices.Equal(got, want) {
			t.Errorf("%s: certDNSNames(%q) = %v, want %v", tt.name, tt.addr, got, want)
		}
	}
}

// A Mac's host name changes with the network. The certificate made under the
// earlier name stays unless other computers reach Trellis by the new one, and
// then the log says what happened and what to do.
func TestListenAfterTheHostNameChanged(t *testing.T) {
	if host, err := os.Hostname(); err != nil || host == "" || host == "localhost" {
		t.Skip("this computer has no name of its own")
	}
	for _, tt := range []struct {
		addr      string
		reachable bool
	}{
		{"127.0.0.1:0", false},
		{"[::1]:0", false},
		{"localhost:0", false},
		{"0.0.0.0:0", true},
		{"[::]:0", true},
		{":0", true},
	} {
		t.Run(tt.addr, func(t *testing.T) {
			dataDir, before := plantPair(t, earlierHost())

			var log bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			if after := listenOnce(t, tt.addr, dataDir); (after == before) == tt.reachable {
				t.Errorf("certificate kept = %v, want %v", after == before, !tt.reachable)
			}
			for _, want := range []string{"does not cover", "trellisd install-ca"} {
				if strings.Contains(log.String(), want) != tt.reachable {
					t.Errorf("log contains %q = %v, want %v:\n%s", want, !tt.reachable, tt.reachable, log.String())
				}
			}
		})
	}
}

// earlierHost is what Trellis generated under an earlier host name.
func earlierHost() httpserver.CertOptions {
	return httpserver.CertOptions{CommonName: "trellisd", DNSNames: []string{"localhost", "earlier-name.example"}}
}

// listenOnce starts the listener on addr and returns the fingerprint it serves.
func listenOnce(t *testing.T, addr, dataDir string) string {
	t.Helper()
	ln, err := listen(t.Context(), listenConfig{addr: addr, explicit: true, dataDir: dataDir})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Fingerprint()
}

// download asks the Trust this certificate route for certPath.
func download(t *testing.T, certPath string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	certificateHandler(certPath).ServeHTTP(rec,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, certificatePath+"?format=crt", nil))
	return rec
}

// A certificate that names an earlier host name, and that nobody trusts yet, is
// refused with a next step that works. A restart alone would not.
func TestEarlierHostNameAdvice(t *testing.T) {
	dataDir, before := plantPair(t, earlierHost())
	t.Setenv(envDataDir, dataDir)
	certPath := certLocator(dataDir).Resolve().CertPath
	const command = "trellisd install-ca --new-certificate"

	var stdout, stderr bytes.Buffer
	if code := installCACommand(t.Context(), []string{"--cert", certPath}, &stdout, &stderr); code != exitFailure {
		t.Fatalf("install-ca = %d, want a refusal: %s%s", code, &stdout, &stderr)
	}
	if got := stderr.String(); !strings.Contains(got, command) || strings.Contains(got, "so it replaces the certificate") {
		t.Errorf("install-ca's refusal does not name %q as the next step:\n%s", command, got)
	}
	if rec := download(t, certPath); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), command) {
		t.Errorf("download = %d %s, want a refusal that names %q", rec.Code, rec.Body, command)
	}

	if after := listenOnce(t, "127.0.0.1:0", dataDir); after != before {
		t.Fatal("a restart alone replaced the certificate")
	}
	if runtime.GOOS == "windows" {
		t.Skip("--new-certificate finds the certificate by itself, only where SYSTEM and Administrators alone can write; the temp directory is in a user's profile")
	}
	stderr.Reset()
	if code := installCACommand(t.Context(), []string{"--new-certificate"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("%s = %d: %s", command, code, &stderr)
	}
	if after := listenOnce(t, "127.0.0.1:0", dataDir); after == before {
		t.Fatal("the restart after --new-certificate kept the certificate")
	}
	if _, err := checkTrustable(certPath); err != nil {
		t.Errorf("the new certificate cannot be trusted: %v", err)
	}
	if rec := download(t, certPath); rec.Code != http.StatusOK {
		t.Errorf("download of the new certificate = %d %s", rec.Code, rec.Body)
	}
}

// Both forms Trellis generates can be trusted, whatever TRELLIS_ADDR says: the
// one for this computer alone, and the one with its name, which releases up to
// 0.31.0 always made. Nothing else can.
func TestTrustableCertificates(t *testing.T) {
	alone := httpserver.CertOptions{CommonName: "trellisd", DNSNames: []string{"localhost"}}
	named := alone
	named.DNSNames = hostNames()
	foreign := alone
	foreign.DNSNames = []string{"localhost", "bank.example"}
	otherAddress := named
	otherAddress.IPAddresses = []net.IP{net.IPv4(192, 0, 2, 10)}
	for name, tc := range map[string]struct {
		opts httpserver.CertOptions
		want bool
	}{
		"for this computer alone": {alone, true},
		"with this host's name":   {named, true},
		"with another name":       {foreign, false},
		"with another address":    {otherAddress, false},
	} {
		t.Run(name, func(t *testing.T) {
			dataDir, _ := plantPair(t, tc.opts)
			t.Setenv(envDataDir, dataDir)
			certPath := certLocator(dataDir).Resolve().CertPath
			if _, err := checkTrustable(certPath); (err == nil) != tc.want {
				t.Errorf("checkTrustable = %v, want accepted %v", err, tc.want)
			}
			files := []string{certPath}
			if runtime.GOOS != "windows" {
				// There install-ca finds a certificate by itself only where SYSTEM and
				// Administrators alone can write, which the temp directory is not.
				files = append(files, "")
			}
			for _, file := range files {
				opts, err := caOptions(file)
				if err != nil {
					t.Fatal(err)
				}
				cert, err := truststore.ValidateCertFile(certPath)
				if err != nil {
					t.Fatal(err)
				}
				if err := httpserver.CheckTrustAnchor(cert, opts.Cert); (err == nil) != tc.want {
					t.Errorf("caOptions(%q): %v, want accepted %v", file, err, tc.want)
				}
			}
			rec := download(t, certPath)
			if (rec.Code == http.StatusOK) != tc.want {
				t.Errorf("download = %d %s, want offered %v", rec.Code, rec.Body, tc.want)
			}
		})
	}
}
