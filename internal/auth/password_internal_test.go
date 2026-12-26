// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/csrf"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/passwordchange"
	"github.com/MustardSeedNetworks/roots/pkg/session"
)

const internalUsername = "surveyor"

// newInternalGate is a claimed gate and the password it was claimed with.
func newInternalGate(t *testing.T) (*Gate, string) {
	t.Helper()
	trust, err := Trust()
	if err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	store, err := OpenStore(dataDir, trust)
	if err != nil {
		t.Fatal(err)
	}
	current := "violet harbor lantern quiet river 7"
	if err := Claim(t.Context(), store, internalUsername, current, password.Hash); err != nil {
		t.Fatal(err)
	}
	g, err := NewGate(dataDir, store, trust, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(g.Close)
	return g, current
}

// The refusals a test cannot reach through the route still answer in the
// fleet's shape, never as a fault.
func TestPasswordChangeRefusalMapping(t *testing.T) {
	t.Parallel()
	tests := []struct {
		err        error
		wantStatus int
		wantCode   apierr.Code
	}{
		{err: passwordchange.ErrConcurrent, wantStatus: http.StatusConflict, wantCode: apierr.Conflict},
		{err: passwordchange.ErrBrowserOnly, wantStatus: http.StatusForbidden, wantCode: apierr.PermissionDenied},
		{err: passwordchange.ErrBusy, wantStatus: http.StatusTooManyRequests, wantCode: apierr.RateLimited},
		{err: passwordchange.ErrLocked, wantStatus: http.StatusTooManyRequests, wantCode: apierr.RateLimited},
		{err: errors.New("disk full"), wantStatus: http.StatusInternalServerError, wantCode: apierr.Internal},
	}
	g, _ := newInternalGate(t)
	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/password", nil)
			rec := httptest.NewRecorder()
			g.passwordChangeRefusal(rec, r, tc.err, "10.0.0.1", internalUsername)
			var b apierr.Body
			if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.wantStatus || b.Code != tc.wantCode {
				t.Fatalf("%v = %d %s, want %d %s", tc.err, rec.Code, b.Code, tc.wantStatus, tc.wantCode)
			}
		})
	}
}

// A change whose new session cannot be opened still stands: it answers 204
// and clears the caller's cookies, so the UI sends the operator to sign in.
func TestPasswordChangeSignInAgain(t *testing.T) {
	t.Parallel()
	g, current := newInternalGate(t)
	tokens, err := g.sessions.Start(internalUsername)
	if err != nil {
		t.Fatal(err)
	}
	token, err := g.csrf.Generate(csrf.SessionKey(tokens.Access))
	if err != nil {
		t.Fatal(err)
	}
	// A session manager whose epoch source has no account: Start fails after
	// the password is written, as it does when the store cannot be read back.
	key, err := session.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	tokensOff := csrf.NewManager()
	t.Cleanup(tokensOff.Stop)
	g.passwords.Sessions, err = session.New(session.Config{
		Key: key, Issuer: sessionIssuer, CookiePrefix: cookiePrefix, Lifetime: SessionLifetime,
		Epoch: func(context.Context, string) (uint64, error) { return 0, nil }, CSRF: tokensOff,
	})
	if err != nil {
		t.Fatal(err)
	}

	cookies := httptest.NewRecorder()
	g.sessions.SetCookies(cookies, tokens)
	body := `{"currentPassword":"` + current + `","newPassword":"copper meadow thistle anchor drift 9"}`
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/password", strings.NewReader(body))
	for _, c := range cookies.Result().Cookies() {
		r.AddCookie(c)
	}
	r.Header.Set(HeaderCSRFToken, token)
	r.RemoteAddr = "10.0.0.1:54321"
	rec := httptest.NewRecorder()
	g.signedIn(g.handlePasswordChange).ServeHTTP(rec, r)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("change = %d (%s), want 204", rec.Code, rec.Body)
	}
	cleared := rec.Result().Cookies()
	if len(cleared) != 2 {
		t.Fatalf("set %d cookies, want both session cookies cleared", len(cleared))
	}
	for _, c := range cleared {
		if c.Value != "" || c.MaxAge >= 0 {
			t.Errorf("cookie %s = %q (max-age %d), want cleared", c.Name, c.Value, c.MaxAge)
		}
	}
	if _, err := g.sessions.Authenticate(tokens.Access); err == nil {
		t.Error("the caller's old session survived the change")
	}
}
