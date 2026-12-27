// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

func runSetup(t *testing.T, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code, done := handleArgs(append([]string{"setup"}, args...), strings.NewReader(stdin), &out, &errOut)
	if !done {
		t.Fatal("handleArgs(setup ...) would start the daemon")
	}
	return code, out.String(), errOut.String()
}

// storedHash reopens the store under dataDir the way the daemon would.
func storedHash(t *testing.T, dataDir string) (username, hash string) {
	t.Helper()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	account, err := store.Account()
	if err != nil {
		t.Fatalf("Account: %v", err)
	}
	return account.Username, account.PasswordHash
}

func TestSetupRefusesABadCommandLine(t *testing.T) {
	t.Setenv(envDataDir, t.TempDir())
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no password source", []string{"--username", "op"}, "exactly one of"},
		{"both password sources", []string{"--username", "op", "--generate-password", "--password-stdin"}, "exactly one of"},
		{"positional argument", []string{"--username", "op", "--generate-password", "extra"}, `unexpected argument "extra"`},
		{"unknown flag", []string{"--password", "x"}, "flag provided but not defined"},
		{"bad update choice", []string{"--updates", "maybe", "--generate-password"}, `updates must be "on" or "off"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := runSetup(t, "", tc.args...)
			if code != exitUsage || !strings.Contains(stderr, tc.want) {
				t.Fatalf("setup %q = %d, stderr %q; want %d containing %q", tc.args, code, stderr, exitUsage, tc.want)
			}
		})
	}
}

func TestSetupFromStdinClaimsTheDaemonsStore(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	code, stdout, stderr := runSetup(t, testPassword+"\n", "--username", testUsername, "--password-stdin")
	if code != exitOK {
		t.Fatalf("setup = %d, stderr %q", code, stderr)
	}
	if strings.Contains(stdout, testPassword) {
		t.Error("setup echoed a password it was given on stdin")
	}
	user, hash := storedHash(t, dataDir)
	if ok, err := password.Verify(hash, testPassword); user != testUsername || err != nil || !ok {
		t.Fatalf("stored account %q does not verify the password: %v", user, err)
	}

	// Setup never replaces an account.
	code, _, stderr = runSetup(t, otherPassword+"\n", "--username", "intruder", "--password-stdin")
	if code != exitFailure || !strings.Contains(stderr, "already set up") {
		t.Fatalf("second setup = %d, stderr %q; want %d naming the existing account", code, stderr, exitFailure)
	}
	if user, _ := storedHash(t, dataDir); user != testUsername {
		t.Fatalf("a refused setup replaced the account with %q", user)
	}
}

// --updates is the setup page's choice, saved with the claim; leaving it out
// is the page's default, on.
func TestSetupSavesTheUpdateChoice(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want update.Mode
	}{
		{"default", nil, update.ModeCheck},
		{"on", []string{"--updates", "on"}, update.ModeCheck},
		{"off", []string{"--updates", "off"}, update.ModeOff},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			t.Setenv(envDataDir, dataDir)
			args := append([]string{"--password-stdin"}, tc.args...)
			if code, _, stderr := runSetup(t, testPassword+"\n", args...); code != exitOK {
				t.Fatalf("setup %q = %d, stderr %q", args, code, stderr)
			}
			settings, err := update.LoadSettings(dataDir)
			if err != nil {
				t.Fatalf("LoadSettings: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dataDir, update.SettingsName)); err != nil {
				t.Fatalf("setup saved no update choice: %v", err)
			}
			if settings.Mode != tc.want {
				t.Errorf("update mode after setup %q = %q, want %q", args, settings.Mode, tc.want)
			}
		})
	}
}

func TestSetupDefaultsTheUsernameToAdmin(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	code, stdout, stderr := runSetup(t, testPassword+"\n", "--password-stdin")
	if code != exitOK {
		t.Fatalf("setup = %d, stderr %q", code, stderr)
	}
	if user, _ := storedHash(t, dataDir); user != setupcode.DefaultUsername {
		t.Fatalf("setup without --username created %q, want %q", user, setupcode.DefaultUsername)
	}
	if !strings.Contains(stdout, `"admin"`) {
		t.Errorf("setup output %q does not name the account it created", stdout)
	}
}

func TestSetupRefusesAUsernameWithASpace(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	code, _, stderr := runSetup(t, testPassword+"\n", "--username", "site surveyor", "--password-stdin")
	if code != exitFailure || !strings.Contains(stderr, credstore.ErrUsername.Error()) {
		t.Fatalf("setup with an inner space = %d, stderr %q; want %d naming the username rule", code, stderr, exitFailure)
	}
}

func TestSetupGeneratesAPasswordAndPrintsItOnce(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	code, stdout, stderr := runSetup(t, "", "--username", testUsername, "--generate-password")
	if code != exitOK {
		t.Fatalf("setup = %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	generated := lines[len(lines)-1]
	_, hash := storedHash(t, dataDir)
	if ok, err := password.Verify(hash, generated); err != nil || !ok {
		t.Fatalf("the printed password %q does not verify against the store: %v", generated, err)
	}
}

func TestSetupRefusesAPasswordThePolicyRefuses(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	code, _, stderr := runSetup(t, "password1234\n", "--username", testUsername, "--password-stdin")
	if code != exitFailure || stderr == "" {
		t.Fatalf("setup with a weak password = %d, stderr %q; want %d", code, stderr, exitFailure)
	}
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if claimed, _ := auth.Claimed(store); claimed {
		t.Fatal("a refused password claimed the store")
	}
}

// A running daemon holds the instance lock; setup must not claim the store
// underneath it.
func TestSetupRefusesWhileADaemonHoldsTheDataDir(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	t.Cleanup(func() { _ = lock.Release() })

	code, _, stderr := runSetup(t, testPassword+"\n", "--username", testUsername, "--password-stdin")
	if code != exitFailure || !strings.Contains(stderr, "stop it first") {
		t.Fatalf("setup under a running daemon = %d, stderr %q", code, stderr)
	}
}

func TestSetupRemovesTheCodeADaemonLeft(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	code := issueSetupCode(t, dataDir)

	if exit, _, stderr := runSetup(t, testPassword+"\n", "--password-stdin"); exit != exitOK {
		t.Fatalf("setup = %d, stderr %q", exit, stderr)
	}
	if _, err := os.Stat(code); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the setup code is still in %s: %v", code, err)
	}
}

// A code that cannot be removed stops setup while there is still no account:
// one created first would have a generated password nobody was shown.
func TestSetupCreatesNoAccountWhenTheCodeStays(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	code := issueSetupCode(t, dataDir)
	if err := os.Remove(code); err != nil {
		t.Fatal(err)
	}
	// A directory with something in it cannot be removed as a file.
	if err := os.MkdirAll(filepath.Join(code, "kept"), 0o700); err != nil {
		t.Fatal(err)
	}

	exit, stdout, stderr := runSetup(t, "", "--generate-password")
	if exit != exitFailure || !strings.Contains(stderr, "clear the setup code") {
		t.Fatalf("setup = %d, stderr %q; want %d naming the setup code", exit, stderr, exitFailure)
	}
	if stdout != "" {
		t.Errorf("a refused setup printed %q", stdout)
	}
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if claimed, err := auth.Claimed(store); err != nil || claimed {
		t.Fatalf("Claimed = %v, %v; want no account", claimed, err)
	}

	if err := os.RemoveAll(code); err != nil {
		t.Fatal(err)
	}
	if exit, _, stderr := runSetup(t, "", "--generate-password"); exit != exitOK {
		t.Fatalf("the second try = %d, stderr %q", exit, stderr)
	}
}

// The setup page does not offer this command for a folder Trellis does not trust,
// because it refuses such a folder too.
func TestSetupRefusesAnUntrustedCodeFolder(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	folder := auth.PathsFor(dataDir).Setup
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	openToEverybody(t, folder)
	code, stdout, stderr := runSetup(t, "", "--generate-password")
	if code != exitFailure || stdout != "" || !strings.Contains(stderr, "setup code") {
		t.Errorf("setup = %d with %d bytes on stdout, stderr %q; want a refusal", code, len(stdout), stderr)
	}
}

// openToEverybody lets every account on the computer change dir.
func openToEverybody(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		setMode := func(mode os.FileMode) error { return os.Chmod(dir, mode) }
		if err := setMode(0o777); err != nil {
			t.Fatal(err)
		}
		return
	}
	const everyone = "*S-1-1-0:(F)"
	if out, err := exec.CommandContext(t.Context(), "icacls", dir, "/grant", everyone).CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
}
