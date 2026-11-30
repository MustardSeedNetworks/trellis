// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/password"
	"github.com/MustardSeedNetworks/foundation/pkg/securedir"
	"github.com/MustardSeedNetworks/foundation/pkg/setupcode"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// The test operator. The passwords are generated the way `trellisd setup
// --generate-password` makes one, so they clear the fleet policy exactly as a
// real one would, and no credential is written into the source.
const testUsername = "surveyor"

var (
	testPassword  = mustGeneratePassword()
	otherPassword = mustGeneratePassword()
)

func mustGeneratePassword() string {
	p, err := setupcode.GeneratePassword()
	if err != nil {
		panic(err)
	}
	return p
}

// claimedGate returns a gate over a store already claimed by the test
// operator, in a data directory of its own.
func claimedGate(t *testing.T) *auth.Gate {
	t.Helper()
	dataDir := t.TempDir()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err := auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	gate, err := auth.NewGate(dataDir, store, testTrust(t), "")
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	t.Cleanup(gate.Close)
	return gate
}

// testTrust is the trust production uses, so the tests hold on a Windows
// identity that is neither SYSTEM nor an administrator.
func testTrust(t *testing.T) securedir.Options {
	t.Helper()
	trust, err := auth.Trust()
	if err != nil {
		t.Fatalf("Trust: %v", err)
	}
	return trust
}
