// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	rootsession "github.com/MustardSeedNetworks/roots/pkg/session"
)

// breakStore leaves the account store unreadable: a directory where its files
// were makes the next write fail, and the reload after it.
func breakStore(t *testing.T, f *fixture) {
	t.Helper()
	broken := 0
	for _, name := range credstore.Files() {
		found, err := filepath.Glob(filepath.Join(f.dataDir, "*", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range append(found, filepath.Join(f.dataDir, name)) {
			if err := os.Remove(path); err != nil {
				continue
			}
			if err := os.Mkdir(path, 0o700); err != nil {
				t.Fatal(err)
			}
			broken++
		}
	}
	if broken != len(credstore.Files()) {
		t.Fatalf("replaced %d files, want %d", broken, len(credstore.Files()))
	}
	if err := f.store.Update(func(a *credstore.Account) error { a.PasswordHash = "$changed"; return nil }); err == nil {
		t.Fatal("the store still writes")
	}
}

// TestAnUnreadableAccountIsNotTheEndOfASession: while the store cannot be
// read, every answer that needs the session is 503 and leaves the cookies
// alone, so the page does not show the sign-in.
func TestAnUnreadableAccountIsNotTheEndOfASession(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	_, s := login(t, f.mux, testUsername, testPassword)
	page := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil)
	page.Header = s.header()
	guarded := f.gate.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	breakStore(t, f)

	read := httptest.NewRecorder()
	guarded.ServeHTTP(read, page)
	unproven := s
	unproven.csrf = ""
	for what, rec := range map[string]*httptest.ResponseRecorder{
		"read":    read,
		"write":   post(t, f.mux, "/api/v1/auth/password", `{}`, "10.0.0.1", s.header()),
		"refresh": refresh(t, f.mux, s),
		"sign-out without the security token": post(t, f.mux, "/api/v1/auth/logout", "", "10.0.0.1",
			unproven.header()),
	} {
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s = %d, want 503: %s", what, rec.Code, rec.Body)
			continue
		}
		if said := strings.ReplaceAll(rec.Body.String(), `\\`, `\`); strings.Contains(said, f.dataDir) {
			t.Errorf("%s names the data folder: %s", what, said)
		}
		if body := refusal(t, rec); body.Code != apierr.Unavailable {
			t.Errorf("%s: code %q, want %q", what, body.Code, apierr.Unavailable)
		}
		if set := rec.Result().Cookies(); len(set) != 0 {
			t.Errorf("%s touched the cookies: %v", what, set)
		}
	}
	if _, err := f.gate.Authenticate(s.header()); !errors.Is(err, rootsession.ErrUnavailable) {
		t.Errorf("an RPC is refused with %v, want ErrUnavailable", err)
	}
}
