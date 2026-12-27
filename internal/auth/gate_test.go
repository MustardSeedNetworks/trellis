// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	fsession "github.com/MustardSeedNetworks/roots/pkg/session"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

func TestLoginIssuesASession(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	rec, s := login(t, mux, testUsername, testPassword)
	if rec.Code != http.StatusOK {
		t.Fatalf("login returned %d, want 200: %s", rec.Code, rec.Body)
	}
	if s.csrf == "" {
		t.Fatal("login returned no CSRF token")
	}
	names := map[string]*http.Cookie{}
	for _, c := range s.cookies {
		names[c.Name] = c
	}
	for _, name := range []string{cookieAccess, cookieRefresh} {
		c, ok := names[name]
		if !ok {
			t.Fatalf("login set no %s cookie", name)
		}
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
			t.Errorf("%s cookie flags: Secure=%v HttpOnly=%v SameSite=%v", name, c.Secure, c.HttpOnly, c.SameSite)
		}
	}
}

func TestLoginRefusesWrongCredentials(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	for _, tc := range []struct{ name, user, password string }{
		{"wrong password", testUsername, "not-the-password"},
		{"wrong username", "someone", testPassword},
		{"empty", "", ""},
	} {
		rec, s := login(t, mux, tc.user, tc.password)
		// One answer for every cause: telling which half was wrong tells an
		// attacker which half to keep.
		if rec.Code != http.StatusUnauthorized || refusal(t, rec).Code != apierr.Unauthenticated {
			t.Errorf("%s: login = %d %q, want 401 unauthenticated", tc.name, rec.Code, rec.Body)
		}
		if len(s.cookies) != 0 || s.csrf != "" {
			t.Errorf("%s: a refused login set a session", tc.name)
		}
	}
}

// An unclaimed daemon has no account to log in to; the setup page is the way
// in. No default credential works.
func TestLoginOnAnUnclaimedDaemonRefusesEverything(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, pair := range [][2]string{{"", ""}, {"admin", "admin"}, {"trellis", "trellis"}, {testUsername, testPassword}} {
		if rec, _ := login(t, f.mux, pair[0], pair[1]); rec.Code != http.StatusUnauthorized {
			t.Errorf("login %q/%q on an unclaimed daemon = %d, want 401", pair[0], pair[1], rec.Code)
		}
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	for i := range auth.LoginAttemptLimit {
		if rec, _ := login(t, mux, testUsername, "wrong"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d returned %d, want 401", i+1, rec.Code)
		}
	}
	// Refused inside the window even with the right password, or the limit
	// only slows an attacker until they guess.
	rec, _ := login(t, mux, testUsername, testPassword)
	if rec.Code != http.StatusTooManyRequests || refusal(t, rec).Code != apierr.RateLimited {
		t.Fatalf("attempt over the limit = %d %q, want 429 rate_limited", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Retry-After"); got == "" || got == "0" {
		t.Fatalf("429 Retry-After = %q, want the seconds until an attempt frees up", got)
	}
}

// The per-client budget slows one address; the account lockout is what stops
// a guess spread across many. After five wrong passwords from five clients the
// right one is refused from a sixth, with the same answer as a wrong one.
func TestLoginLocksTheAccountAfterRepeatedFailures(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	// Before the lock: a wrong password, and a name that is no account.
	firstWrong, _ := loginFrom(t, mux, testUsername, "wrong", "10.0.1.0")
	unknownName, _ := loginFrom(t, mux, "nobody-here", "wrong", "10.0.1.9")
	for i := 1; i < 5; i++ {
		if rec, _ := loginFrom(t, mux, testUsername, "wrong", fmt.Sprintf("10.0.1.%d", i)); rec.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d returned %d, want 401", i+1, rec.Code)
		}
	}
	rec, s := loginFrom(t, mux, testUsername, testPassword, "10.0.2.1")
	if rec.Code != http.StatusUnauthorized || refusal(t, rec).Code != apierr.Unauthenticated || len(s.cookies) != 0 {
		t.Fatalf("login on a locked account = %d %q, want 401 unauthenticated with no session", rec.Code, rec.Body)
	}
	// The locked answer is the pre-lock wrong-password answer and the
	// unknown-name answer, byte for byte bar the per-request ID: no status,
	// header or word tells a guesser the account is locked, or that it exists.
	assertSameRefusal(t, rec, firstWrong)
	assertSameRefusal(t, rec, unknownName)
}

// A refused password reads the same whatever the account has set up and however
// often it was tried, in status, headers, text code and values: only the
// configured limits, never what is left of them.
func TestRefusedPasswordsReadAlike(t *testing.T) {
	t.Parallel()
	withAuthenticator := newTOTPFixture(t)
	withAuthenticator.enrol(t)
	withPasskey, _ := enrolledPasskeyFixture(t)
	unclaimed := newFixture(t)

	var first *httptest.ResponseRecorder
	for name, mux := range map[string]*http.ServeMux{
		"password only":      newClaimedFixture(t).mux,
		"authenticator app":  withAuthenticator.mux,
		"passkey":            withPasskey.mux,
		"not set up, so far": unclaimed.mux,
	} {
		client := 0
		try := func(user, password string) {
			t.Helper()
			client++
			rec, s := loginFrom(t, mux, user, password, fmt.Sprintf("10.8.0.%d", client))
			if rec.Code != http.StatusUnauthorized || len(s.cookies) != 0 {
				t.Errorf("%s, attempt %d as %s = %d %s", name, client, user, rec.Code, rec.Body)
				return
			}
			if first == nil {
				first = rec
				text := refusal(t, rec).Text
				if text == nil || text.Code != string(i18n.RefusedCredentialsRefused) || len(text.Values) != 2 ||
					fmt.Sprint(text.Values["attempts"], text.Values["minutes"]) != "5 15" {
					t.Errorf("text = %+v, want the code with the configured limits", text)
				}
			}
			assertSameRefusal(t, first, rec)
		}
		try("nobody-here", "wrong")
		// Past the lock, which the sixth attempt meets.
		for range 7 {
			try(testUsername, "wrong")
		}
		try("nobody-here", "wrong")
		try(testUsername, testPassword)
	}
}

// The budget of one address runs out alike for a wrong password, an unknown
// account and a locked one, in the answer and in the wait it names.
func TestRateLimitedSignInsReadAlike(t *testing.T) {
	t.Parallel()
	locked := newClaimedFixture(t).mux
	for i := range 6 {
		loginFrom(t, locked, testUsername, "wrong", fmt.Sprintf("10.8.1.%d", i))
	}
	var first *httptest.ResponseRecorder
	for name, account := range map[string]struct {
		user string
		mux  *http.ServeMux
	}{
		"wrong password":  {testUsername, newClaimedFixture(t).mux},
		"unknown account": {"nobody-here", newClaimedFixture(t).mux},
		"locked account":  {testUsername, locked},
	} {
		for range auth.LoginAttemptLimit {
			loginFrom(t, account.mux, account.user, "wrong", "10.8.2.1")
		}
		rec, _ := loginFrom(t, account.mux, account.user, "wrong", "10.8.2.1")
		wait, err := strconv.Atoi(rec.Header().Get("Retry-After"))
		if rec.Code != http.StatusTooManyRequests || err != nil || wait < 1 || wait > 180 {
			t.Fatalf("%s over the limit = %d, Retry-After %q", name, rec.Code, rec.Header().Get("Retry-After"))
		}
		// An attempt comes back every three minutes: the wait is what is left of
		// them since this address's first, so only the clock moves it.
		body := strings.Replace(rec.Body.String(), fmt.Sprintf(`"retryAfter":%d`, wait), `"retryAfter":0`, 1)
		rec.Body.Reset()
		rec.Body.WriteString(body)
		rec.Header().Set("Retry-After", "WAIT")
		if first == nil {
			first = rec
		}
		assertSameRefusal(t, first, rec)
	}
}

// A recovery request that Trellis does not accept says so on the page, without
// the path, and a corrected one makes a token without a restart.
func TestRecoveryStatusSaysWhyThereIsNoToken(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	trigger := recoveryStatus(t, f.mux).TriggerStep.File
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, trigger); err != nil {
		t.Skipf("no links here: %v", err)
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/recovery/status", nil))
	got := refusal(t, rec)
	if rec.Code != http.StatusServiceUnavailable || got.Text == nil || got.Text.Code != string(i18n.RefusedRecoveryFileUntrusted) {
		t.Fatalf("recovery status with a link = %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), f.dataDir) {
		t.Errorf("the answer names the data folder: %s", rec.Body)
	}
	if err := os.Remove(trigger); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(trigger, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !recoveryStatus(t, f.mux).Active {
		t.Error("a corrected request made no token")
	}
}

// A flood of invented usernames must not lock the operator out.
func TestWrongUsernamesDoNotLockTheAccount(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	for i := range 10 {
		loginFrom(t, mux, fmt.Sprintf("user%d", i), "wrong", fmt.Sprintf("10.0.3.%d", i))
	}
	if rec, _ := loginFrom(t, mux, testUsername, testPassword, "10.0.4.1"); rec.Code != http.StatusOK {
		t.Fatalf("login after invented-username failures = %d, want 200", rec.Code)
	}
}

func TestAuthenticateAcceptsALiveSession(t *testing.T) {
	t.Parallel()
	g, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	claims, err := g.Authenticate(s.header())
	if err != nil {
		t.Fatalf("Authenticate on a fresh session: %v", err)
	}
	if claims.Username != testUsername || claims.Kind != fsession.KindBrowser || claims.SessionID == "" {
		t.Fatalf("Authenticate returned %+v, want a browser session for %s", claims, testUsername)
	}
}

func TestAuthenticateRefusesWhatItMust(t *testing.T) {
	t.Parallel()
	g, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	var refreshValue string
	for _, c := range s.cookies {
		if c.Name == cookieRefresh {
			refreshValue = c.Value
		}
	}

	tests := []struct {
		name    string
		session session
		want    error
	}{
		{"no cookie at all", session{csrf: s.csrf}, auth.ErrUnauthenticated},
		{"no csrf token", session{cookies: s.cookies}, auth.ErrCSRF},
		{"wrong csrf token", session{cookies: s.cookies, csrf: "not-the-token"}, auth.ErrCSRF},
		{"refresh cookie as access", session{raw: []string{cookieAccess + "=" + refreshValue}, csrf: s.csrf}, auth.ErrUnauthenticated},
		{"garbage access cookie", session{raw: []string{cookieAccess + "=garbage"}, csrf: s.csrf}, auth.ErrUnauthenticated},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := g.Authenticate(tc.session.header()); !errors.Is(err, tc.want) {
				t.Fatalf("Authenticate = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestLogoutEndsTheSession(t *testing.T) {
	t.Parallel()
	g, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	logout(t, mux, s)

	if _, err := g.Authenticate(s.header()); err == nil {
		t.Fatal("the access token still authenticates after logout")
	}
	if recovered := probeSession(t, mux, cookieByName(s, cookieAccess)); recovered.csrf != "" {
		t.Fatal("the session probe minted a CSRF token for a logged-out access cookie")
	}
	rec := refresh(t, mux, cookieByName(s, cookieRefresh))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("the refresh cookie still renews after logout: %d", rec.Code)
	}
	// Another tab can have signed in meanwhile, and the tabs share the cookies.
	if touched := rec.Result().Cookies(); len(touched) != 0 {
		t.Errorf("the refusal touched the shared cookies: %v", touched)
	}
}

// With only the refresh cookie (the access cookie lapsed) there is no session
// key to check a CSRF token against, and a logout can only end a session.
func TestLogoutWithOnlyTheRefreshCookie(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	logout(t, mux, cookieByName(s, cookieRefresh))
	if rec := refresh(t, mux, cookieByName(s, cookieRefresh)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after a refresh-cookie logout returned %d, want 401", rec.Code)
	}
}

// A page on another origin can get the browser to post a logout; only the
// page holding the session's token can add it (#576).
func TestLogoutRefusesARequestWithoutTheCSRFToken(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		strip func(session) session
	}{
		{"both cookies, no token", func(s session) session { return session{cookies: s.cookies} }},
		{"both cookies, wrong token", func(s session) session { return session{cookies: s.cookies, csrf: "not-the-token"} }},
		{"access cookie only, no token", func(s session) session { return cookieByName(s, cookieAccess) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g, mux := newGateMux(t)
			_, s := login(t, mux, testUsername, testPassword)

			rec := post(t, mux, "/api/v1/auth/logout", "", "10.0.0.1", tc.strip(s).header())
			if rec.Code != http.StatusForbidden {
				t.Fatalf("forged logout returned %d, want 403: %s", rec.Code, rec.Body)
			}
			if cookies := rec.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("the refused logout set %d cookies", len(cookies))
			}
			if _, err := g.Authenticate(s.header()); err != nil {
				t.Fatalf("the operator's session stopped authenticating after a refused logout: %v", err)
			}
		})
	}
}

// Exchanging a refresh token spends it; a copied refresh cookie is usable
// once rather than for the whole session (#501).
func TestRefreshRotatesTheRefreshToken(t *testing.T) {
	t.Parallel()
	g, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)

	first := refresh(t, mux, s)
	if first.Code != http.StatusOK {
		t.Fatalf("first refresh returned %d, want 200: %s", first.Code, first.Body)
	}
	renewed := renewedSession(t, first)
	if _, err := g.Authenticate(renewed.header()); err != nil {
		t.Fatalf("the renewed session does not authenticate: %v", err)
	}
	// Another tab holding the same cookie gets no session, and must not delete
	// the one the first tab was given.
	replay := refresh(t, mux, cookieByName(s, cookieRefresh))
	if replay.Code != http.StatusConflict {
		t.Fatalf("the refresh token just spent returned %d, want 409", replay.Code)
	}
	if set := replay.Result().Cookies(); len(set) != 0 {
		t.Errorf("the refresh token just spent set cookies: %v", set)
	}
}

func TestRefreshIsRateLimited(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	for range auth.LoginAttemptLimit {
		refresh(t, mux, session{raw: []string{cookieRefresh + "=garbage"}})
	}
	if rec := refresh(t, mux, session{raw: []string{cookieRefresh + "=garbage"}}); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("refresh over the limit = %d, want 429", rec.Code)
	}
}

// A browser refreshing on a timer must never spend its budget: a success
// returns it.
func TestSuccessfulRefreshesAreNotRateLimited(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	for i := range auth.LoginAttemptLimit * 2 {
		rec := refresh(t, mux, s)
		if rec.Code != http.StatusOK {
			t.Fatalf("refresh %d returned %d, want 200", i+1, rec.Code)
		}
		s = renewedSession(t, rec)
	}
}

func TestRefreshRefusesAnAccessToken(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	var access string
	for _, c := range s.cookies {
		if c.Name == cookieAccess {
			access = c.Value
		}
	}
	if rec := refresh(t, mux, session{raw: []string{cookieRefresh + "=" + access}}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("an access token presented as a refresh token returned %d, want 401", rec.Code)
	}
}

// The UI decides between setup, login and the app from this one probe. It
// says nothing about the setup code or recovery: the status routes do.
func TestSessionProbe(t *testing.T) {
	t.Parallel()

	t.Run("unclaimed", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		if got := strings.TrimSpace(string(get(t, f.mux, "/api/v1/auth/session", session{}))); got != `{"claimed":false,"authenticated":false}` {
			t.Fatalf("unclaimed probe = %s", got)
		}
	})

	t.Run("claimed, anonymous", func(t *testing.T) {
		t.Parallel()
		_, mux := newGateMux(t)
		if got := strings.TrimSpace(string(get(t, mux, "/api/v1/auth/session", session{}))); got != `{"claimed":true,"authenticated":false}` {
			t.Fatalf("anonymous probe = %s", got)
		}
	})

	// The access cookie goes first, after fifteen minutes. The page renews
	// the session only when told there is a refresh token to try.
	t.Run("claimed, access token lapsed", func(t *testing.T) {
		t.Parallel()
		_, mux := newGateMux(t)
		_, s := login(t, mux, testUsername, testPassword)
		s.cookies = slices.DeleteFunc(s.cookies, func(c *http.Cookie) bool { return c.Name != cookieRefresh })
		if got := strings.TrimSpace(string(get(t, mux, "/api/v1/auth/session", s))); got != `{"claimed":true,"authenticated":false,"renewable":true}` {
			t.Fatalf("lapsed probe = %s", got)
		}
	})

	// A browser can keep the cookie of a session that has ended.
	t.Run("claimed, session over", func(t *testing.T) {
		t.Parallel()
		_, mux := newGateMux(t)
		_, s := login(t, mux, testUsername, testPassword)
		logout(t, mux, s)
		s.cookies = slices.DeleteFunc(s.cookies, func(c *http.Cookie) bool { return c.Name != cookieRefresh })
		if got := strings.TrimSpace(string(get(t, mux, "/api/v1/auth/session", s))); got != `{"claimed":true,"authenticated":false}` {
			t.Fatalf("probe with a dead cookie = %s", got)
		}
	})

	t.Run("claimed, signed in", func(t *testing.T) {
		t.Parallel()
		g, mux := newGateMux(t)
		_, s := login(t, mux, testUsername, testPassword)
		got := probe(t, mux, s)
		if !got.Claimed || !got.Authenticated || got.Username != testUsername || got.CSRFToken == "" {
			t.Fatalf("signed-in probe = %+v", got)
		}
		// A reload must recover a usable CSRF token, or the session survives
		// in the cookie while every RPC fails.
		if _, err := g.Authenticate(session{cookies: s.cookies, csrf: got.CSRFToken}.header()); err != nil {
			t.Fatalf("the token the probe returned does not authenticate: %v", err)
		}
	})
}

// The setup status is roots': how the operator on this host reads the
// code while setup is pending, and nothing at all once it is claimed.
func TestSetupStatus(t *testing.T) {
	t.Parallel()

	t.Run("pending", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		got := setupStatus(t, f.mux)
		if !got.NeedsSetup || got.DefaultUsername != setupcode.DefaultUsername || got.SetupCodeStep == nil || got.ExpiresAt == nil {
			t.Fatalf("pending setup status = %+v", got)
		}
		// The page shows the exact command, so it must be this host's.
		if want := securedir.ReadStep(got.SetupCodeStep.File); *got.SetupCodeStep != want {
			t.Fatalf("setup code step = %+v, want %+v", *got.SetupCodeStep, want)
		}
		if !got.ExpiresAt.After(time.Now()) {
			t.Errorf("the setup code expires at %v, already past", got.ExpiresAt)
		}
		// The path, never the code.
		if code := readFile(t, got.SetupCodeStep.File); code == "" {
			t.Fatal("the setup code file is empty")
		}
	})

	// A claimed daemon never names its operator to someone who has not signed
	// in, nor to someone who has: the body is the same for both.
	t.Run("claimed", func(t *testing.T) {
		t.Parallel()
		_, mux := newGateMux(t)
		_, s := login(t, mux, testUsername, testPassword)
		for _, caller := range []session{{}, s} {
			if got := strings.TrimSpace(string(get(t, mux, "/api/v1/setup/status", caller))); got != `{"needsSetup":false}` {
				t.Fatalf("claimed setup status = %s, want exactly {\"needsSetup\":false}", got)
			}
		}
	})
}

// The recovery status always says how to ask for a token, and says how to read
// it once the trigger produced one.
func TestRecoveryStatus(t *testing.T) {
	t.Parallel()

	t.Run("unclaimed", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		if got := strings.TrimSpace(string(get(t, f.mux, "/api/v1/recovery/status", session{}))); got != `{"active":false}` {
			t.Fatalf("unclaimed recovery status = %s", got)
		}
	})

	t.Run("claimed", func(t *testing.T) {
		t.Parallel()
		f := newClaimedFixture(t)
		idle := recoveryStatus(t, f.mux)
		if idle.Active || idle.TriggerStep == nil || idle.TokenStep != nil || idle.ExpiresAt != nil {
			t.Fatalf("recovery status with no request = %+v", idle)
		}
		if want := securedir.CreateStep(idle.TriggerStep.File); *idle.TriggerStep != want {
			t.Fatalf("recovery trigger step = %+v, want %+v", *idle.TriggerStep, want)
		}

		if err := os.WriteFile(idle.TriggerStep.File, nil, 0o600); err != nil {
			t.Fatalf("create the recovery trigger: %v", err)
		}
		active := recoveryStatus(t, f.mux)
		if !active.Active || active.TokenStep == nil || active.ExpiresAt == nil {
			t.Fatalf("recovery status after the trigger = %+v", active)
		}
		if want := securedir.ReadStep(active.TokenStep.File); *active.TokenStep != want {
			t.Fatalf("recovery token step = %+v, want %+v", *active.TokenStep, want)
		}
		if token := readFile(t, active.TokenStep.File); token == "" {
			t.Fatal("the recovery token file is empty")
		}
	})
}

// The routes moved under /api/v1 with the rest of the fleet; the old ones are
// gone, not aliased.
func TestTheOldAuthRoutesAreGone(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	for _, path := range []string{"/auth/session", "/auth/setup", "/auth/login", "/auth/logout", "/auth/refresh", "/auth/recover", "/auth/step-up"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s %s = %d, want 404", method, path, rec.Code)
			}
		}
	}
}

func setupBody(code, username, password string) string {
	return setupBodyWithUpdates(code, username, password, "on")
}

// setupBodyWithUpdates is setupBody with the update choice given; "" leaves
// the field out, as a setup page that skipped the step would.
func setupBodyWithUpdates(code, username, password, updates string) string {
	body := map[string]string{"code": code, "username": username, "password": password}
	if updates != "" {
		body["updates"] = updates
	}
	b, _ := json.Marshal(body)
	return string(b)
}

// The whole of first run: the setup code from the file, a chosen name and a
// password, and the browser is signed in. The code is spent and the store is
// claimed, so nothing can claim it again.
func TestSetupClaimsTheDaemonWithTheCodeFromTheFile(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	path := setupCodeFile(t, f.mux)
	code := readFile(t, path)

	rec := post(t, f.mux, "/api/v1/setup/complete", setupBody(code, testUsername, testPassword), "127.0.0.1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup returned %d, want 200: %s", rec.Code, rec.Body)
	}
	s := session{cookies: rec.Result().Cookies()}
	s = probeSession(t, f.mux, s)
	if _, err := f.gate.Authenticate(s.header()); err != nil {
		t.Fatalf("setup did not sign the browser in: %v", err)
	}
	account, err := f.store.Account()
	if err != nil || account.Username != testUsername {
		t.Fatalf("store after setup = %+v, %v", account, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the spent setup code file is still there: %v", err)
	}
	if rec, _ := login(t, f.mux, testUsername, testPassword); rec.Code != http.StatusOK {
		t.Fatalf("login with the password chosen at setup = %d", rec.Code)
	}
	if again := post(t, f.mux, "/api/v1/setup/complete", setupBody(code, "intruder", otherPassword), "127.0.0.1", nil); again.Code != http.StatusConflict {
		t.Fatalf("a second setup returned %d, want 409", again.Code)
	}
}

// The update choice is required, and refused before the code is spent: a
// setup page that skipped the step must not turn updates on by saying
// nothing, and the operator keeps the code to try again.
func TestSetupRequiresTheUpdateChoice(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	code := readFile(t, setupCodeFile(t, f.mux))

	for i, updates := range []string{"", "maybe", "ON"} {
		rec := post(t, f.mux, "/api/v1/setup/complete", setupBodyWithUpdates(code, testUsername, testPassword, updates), fmt.Sprintf("10.9.0.%d", i), nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("updates %q: setup = %d %q, want 400", updates, rec.Code, rec.Body)
		}
		if got := refusal(t, rec); got.Code != apierr.InvalidInput || got.Field != "updates" {
			t.Errorf("updates %q: refused as %+v, want invalid_input on updates", updates, got)
		}
		if claimed, _ := auth.Claimed(f.store); claimed {
			t.Fatalf("updates %q: a refused setup claimed the store", updates)
		}
		if _, err := os.Stat(filepath.Join(f.dataDir, update.SettingsName)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("updates %q: a refused setup wrote the update settings: %v", updates, err)
		}
	}
	if rec := post(t, f.mux, "/api/v1/setup/complete", setupBody(code, testUsername, testPassword), "10.9.1.1", nil); rec.Code != http.StatusOK {
		t.Fatalf("setup with the original code after refusals = %d, want 200: %s", rec.Code, rec.Body)
	}
}

// The choice is saved with the claim: on checks for releases, off is the
// air-gapped install that never calls out.
func TestSetupSavesTheUpdateChoice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		updates string
		want    update.Mode
	}{
		{"on", update.ModeCheck},
		{"off", update.ModeOff},
	}
	for _, tc := range tests {
		t.Run(tc.updates, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			code := readFile(t, setupCodeFile(t, f.mux))
			rec := post(t, f.mux, "/api/v1/setup/complete", setupBodyWithUpdates(code, testUsername, testPassword, tc.updates), "127.0.0.1", nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("setup = %d, want 200: %s", rec.Code, rec.Body)
			}
			settings, err := update.LoadSettings(f.dataDir)
			if err != nil {
				t.Fatalf("LoadSettings: %v", err)
			}
			if settings.Mode != tc.want {
				t.Errorf("update mode after setup with %q = %q, want %q", tc.updates, settings.Mode, tc.want)
			}
		})
	}
}

// A wrong code and a refused password both leave the code valid: a typo or a
// weak first choice must not send the operator back to the file.
func TestSetupRefusalsKeepTheCode(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	code := readFile(t, setupCodeFile(t, f.mux))

	tests := []struct {
		name, code, username, password string
		field, inMessage               string
	}{
		{"wrong code", "WRONG-CODE", testUsername, testPassword, "code", "setup code"},
		// The code gates the policy check: a wrong code with a weak password
		// is refused for the code, so zxcvbn never ran for it.
		{"wrong code, weak password", "WRONG-CODE", testUsername, "password1234", "code", "setup code"},
		{"short password", code, testUsername, "short", "password", "too short"},
		{"weak password", code, testUsername, "password1234", "password", "too easy to guess"},
		{"password built from the username", code, "lanternlantern", "lanternlantern1", "password", "too easy to guess"},
		{"empty username", code, "", testPassword, "username", "username"},
		{"padded username", code, " surveyor", testPassword, "username", "username"},
		{"username with a space", code, "site surveyor", testPassword, "username", "username"},
	}
	for i, tc := range tests {
		// A client per case, so the per-client budget is not what is tested.
		rec := post(t, f.mux, "/api/v1/setup/complete", setupBody(tc.code, tc.username, tc.password), fmt.Sprintf("10.1.0.%d", i), nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: setup = %d %q, want 400", tc.name, rec.Code, rec.Body)
		} else if got := refusal(t, rec); got.Code != apierr.InvalidInput || got.Field != tc.field ||
			!strings.Contains(got.Message, tc.inMessage) {
			t.Errorf("%s: setup refused as %+v, want invalid_input on %s saying %q", tc.name, got, tc.field, tc.inMessage)
		}
		if claimed, _ := auth.Claimed(f.store); claimed {
			t.Fatalf("%s: a refused setup claimed the store", tc.name)
		}
	}
	if rec := post(t, f.mux, "/api/v1/setup/complete", setupBody(code, testUsername, testPassword), "10.1.1.1", nil); rec.Code != http.StatusOK {
		t.Fatalf("setup with the original code after refusals = %d, want 200: %s", rec.Code, rec.Body)
	}
}

func TestSetupIsRateLimited(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for range auth.LoginAttemptLimit {
		post(t, f.mux, "/api/v1/setup/complete", setupBody("WRONG", testUsername, testPassword), "10.2.0.1", nil)
	}
	rec := post(t, f.mux, "/api/v1/setup/complete", setupBody("WRONG", testUsername, testPassword), "10.2.0.1", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("setup over the limit = %d, want 429", rec.Code)
	}
}

// Recovery replaces the password and clears every second factor in one write,
// and every session of the old password ends with it.
func TestRecoveryResetsThePasswordAndClearsSecondFactors(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	if err := f.store.Update(func(a *credstore.Account) error {
		a.TOTPSecret = "JBSWY3DPEHPK3PXP"
		return nil
	}); err != nil {
		t.Fatalf("enrol TOTP: %v", err)
	}
	_, old := login(t, f.mux, testUsername, testPassword)

	// The operator, on the host, asks for a token by creating the trigger.
	token, tokenFile := requestRecoveryToken(t, f)

	body := `{"token":"` + token + `","password":"` + otherPassword + `"}`
	if rec := post(t, f.mux, "/api/v1/recovery/complete", body, "127.0.0.1", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("recover returned %d, want 204: %s", rec.Code, rec.Body)
	}

	account, err := f.store.Account()
	if err != nil {
		t.Fatalf("Account: %v", err)
	}
	if account.TOTPSecret != "" || len(account.Passkeys) != 0 {
		t.Errorf("recovery left second factors: TOTP %q, %d passkeys", account.TOTPSecret, len(account.Passkeys))
	}
	if _, err := f.gate.Authenticate(old.header()); err == nil {
		t.Error("a session from before recovery still authenticates")
	}
	if rec, _ := login(t, f.mux, testUsername, testPassword); rec.Code != http.StatusUnauthorized {
		t.Errorf("the old password still logs in: %d", rec.Code)
	}
	if rec, _ := login(t, f.mux, testUsername, otherPassword); rec.Code != http.StatusOK {
		t.Errorf("the recovered password does not log in: %d", rec.Code)
	}
	if _, err := os.Stat(tokenFile); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the spent recovery token file is still there: %v", err)
	}
}

func TestRecoveryRefusesAWrongToken(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	body := `{"token":"WRONG","password":"` + otherPassword + `"}`
	rec := post(t, f.mux, "/api/v1/recovery/complete", body, "127.0.0.1", nil)
	if rec.Code != http.StatusBadRequest || refusal(t, rec).Field != "token" {
		t.Fatalf("recover with no token outstanding = %d %q, want 400 on the token", rec.Code, rec.Body)
	}
	if rec, _ := login(t, f.mux, testUsername, testPassword); rec.Code != http.StatusOK {
		t.Fatalf("a refused recovery changed the password: %d", rec.Code)
	}
}

// requestRecoveryToken creates the trigger and returns the token the daemon
// wrote and its file, the way the operator on the host does.
func requestRecoveryToken(t *testing.T, f *fixture) (token, file string) {
	t.Helper()
	if err := os.WriteFile(recoveryStatus(t, f.mux).TriggerStep.File, nil, 0o600); err != nil {
		t.Fatalf("create the recovery trigger: %v", err)
	}
	status := recoveryStatus(t, f.mux)
	if status.TokenStep == nil {
		t.Fatalf("the trigger produced no token: %+v", status)
	}
	return readFile(t, status.TokenStep.File), status.TokenStep.File
}

// Without the outstanding token nothing costly runs: no zxcvbn score and no
// Argon2 hash, so an anonymous caller cannot buy server work with requests.
func TestRecoveryChecksTheTokenBeforeAnyHashing(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	var hashed atomic.Int32
	auth.SetHasher(f.gate, func(p string) (string, error) {
		hashed.Add(1)
		return password.Hash(p)
	})

	cases := []struct{ name, token, password string }{
		{"no token outstanding", "WRONG", otherPassword},
		{"wrong token", "WRONG", otherPassword},
		{"wrong token, weak password", "WRONG", "password1234"},
	}
	for i, tc := range cases {
		if i == 1 {
			requestRecoveryToken(t, f)
		}
		body := `{"token":"` + tc.token + `","password":"` + tc.password + `"}`
		rec := post(t, f.mux, "/api/v1/recovery/complete", body, fmt.Sprintf("10.3.0.%d", i), nil)
		if rec.Code != http.StatusBadRequest || refusal(t, rec).Field != "token" {
			t.Errorf("%s: recover = %d %q, want 400 on the token", tc.name, rec.Code, rec.Body)
		}
	}
	if n := hashed.Load(); n != 0 {
		t.Fatalf("refused recoveries reached the hasher %d times, want 0", n)
	}
}

// Even holders of the valid token hash one at a time: the token is held for
// the whole claim, so concurrent requests queue rather than stacking 64 MiB
// hashes.
func TestRecoveryHashesOneAtATime(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	token, _ := requestRecoveryToken(t, f)

	var running, peak atomic.Int32
	auth.SetHasher(f.gate, func(string) (string, error) {
		n := running.Add(1)
		defer running.Add(-1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		// Failing keeps the token valid, so every request reaches the hasher.
		return "", errors.New("hash refused by the test")
	})

	var wg sync.WaitGroup
	body := `{"token":"` + token + `","password":"` + otherPassword + `"}`
	for i := range 6 {
		wg.Go(func() {
			post(t, f.mux, "/api/v1/recovery/complete", body, fmt.Sprintf("10.4.0.%d", i), nil)
		})
	}
	wg.Wait()
	if p := peak.Load(); p != 1 {
		t.Fatalf("peak concurrent recovery hashes = %d, want 1", p)
	}
}

// The setup page is reachable by anyone before the daemon is claimed; a wrong
// or missing code must never buy a password hash.
func TestSetupChecksTheCodeBeforeAnyHashing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	var hashed atomic.Int32
	auth.SetHasher(f.gate, func(p string) (string, error) {
		hashed.Add(1)
		return password.Hash(p)
	})
	for i, code := range []string{"WRONG-CODE", ""} {
		rec := post(t, f.mux, "/api/v1/setup/complete", setupBody(code, testUsername, testPassword), fmt.Sprintf("10.8.0.%d", i), nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("setup with code %q = %d, want 400", code, rec.Code)
		}
	}
	if n := hashed.Load(); n != 0 {
		t.Fatalf("refused setups reached the hasher %d times, want 0", n)
	}
	code := readFile(t, setupCodeFile(t, f.mux))
	if rec := post(t, f.mux, "/api/v1/setup/complete", setupBody(code, testUsername, testPassword), "10.8.1.1", nil); rec.Code != http.StatusOK {
		t.Fatalf("setup with the code = %d", rec.Code)
	}
	if n := hashed.Load(); n != 1 {
		t.Fatalf("a successful setup hashed %d times through the gate, want 1", n)
	}
}

// assertSameRefusal fails unless two refusals are identical once their
// request IDs, which are per request by design, are set aside.
func assertSameRefusal(t *testing.T, a, b *httptest.ResponseRecorder) {
	t.Helper()
	if a.Code != b.Code {
		t.Errorf("status %d vs %d", a.Code, b.Code)
	}
	idA, idB := refusal(t, a).RequestID, refusal(t, b).RequestID
	bodyA := strings.Replace(a.Body.String(), idA, "ID", 1)
	bodyB := strings.Replace(b.Body.String(), idB, "ID", 1)
	if bodyA != bodyB {
		t.Errorf("bodies differ:\n%s\n%s", bodyA, bodyB)
	}
	headers := func(h http.Header) http.Header {
		c := h.Clone()
		c.Del("X-Request-Id")
		return c
	}
	if ha, hb := headers(a.Header()), headers(b.Header()); fmt.Sprint(ha) != fmt.Sprint(hb) {
		t.Errorf("headers differ:\n%v\n%v", ha, hb)
	}
}

// An unclaimed daemon that cannot write its setup code answers setup/status
// with the fleet's 503, naming the log and the headless claim.
func TestSetupStatusCodeUnwritable(t *testing.T) {
	f := newFixture(t)
	auth.BreakSetupCodes(t, f.gate)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/setup/status", nil)
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("setup status = %d %s, want 503", rec.Code, rec.Body)
	}
	for _, want := range []string{`"code":"unavailable"`, "`trellisd setup --generate-password`"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("body = %s, want %s", rec.Body, want)
		}
	}
}

// A setup code directory that cannot be prepared does not stop the daemon:
// setup/status answers the fleet's 503, and issues a code as soon as the
// directory is repaired, with no restart (FR-F6).
func TestSetupDirRepairedWithoutARestart(t *testing.T) {
	dataDir := t.TempDir()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	// A file where the private directory belongs is refused by securedir.
	setupDir := auth.PathsFor(dataDir).Setup
	if err = os.WriteFile(setupDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	f := startGate(t, dataDir, store)
	status := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		f.mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/setup/status", nil))
		return rec
	}

	if rec := status(); rec.Code != http.StatusServiceUnavailable ||
		!strings.Contains(rec.Body.String(), "`trellisd setup") {
		t.Fatalf("setup status = %d %s, want the 503 that names `trellisd setup`", rec.Code, rec.Body)
	}
	if err = os.Remove(setupDir); err != nil {
		t.Fatal(err)
	}
	if rec := status(); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"needsSetup":true`) {
		t.Fatalf("setup status after the repair = %d %s, want a code to read", rec.Code, rec.Body)
	}
}
