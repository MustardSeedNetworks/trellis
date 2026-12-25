// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/session"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
)

// SetHasher replaces the gate's recovery hasher, so a test can count and
// time the calls that reach Argon2.
func SetHasher(g *Gate, hash func(string) (string, error)) { g.hash = hash }

// BreakSetupCodes gives g a setup-code manager whose directory is a file, so
// the next code it issues cannot be written.
func BreakSetupCodes(t *testing.T, g *Gate) {
	t.Helper()
	trust, err := Trust()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "setup")
	codes, err := setupcode.New(dir, setupcode.DefaultTTL, setupcode.Options{Trust: trust})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	g.setup = codes
}

// SetClock sets the clock the gate checks authenticator codes against.
func SetClock(g *Gate, now func() time.Time) { g.now = now }

// Patterns lists every route the gate serves, as "METHOD path".
func Patterns(g *Gate) []string {
	var patterns []string
	for _, rt := range g.routes() {
		patterns = append(patterns, rt.pattern)
	}
	return patterns
}

// FactorChanges serves the changes to sign-in methods, and runs then between the
// last check of the session and the handler.
func FactorChanges(g *Gate, then func()) *http.ServeMux {
	mux := http.NewServeMux()
	for pattern, h := range map[string]func(http.ResponseWriter, *http.Request, session.Claims){
		"POST /api/v1/auth/totp/confirm":    g.handleTOTPConfirm,
		"POST /api/v1/auth/totp/remove":     g.handleTOTPRemove,
		"POST /api/v1/auth/passkeys/finish": g.handlePasskeyFinish,
		"PATCH /api/v1/auth/passkeys/{id}":  g.handlePasskeyRename,
		"DELETE /api/v1/auth/passkeys/{id}": g.handlePasskeyRemove,
	} {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if claims, ok := g.sessionFor(w, r, clientAddr(r)); ok {
				then()
				h(w, r, claims)
			}
		})
	}
	return mux
}
