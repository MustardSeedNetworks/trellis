// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package scanhelper

import (
	"net"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// Each end reads the other's process ID from the socket, and a peer that is
// not the installed helper is refused. Listen gives the socket the service's
// DACL, which admits Administrators: CI's runner is elevated.
func TestSocketPeerChecks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scan.sock")
	ln, err := Listen(t.Context(), path)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	accepted := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			accepted <- err
			return
		}
		defer func() { _ = conn.Close() }()
		pid, err := peerPID(conn)
		if err == nil && pid != windows.GetCurrentProcessId() {
			t.Errorf("server saw pid %d, want %d", pid, windows.GetCurrentProcessId())
		}
		if err == nil {
			err = VerifyHelper(conn)
			if err == nil || !strings.Contains(err.Error(), HelperExe) {
				t.Errorf("VerifyHelper(test process) = %v, want a refusal naming %s", err, HelperExe)
			}
			err = nil
		}
		accepted <- err
	}()

	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()
	if pid, err := peerPID(conn); err != nil || pid != windows.GetCurrentProcessId() {
		t.Errorf("client saw pid %d, %v; want %d", pid, err, windows.GetCurrentProcessId())
	}
	if err := VerifyService(conn); err == nil {
		t.Error("VerifyService accepted a server that is not SYSTEM")
	}
	if err := <-accepted; err != nil {
		t.Fatalf("server side: %v", err)
	}
}
