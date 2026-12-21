// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package scanhelper

import (
	"errors"
	"net"
	"os"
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

// A crash leaves scan.sock behind, and Windows Installer cannot delete a
// socket, so the next start must: Listen removes the dead socket's reparse
// point and serves on the same path. A clean Close deletes the file itself.
func TestListenReplacesDeadSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scan.sock")
	dead, err := Listen(t.Context(), path)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	dead.(*net.UnixListener).SetUnlinkOnClose(false)
	if err := dead.Close(); err != nil {
		t.Fatalf("close the first listener: %v", err)
	}
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("the dead socket is gone before the restart: %v", err)
	}

	ln, err := Listen(t.Context(), path)
	if err != nil {
		t.Fatalf("Listen over a dead socket: %v", err)
	}
	accepted := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			_ = conn.Close()
		}
		accepted <- err
	}()
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatalf("dial the new socket: %v", err)
	}
	_ = conn.Close()
	if err := <-accepted; err != nil {
		t.Fatalf("accept on the new socket: %v", err)
	}

	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("after Close, Lstat(%s) = %v; want the socket deleted", path, err)
	}
}
