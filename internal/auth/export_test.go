// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"os"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/setupcode"
)

// SetHasher replaces the gate's recovery hasher, so a test can count and
// time the calls that reach Argon2.
func SetHasher(g *Gate, hash func(string) (string, error)) { g.hash = hash }

// BreakSetupCodes gives g a setup-code manager whose directory is gone, so
// the next code it issues cannot be written.
func BreakSetupCodes(t *testing.T, g *Gate) {
	t.Helper()
	trust, err := Trust()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	codes, err := setupcode.New(dir, setupcode.DefaultTTL, setupcode.Options{Trust: trust})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	g.setup = codes
}
