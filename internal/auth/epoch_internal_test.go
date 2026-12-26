// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"errors"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/session"
)

// Sessions are bound per account: only the account's own name gets its
// epoch; any other name, and an unclaimed store, get 0, which no token matches.
func TestAccountEpochIsTheAccountsOnly(t *testing.T) {
	t.Parallel()
	trust, err := Trust()
	if err != nil {
		t.Fatal(err)
	}
	store, err := OpenStore(t.TempDir(), trust)
	if err != nil {
		t.Fatal(err)
	}
	epoch := func(name string) uint64 {
		t.Helper()
		got, err := accountEpoch(store)(t.Context(), name)
		if err != nil {
			t.Fatalf("epoch(%q): %v", name, err)
		}
		return got
	}
	if got := epoch("surveyor"); got != 0 {
		t.Fatalf("epoch on an unclaimed store = %d, want 0", got)
	}
	if err := Claim(t.Context(), store, "surveyor", "correct horse battery staple 42", password.Hash); err != nil {
		t.Fatal(err)
	}
	own := epoch("surveyor")
	if own == 0 {
		t.Fatal("epoch(surveyor) = 0 for the claimed account")
	}
	for _, name := range []string{"Surveyor", "admin", ""} {
		if got := epoch(name); got != 0 {
			t.Errorf("epoch(%q) = %d, want 0", name, got)
		}
	}
}

// An RPC refused because the account could not be read must not look like the
// end of the session.
func TestRefusalOfAnUnreadableAccount(t *testing.T) {
	t.Parallel()
	for err, want := range map[error]apierr.Code{
		session.ErrUnavailable: apierr.Unavailable,
		ErrUnauthenticated:     apierr.Unauthenticated,
	} {
		if e, ok := errors.AsType[*apierr.Error](refusal(err)); !ok || e.Code != want {
			t.Errorf("refusal(%v) = %+v, want code %q", err, e, want)
		}
	}
}
