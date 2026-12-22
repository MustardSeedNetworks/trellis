// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1/daemonv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// restartTimeout bounds the whole restart: shutdown grace plus a fresh start.
const restartTimeout = 60 * time.Second

// The restart the UI asks for, end to end against the real binary: sign in,
// step up, ask, and the same process (so launchd and systemd count no restart
// and see no failed exit) comes back on the same port with a new startedAt and
// every session ended.
func TestRestartDaemonReexecutesInPlace(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs trellisd")
	}
	bin := buildDaemon(t)
	dataDir := t.TempDir()
	const password = "restart-test-passphrase-7Qx"

	setup := exec.CommandContext(t.Context(), bin, "setup", "--username", "surveyor", "--updates", "off", "--password-stdin")
	setup.Env = daemonEnv(dataDir)
	setup.Stdin = strings.NewReader(password + "\n")
	if out, err := setup.CombinedOutput(); err != nil {
		t.Fatalf("trellisd setup: %v\n%s", err, out)
	}

	addr := freeLoopbackAddr(t)
	ctx, cancel := context.WithTimeout(t.Context(), restartTimeout)
	defer cancel()
	daemon := exec.CommandContext(ctx, bin)
	daemon.Env = append(daemonEnv(dataDir), "TRELLIS_ADDR="+addr)
	output, err := daemon.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	daemon.Stderr = daemon.Stdout
	if err := daemon.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	listening := make(chan struct{}, 2)
	go func() {
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			if strings.Contains(scanner.Text(), "trellisd listening") {
				listening <- struct{}{}
			}
		}
		exited <- daemon.Wait()
	}()
	t.Cleanup(func() {
		_ = daemon.Process.Kill()
		if err := <-exited; err != nil {
			t.Logf("trellisd stopped: %v", err)
		}
	})
	waitListening(t, listening, exited, "first start")

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	// Trust exactly the certificate the daemon generated, as an operator who
	// downloaded it would; it is the same file across the restart.
	certPEM, err := os.ReadFile(certLocator(dataDir).Resolve().CertPath)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(certPEM) {
		t.Fatal("the generated certificate is not PEM")
	}
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS13},
	}}
	base := "https://" + addr

	// The update verb's health check finds this daemon through its instance
	// lock and pins the certificate it serves. This build embeds no UI, so
	// the check reaches the daemon and refuses it for that, not for a dial or
	// TLS failure.
	build, err := fetchBuild(t.Context(), client, base+buildinfo.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := daemonHealth(dataDir)(t.Context(), build.Version); err == nil || !strings.Contains(err.Error(), "uiBuildHash") {
		t.Fatalf("daemonHealth = %v, want the missing UI named", err)
	}

	before := startedAt(t, client, base)
	var login struct {
		CSRFToken string `json:"csrfToken"`
	}
	postJSON(t, client, base+"/api/v1/auth/login", nil, map[string]string{"username": "surveyor", "password": password}, &login, http.StatusOK)
	session := http.Header{auth.HeaderCSRFToken: {login.CSRFToken}}

	// Without the step-up the restart is refused and nothing happens.
	postJSON(t, client, base+daemonv1connect.DaemonServiceRestartDaemonProcedure, session, struct{}{}, nil, http.StatusForbidden)

	var grant struct {
		Token string `json:"token"`
	}
	postJSON(t, client, base+"/api/v1/auth/step-up", session, map[string]string{"password": password}, &grant, http.StatusOK)
	confirmed := session.Clone()
	confirmed.Set(auth.HeaderStepUp, grant.Token)
	var restarted struct {
		StartedAt string `json:"startedAt"`
	}
	postJSON(t, client, base+daemonv1connect.DaemonServiceRestartDaemonProcedure, confirmed, struct{}{}, &restarted, http.StatusOK)
	if restarted.StartedAt != before {
		t.Fatalf("restart answered startedAt %q, want the running daemon's %q", restarted.StartedAt, before)
	}

	waitListening(t, listening, exited, "restart")
	if after := startedAt(t, client, base); after == before {
		t.Fatalf("startedAt is still %q after the restart", after)
	}
	// Same process: it re-executed in place rather than exiting.
	if daemon.ProcessState != nil {
		t.Fatal("the daemon process exited instead of restarting in place")
	}
	// Every session ended with the old run.
	postJSON(t, client, base+daemonv1connect.DaemonServiceGetConfigProcedure, session, struct{}{}, nil, http.StatusUnauthorized)
}

func waitListening(t *testing.T, listening <-chan struct{}, exited <-chan error, what string) {
	t.Helper()
	select {
	case <-listening:
	case err := <-exited:
		t.Fatalf("trellisd exited before the %s was listening: %v", what, err)
	case <-time.After(restartTimeout):
		t.Fatalf("trellisd was not listening within %s of the %s", restartTimeout, what)
	}
}

func freeLoopbackAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

func startedAt(t *testing.T, client *http.Client, base string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/__version", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["startedAt"] == "" {
		t.Fatalf("/__version has no startedAt: %v", body)
	}
	return body["startedAt"]
}

func postJSON(t *testing.T, client *http.Client, url string, h http.Header, in, out any, wantStatus int) {
	t.Helper()
	body, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header = h.Clone()
	if req.Header == nil {
		req.Header = http.Header{}
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		t.Fatalf("POST %s = %d, want %d: %s", url, resp.StatusCode, wantStatus, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("decode %s: %v (%s)", url, err, raw)
		}
	}
}
