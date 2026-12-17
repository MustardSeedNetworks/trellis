// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/credstore"
	"github.com/MustardSeedNetworks/foundation/pkg/password"
	"github.com/MustardSeedNetworks/foundation/pkg/passwordpolicy"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

func TestClaimRefusesWhatThePolicyRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, username, password string
		want                     error
	}{
		{"empty username", "", testPassword, credstore.ErrUsername},
		{"padded username", "surveyor ", testPassword, credstore.ErrUsername},
		{"inner space", "site surveyor", testPassword, credstore.ErrUsername},
		{"control character", "sur\nveyor", testPassword, credstore.ErrUsername},
		{"oversized username", strings.Repeat("a", credstore.MaxUsernameRunes+1), testPassword, credstore.ErrUsername},
		{"short password", testUsername, "eleven-char", passwordpolicy.ErrTooShort},
		{"guessable password", testUsername, "password1234", passwordpolicy.ErrTooWeak},
		{"product name", testUsername, "trellistrellis", passwordpolicy.ErrTooWeak},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store, err := auth.OpenStore(t.TempDir(), testTrust(t))
			if err != nil {
				t.Fatalf("OpenStore: %v", err)
			}
			if err := auth.Claim(t.Context(), store, tc.username, tc.password, password.Hash); !errors.Is(err, tc.want) {
				t.Fatalf("Claim = %v, want %v", err, tc.want)
			}
			if claimed, _ := auth.Claimed(store); claimed {
				t.Fatal("a refused claim wrote an account")
			}
		})
	}
}

// Setup creates the account; it never replaces one. That is recovery's job.
func TestClaimDoesNotReplaceAnAccount(t *testing.T) {
	t.Parallel()
	store, err := auth.OpenStore(t.TempDir(), testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err := auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
		t.Fatalf("first Claim: %v", err)
	}
	if err := auth.Claim(t.Context(), store, "intruder", otherPassword, password.Hash); !errors.Is(err, auth.ErrAlreadyClaimed) {
		t.Fatalf("second Claim = %v, want ErrAlreadyClaimed", err)
	}
	account, err := store.Account()
	if err != nil || account.Username != testUsername {
		t.Fatalf("account after a refused second claim = %+v, %v", account, err)
	}
}

// The account survives a restart: a new store over the same directory reads
// what the old one wrote.
func TestClaimedAccountSurvivesReopening(t *testing.T) {
	t.Parallel()
	dataDir := t.TempDir()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err := auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	reopened, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if claimed, err := auth.Claimed(reopened); err != nil || !claimed {
		t.Fatalf("Claimed after reopening = %v, %v; want true", claimed, err)
	}
}

// An unreadable store is fatal, never "unclaimed": treating it as empty would
// hand the daemon to whoever reached the setup page first.
func TestACorruptStoreIsNotUnclaimed(t *testing.T) {
	t.Parallel()
	dataDir := t.TempDir()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err := auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	dir := auth.PathsFor(dataDir).Store
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read store dir: %v", err)
	}
	var key string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".key") {
			key = filepath.Join(dir, e.Name())
		}
	}
	if key == "" {
		t.Fatalf("no key file in %v", entries)
	}
	if err := os.Remove(key); err != nil {
		t.Fatalf("remove key: %v", err)
	}
	if _, err := auth.OpenStore(dataDir, testTrust(t)); err == nil {
		t.Fatal("a sealed store without its key opened")
	}
}

// The setup code is a secret on disk: only the daemon's account may read it.
func TestSetupCodeFileIsPrivate(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits; securedir's own tests cover the Windows DACL")
	}
	f := newFixture(t)
	info, err := os.Stat(setupCodeFile(t, f.mux))
	if err != nil {
		t.Fatalf("stat the setup code: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("setup code file mode %v, want 0600", mode)
	}
}
