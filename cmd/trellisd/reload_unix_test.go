// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
)

// servedFingerprint is the fingerprint to compare for the certificate a new
// handshake with addr is given, trusting only the pairs in pool.
func servedFingerprint(t *testing.T, pool *x509.CertPool, addr string) string {
	t.Helper()
	dialer := tls.Dialer{Config: &tls.Config{RootCAs: pool, ServerName: "localhost", MinVersion: tls.VersionTLS13}}
	conn, err := dialer.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	return httpserver.Fingerprint(httpserver.Anchor(conn.(*tls.Conn).ConnectionState().PeerCertificates).Raw)
}

func copyPair(t *testing.T, from, to string) {
	t.Helper()
	src, err := os.OpenRoot(from)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = src.Close() }()
	dst, err := os.OpenRoot(to)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dst.Close() }()
	for _, name := range []string{httpserver.DefaultCertFileName, httpserver.DefaultKeyFileName} {
		data, err := src.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := dst.WriteFile(name, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// An operator's certificate replaced on disk is served to the next handshake
// after SIGHUP, without a restart, and Fingerprint follows it. The deadline is
// under the listener's own file poll, which needs two polls (4s) to settle,
// so only the signal can meet it.
func TestHangupServesARenewedCertificate(t *testing.T) {
	first, second := generatedPair(t), generatedPair(t)
	pool := x509.NewCertPool()
	for _, pair := range []string{first, second} {
		data, err := os.ReadFile(filepath.Join(pair, httpserver.DefaultCertFileName))
		if err != nil {
			t.Fatal(err)
		}
		pool.AppendCertsFromPEM(data)
	}
	dir := t.TempDir()
	copyPair(t, first, dir)
	t.Setenv(envTLSCert, filepath.Join(dir, httpserver.DefaultCertFileName))
	t.Setenv(envTLSKey, filepath.Join(dir, httpserver.DefaultKeyFileName))

	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{ReadHeaderTimeout: time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-served; !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
	})
	hangups, stop := notifyHangup()
	t.Cleanup(stop)
	reloadOnHangup(t.Context(), hangups, ln)

	addr := ln.Addr().String()
	before := servedFingerprint(t, pool, addr)
	if before != ln.Fingerprint() {
		t.Fatalf("served %s, Fingerprint says %s", before, ln.Fingerprint())
	}

	copyPair(t, second, dir)
	if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	for servedFingerprint(t, pool, addr) == before {
		if time.Now().After(deadline) {
			t.Fatal("the replaced certificate was not served on SIGHUP")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if after := servedFingerprint(t, pool, addr); after != ln.Fingerprint() {
		t.Errorf("served %s, Fingerprint says %s", after, ln.Fingerprint())
	}
}
