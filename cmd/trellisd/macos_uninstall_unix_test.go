// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// hostReach finds a path of the host and a command that is named by its path, in a
// script where the test folder's own name is cut out.
var hostReach = regexp.MustCompile(
	`(?m)(^|[^\w.}*])/(usr/local|Library|Applications|System|Users|var|etc|opt|private|tmp)\b.*` +
		`|(^|[\s(])/(usr/)?s?bin/\w.*|PATH=.*`)

// uninstallOnAMac runs a copy of deploy/macos/uninstall.sh that names only paths below
// a folder of its own, in which Trellis is installed and one certificate is on root's
// record. Every command that would reach the host is a stand-in, and security is the
// given one.
func uninstallOnAMac(t *testing.T, security string) (string, string, error) {
	t.Helper()
	root := t.TempDir()
	mac, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer mac.Close()
	put := func(name, body string, mode os.FileMode) {
		if err := mac.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := mac.WriteFile(name, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{
		"bin/id": "echo 0", "bin/killall": "exit 1", "bin/pkgutil": "exit 0", "bin/security": security,
		// Names the certificate on the record, whatever its bytes are.
		"bin/openssl": "cat >/dev/null; echo sha256 Fingerprint=AA:BB",
		"Applications/Trellis.app/Contents/MacOS/trellisd": "exit 1",
	} {
		put(name, "#!/bin/sh\n"+body+"\n", 0o700)
	}
	put("Library/Application Support/Trellis/trust/alex/trusted-root.crt",
		"-----BEGIN CERTIFICATE-----\nAA==\n-----END CERTIFICATE-----\n", 0o600)

	script, err := os.ReadFile("../../deploy/macos/uninstall.sh")
	if err != nil {
		t.Fatal(err)
	}
	inRoot := strings.NewReplacer("/usr/local", root+"/usr/local", "/Library", root+"/Library",
		"/Applications", root+"/Applications").Replace(string(script))
	if left := hostReach.FindString(strings.ReplaceAll(inRoot, root+"/", "")); left != "" {
		t.Fatalf("the script would reach this host, so it was not run: %q", left)
	}
	put("uninstall.sh", inRoot, 0o700)
	cmd := exec.CommandContext(t.Context(), "bash", "uninstall.sh")
	cmd.Dir = root
	cmd.Env = []string{"PATH=" + filepath.Join(root, "bin") + ":/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	return root, string(out), err
}

// When macOS does not say which certificates it has, the uninstall removes Trellis, and
// fails with what is left to do. The record stays, because it names the certificate.
func TestMacOSUninstallSaysWhenTheCertificateMayStillBeTrusted(t *testing.T) {
	root, out, err := uninstallOnAMac(t, "exit 1")
	exit, failed := errors.AsType[*exec.ExitError](err)
	if !failed || exit.ExitCode() != 1 || !strings.Contains(out, "may still trust its certificate") ||
		!strings.Contains(out, "open Keychain Access") {
		t.Errorf("uninstall.sh = %v, want exit status 1 and what to do:\n%s", err, out)
	}
	if _, err = os.Stat(filepath.Join(root, "Applications/Trellis.app")); !os.IsNotExist(err) {
		t.Errorf("Trellis.app is still there: %v", err)
	}
	if _, err = os.Stat(filepath.Join(root, "Library/Application Support/Trellis/trust/alex/trusted-root.crt")); err != nil {
		t.Errorf("the record is gone: %v", err)
	}
}

func TestMacOSUninstallEndsWellWhenNoCertificateIsLeft(t *testing.T) {
	root, out, err := uninstallOnAMac(t, "exit 0")
	if err != nil || strings.Contains(out, "may still trust") {
		t.Errorf("uninstall.sh = %v, want no error:\n%s", err, out)
	}
	if _, err = os.Stat(filepath.Join(root, "Library/Application Support/Trellis")); !os.IsNotExist(err) {
		t.Errorf("the records are still there: %v", err)
	}
}
