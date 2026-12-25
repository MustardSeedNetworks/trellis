// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// The certificate directory is <data dir>/certs however the daemon was
// started, and never the working directory: a Finder launch runs in "/", a
// Windows service in System32, and a stray ./certs there must not be served.
func TestCertLocatorResolvesUnderTheDataDir(t *testing.T) {
	cwd := t.TempDir()
	planted := filepath.Join(cwd, "certs")
	if err := os.MkdirAll(planted, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(planted, httpserver.DefaultCertFileName), []byte("planted"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)

	base := t.TempDir()
	tests := []struct {
		mode    string
		dataDir string
	}{
		{"TRELLIS_DATA_DIR", filepath.Join(base, "explicit")},
		{"per-user default", filepath.Join(base, "Library", "Application Support", "Trellis")},
		{"Windows service", filepath.Join(base, "ProgramData", "Trellis", "data")},
		{"unclean path", filepath.Join(base, "a", "..", "b") + string(filepath.Separator)},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			loc := certLocator(tt.dataDir).Resolve()
			want := filepath.Join(filepath.Clean(tt.dataDir), certDirName)
			if loc.Dir != want {
				t.Errorf("Dir = %s, want %s", loc.Dir, want)
			}
			if loc.Source != httpserver.SourceDirFlag {
				t.Errorf("Source = %q, want the explicit directory rule", loc.Source)
			}
			if strings.HasPrefix(loc.Dir, cwd) {
				t.Errorf("resolved into the working directory: %s", loc.Dir)
			}
		})
	}
}

// A port an operator named that something else holds is reported with the
// address, so they know which program to quit.
func TestListenNamesAnExplicitPortInUse(t *testing.T) {
	port := freeRange(t, 1)
	hold(t, port)
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))

	_, err := listen(t.Context(), listenConfig{addr: addr, explicit: true, dataDir: t.TempDir()})
	e, ok := apierr.As(err)
	if !ok || e.Code != apierr.AddressConflict {
		t.Fatalf("err = %v, want an address_conflict", err)
	}
	if !strings.Contains(e.Message, strconv.Itoa(port)) || e.Hint == "" {
		t.Errorf("message %q / hint %q, want the port and a next step", e.Message, e.Hint)
	}
}

// The default address walks ten ports; when all ten are taken the operator is
// told which range and how to pick another.
func TestListenNamesTheDefaultPortRangeInUse(t *testing.T) {
	port := freeRange(t, httpserver.MaxPortOffset+1)
	for offset := range httpserver.MaxPortOffset + 1 {
		hold(t, port+offset)
	}

	_, err := listen(t.Context(), listenConfig{addr: net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), dataDir: t.TempDir()})
	e, ok := apierr.As(err)
	if !ok || e.Code != apierr.AddressConflict {
		t.Fatalf("err = %v, want an address_conflict", err)
	}
	if !strings.Contains(e.Message, strconv.Itoa(port)) || !strings.Contains(e.Hint, envAddr) {
		t.Errorf("message %q / hint %q, want the port and %s", e.Message, e.Hint, envAddr)
	}
}

// A certificate and key that are not a pair are the operator's two files, and
// the error says so by name rather than as a listener that failed.
func TestListenNamesAMismatchedTLSPair(t *testing.T) {
	dir := t.TempDir()
	certA, _ := pemPair(t)
	_, keyB := pemPair(t)
	certFile, keyFile := filepath.Join(dir, "a.crt"), filepath.Join(dir, "b.key")
	if err := os.WriteFile(certFile, certA, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, keyB, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envTLSCert, certFile)
	t.Setenv(envTLSKey, keyFile)

	_, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: t.TempDir()})
	e, ok := apierr.As(err)
	if !ok || e.Code != apierr.ConfigInvalid {
		t.Fatalf("err = %v, want config_invalid", err)
	}
	for _, want := range []string{certFile, keyFile} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("message %q does not name %s", e.Message, want)
		}
	}
	if !strings.Contains(e.Hint, envTLSCert) {
		t.Errorf("hint %q does not say which setting to fix", e.Hint)
	}
}

func pemPair(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	cert, err := httpserver.SelfSignedCertificate(httpserver.CertOptions{CommonName: "test"})
	if err != nil {
		t.Fatal(err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
	keyDER, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	return certPEM, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
}

func TestStartFailure(t *testing.T) {
	t.Parallel()
	const logFile = "/Users/op/Library/Logs/Trellis/trellisd.log"
	tests := []struct {
		name     string
		err      error
		code     apierr.Code
		inMsg    string
		inHint   string
		inStderr string
	}{
		{
			name: "an operator error is shown as it is",
			err:  apierr.New(apierr.ConfigInvalid, "TRELLIS_TLS_CERT and TRELLIS_TLS_KEY must be set together.", "Set both."),
			code: apierr.ConfigInvalid, inMsg: "must be set together", inHint: "Set both.",
			inStderr: "Next step: Set both.",
		},
		{
			name: "an OS condition is classified",
			err: &net.OpError{Op: "listen", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8446},
				Err: errors.New("bind: address already in use")},
			code: apierr.AddressConflict, inMsg: "127.0.0.1:8446", inHint: "8446",
		},
		{
			name: "surveys a later version changed, with the copy to go back to",
			err:  fmt.Errorf("open: %w", &survey.NewerError{Schema: 8, Known: 7, Copy: "/data/surveys.db.before-upgrade-7-to-8-x.db"}),
			code: apierr.Precondition, inMsg: "schema 8, and this version reads up to 7",
			inHint:   `trellisd restore "/data/surveys.db.before-upgrade-7-to-8-x.db"`,
			inStderr: "What you surveyed since is not in it.",
		},
		{
			name: "surveys a later version changed, without a copy",
			err:  &survey.NewerError{Schema: 8, Known: 7},
			code: apierr.Precondition, inMsg: "left them as they are", inHint: "a backup made with it",
		},
		{
			name: "no room to update the surveys",
			err:  &survey.RoomError{Dir: "/data", Need: 100 << 20, Free: 5 << 20},
			code: apierr.Precondition, inMsg: "100 MB free in /data, and 5 MB is free", inHint: "Free that much space",
		},
		{
			name: "anything else is the error with the log as the next step",
			err:  errors.New("another trellisd (pid 42) holds the data directory"),
			code: apierr.Internal, inMsg: "pid 42", inHint: logFile, inStderr: "Trellis could not start",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := startFailure(tt.err, logFile)
			if e.Code != tt.code {
				t.Errorf("code = %s, want %s", e.Code, tt.code)
			}
			if !strings.Contains(e.Message, tt.inMsg) {
				t.Errorf("message %q, want %q in it", e.Message, tt.inMsg)
			}
			if !strings.Contains(e.Hint, tt.inHint) {
				t.Errorf("hint %q, want %q in it", e.Hint, tt.inHint)
			}
			if tt.inStderr != "" {
				var stderr bytes.Buffer
				reportExit(tt.err, &stderr)
				if !strings.Contains(stderr.String(), tt.inStderr) {
					t.Errorf("stderr %q, want %q in it", stderr.String(), tt.inStderr)
				}
			}
		})
	}
}

func TestAlertBody(t *testing.T) {
	t.Parallel()
	e := apierr.New(apierr.AddressConflict, "Port 8446 is in use.", "Quit the program holding it.")
	got := alertBody(e, "/logs/trellisd.log")
	for _, want := range []string{"Port 8446 is in use.", "Next step: Quit the program holding it.", "Log: /logs/trellisd.log"} {
		if !strings.Contains(got, want) {
			t.Errorf("alert %q, want %q in it", got, want)
		}
	}
}

// A failure after serving began (a shutdown that outran its grace period) is
// not a failed start: it is not classified as one, so no "peer did not answer
// in time" reaches the operator for quitting with a request in flight.
func TestReportExitAfterServing(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	reportExit(stoppedError{context.DeadlineExceeded}, &stderr)
	got := stderr.String()
	if !strings.Contains(got, "trellisd stopped: context deadline exceeded") {
		t.Errorf("stderr %q, want the stop and its cause", got)
	}
	if strings.Contains(got, "could not start") || strings.Contains(got, "did not answer") {
		t.Errorf("stderr %q reports a stop as a failed start", got)
	}
}
