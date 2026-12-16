// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/password"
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
	epoch := accountEpoch(store)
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
