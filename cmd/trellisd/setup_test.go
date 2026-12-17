// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/credstore"
	"github.com/MustardSeedNetworks/foundation/pkg/instance"
	"github.com/MustardSeedNetworks/foundation/pkg/password"
	"github.com/MustardSeedNetworks/foundation/pkg/setupcode"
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
