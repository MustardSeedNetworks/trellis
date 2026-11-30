// SPDX-License-Identifier: BUSL-1.1

package auth

// SetHasher replaces the gate's recovery hasher, so a test can count and
// time the calls that reach Argon2.
func SetHasher(g *Gate, hash func(string) (string, error)) { g.hash = hash }
