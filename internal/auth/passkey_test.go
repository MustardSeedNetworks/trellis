// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

// The default relying party: https://localhost on the bound port.
const (
	testPasskeyPort   = 8446
	testPasskeyRPID   = "localhost"
	testPasskeyOrigin = "https://localhost:8446"
)

// newPasskeyFixture is a claimed daemon with passkeys on for the default
// relying party.
func newPasskeyFixture(t *testing.T) *fixture {
	t.Helper()
	f := newClaimedFixture(t)
	if err := f.gate.EnablePasskeys("", testPasskeyPort); err != nil {
		t.Fatalf("EnablePasskeys: %v", err)
	}
	return f
}

// send sends a request a browser holding h would send, from client.
func send(t *testing.T, mux *http.ServeMux, method, path, body, client string, h http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if h != nil {
		req.Header = h
	}
	req.RemoteAddr = client + ":54321"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// signIn is the test operator's password session.
func signIn(t *testing.T, mux *http.ServeMux) session {
	t.Helper()
	rec, s := login(t, mux, testUsername, testPassword)
	if rec.Code != http.StatusOK {
		t.Fatalf("login returned %d: %s", rec.Code, rec.Body)
	}
	return s
}

// withCookies returns h carrying the cookies rec set as well.
func withCookies(h http.Header, rec *httptest.ResponseRecorder) http.Header {
	h = h.Clone()
	for _, c := range rec.Result().Cookies() {
		h.Add("Cookie", c.Name+"="+c.Value)
	}
	return h
}

type creationOptions struct {
	Challenge string `json:"challenge"`
	RP        struct {
		ID string `json:"id"`
	} `json:"rp"`
	User struct {
		ID string `json:"id"`
	} `json:"user"`
	AuthenticatorSelection struct {
		ResidentKey      string `json:"residentKey"`
		UserVerification string `json:"userVerification"`
	} `json:"authenticatorSelection"`
}

type requestOptions struct {
	Challenge        string `json:"challenge"`
	RPID             string `json:"rpId"`
	UserVerification string `json:"userVerification"`
}

// beginRegistration steps up and begins adding a passkey for s.
func beginRegistration(t *testing.T, f *fixture, s session) (*httptest.ResponseRecorder, creationOptions) {
	t.Helper()
	status, token := stepUp(t, f.mux, s, testPassword)
	if status != http.StatusOK {
		t.Fatalf("step-up returned %d", status)
	}
	rec := post(t, f.mux, "/api/v1/auth/passkeys/begin", "", "10.0.0.1", with(s.header(), token))
	var options creationOptions
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &options); err != nil {
			t.Fatalf("registration options: %v", err)
		}
	}
	return rec, options
}

// finishRegistration posts credential under name from a browser holding h.
func finishRegistration(t *testing.T, f *fixture, h http.Header, name string, credential json.RawMessage) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]any{"name": name, "credential": credential})
	if err != nil {
		t.Fatal(err)
	}
	return post(t, f.mux, "/api/v1/auth/passkeys/finish", string(body), "10.0.0.1", h)
}

// enrolPasskey adds a passkey held by a to the account, through s.
func enrolPasskey(t *testing.T, f *fixture, s session, a *softAuthenticator, name string) {
	t.Helper()
	begun, options := beginRegistration(t, f, s)
	if begun.Code != http.StatusOK {
		t.Fatalf("passkey begin returned %d: %s", begun.Code, begun.Body)
	}
	rec := finishRegistration(t, f, withCookies(s.header(), begun), name, a.register(t, options.Challenge))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("passkey finish returned %d: %s", rec.Code, rec.Body)
	}
}

// passkeySignIn runs the sign-in ceremony with a from client.
func passkeySignIn(t *testing.T, f *fixture, a *softAuthenticator, client string) *httptest.ResponseRecorder {
	t.Helper()
	begun := post(t, f.mux, "/api/v1/auth/login/passkey/begin", "", client, nil)
	if begun.Code != http.StatusOK {
		return begun
	}
	var options requestOptions
	if err := json.Unmarshal(begun.Body.Bytes(), &options); err != nil {
		t.Fatalf("sign-in options: %v", err)
	}
	account, err := f.store.Account()
	if err != nil {
		t.Fatal(err)
	}
	return post(t, f.mux, "/api/v1/auth/login/passkey/finish",
		string(a.assert(t, options.Challenge, account.UserHandle)), client, withCookies(http.Header{}, begun))
}

type listedPasskey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

func listPasskeys(t *testing.T, f *fixture, s session) []listedPasskey {
	t.Helper()
	var out []listedPasskey
	if err := json.Unmarshal(get(t, f.mux, "/api/v1/auth/passkeys", s), &out); err != nil {
		t.Fatalf("passkey list: %v", err)
	}
	return out
}

func TestPasskeyEnrolAndSignIn(t *testing.T) {
	f := newPasskeyFixture(t)
	s := signIn(t, f.mux)
	if got := listPasskeys(t, f, s); len(got) != 0 {
		t.Fatalf("new account lists passkeys: %+v", got)
	}

	begun, options := beginRegistration(t, f, s)
	if begun.Code != http.StatusOK {
		t.Fatalf("begin returned %d: %s", begun.Code, begun.Body)
	}
	if options.RP.ID != testPasskeyRPID || options.Challenge == "" || options.User.ID == "" ||
		options.AuthenticatorSelection.ResidentKey != "required" ||
		options.AuthenticatorSelection.UserVerification != "required" {
		t.Fatalf("registration options %+v: want a discoverable, verified credential for %s", options, testPasskeyRPID)
	}
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	if rec := finishRegistration(t, f, withCookies(s.header(), begun), "  Laptop  ", a.register(t, options.Challenge)); rec.Code != http.StatusNoContent {
		t.Fatalf("finish returned %d: %s", rec.Code, rec.Body)
	}
	listed := listPasskeys(t, f, s)
	if len(listed) != 1 || listed[0].Name != "Laptop" || listed[0].ID == "" || listed[0].CreatedAt.IsZero() || listed[0].LastUsedAt != nil {
		t.Fatalf("after enrolment the list is %+v, want one unused passkey named Laptop", listed)
	}

	rec := passkeySignIn(t, f, a, "10.0.0.2")
	if rec.Code != http.StatusOK {
		t.Fatalf("passkey sign-in returned %d: %s", rec.Code, rec.Body)
	}
	signedIn := renewedSession(t, rec)
	if p := probe(t, f.mux, signedIn); !p.Authenticated || p.Username != testUsername {
		t.Fatalf("the passkey session probes as %+v", p)
	}
	if after := listPasskeys(t, f, signedIn); len(after) != 1 || after[0].LastUsedAt == nil {
		t.Fatalf("after a sign-in the list is %+v, want a last use", after)
	}
}

// A passkey proves the operator without the password, so it signs in while
// the password lock is on and lifts it.
func TestPasskeySignInLiftsThePasswordLock(t *testing.T) {
	f := newPasskeyFixture(t)
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	enrolPasskey(t, f, signIn(t, f.mux), a, "Laptop")

	for i := range 5 {
		rec, _ := loginFrom(t, f.mux, testUsername, otherPassword, "10.0.1."+string(rune('1'+i)))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong password %d returned %d", i, rec.Code)
		}
	}
	if rec, _ := loginFrom(t, f.mux, testUsername, testPassword, "10.0.2.1"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the right password under the lock returned %d, want the lock's 401", rec.Code)
	}
	if rec := passkeySignIn(t, f, a, "10.0.2.2"); rec.Code != http.StatusOK {
		t.Fatalf("passkey sign-in under the lock returned %d: %s", rec.Code, rec.Body)
	}
	if rec, _ := loginFrom(t, f.mux, testUsername, testPassword, "10.0.2.3"); rec.Code != http.StatusOK {
		t.Fatalf("the password after a passkey sign-in returned %d, want the lock lifted", rec.Code)
	}
}

// A passkey is a whole sign-in, not a first factor: an account with an
// authenticator app still signs in with a passkey alone, as in Seed and
// auth-ui's SignIn contract. The app stays the second factor after a password.
func TestPasskeySignInNeedsNoAuthenticatorCode(t *testing.T) {
	f := newPasskeyFixture(t)
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	enrolPasskey(t, f, signIn(t, f.mux), a, "Laptop")
	if err := f.store.Update(func(acct *credstore.Account) error {
		acct.TOTPSecret = "JBSWY3DPEHPK3PXP"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if rec, _ := login(t, f.mux, testUsername, testPassword); !strings.Contains(rec.Body.String(), `"mfaRequired":true`) {
		t.Fatalf("the password with TOTP enrolled answered %s, want the code step", rec.Body)
	}
	rec := passkeySignIn(t, f, a, "10.0.7.1")
	if rec.Code != http.StatusOK {
		t.Fatalf("passkey sign-in with TOTP enrolled returned %d: %s", rec.Code, rec.Body)
	}
	if p := probe(t, f.mux, renewedSession(t, rec)); !p.Authenticated {
		t.Fatal("the passkey sign-in opened no session")
	}
}

// A refused assertion is no password guess: it is logged and spends the
// client's attempts, but never locks the password.
func TestFailedPasskeyAssertionsDoNotLock(t *testing.T) {
	f := newPasskeyFixture(t)
	enrolPasskey(t, f, signIn(t, f.mux), newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin), "Laptop")
	logs := captureLogs(t)
	stranger := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)

	for i := range 3 {
		// Each sign-in spends two attempts: begin and finish.
		rec := passkeySignIn(t, f, stranger, "10.0.3."+string(rune('1'+i)))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unknown passkey %d returned %d, want 401", i, rec.Code)
		}
		if body := refusal(t, rec); body.Code != "unauthenticated" || body.Field != "" {
			t.Fatalf("unknown passkey refusal %+v", body)
		}
	}
	if !strings.Contains(logs.String(), "event=auth.forbidden") || !strings.Contains(logs.String(), "reason=credentials") {
		t.Fatalf("refused assertions were not logged as auth.forbidden:\n%s", logs)
	}
	if rec, _ := loginFrom(t, f.mux, testUsername, testPassword, "10.0.4.1"); rec.Code != http.StatusOK {
		t.Fatalf("the password after refused assertions returned %d, want no lock", rec.Code)
	}

	// The attempt budget still applies: one client gets five.
	for range 2 {
		passkeySignIn(t, f, stranger, "10.0.5.1")
	}
	post(t, f.mux, "/api/v1/auth/login/passkey/begin", "", "10.0.5.1", nil)
	if rec := post(t, f.mux, "/api/v1/auth/login/passkey/begin", "", "10.0.5.1", nil); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("a sixth passkey attempt returned %d, want 429", rec.Code)
	}
}

func TestPasskeyRegistrationIsBound(t *testing.T) {
	f := newPasskeyFixture(t)
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	first := signIn(t, f.mux)
	second := signIn(t, f.mux)

	t.Run("begin needs a step-up", func(t *testing.T) {
		rec := post(t, f.mux, "/api/v1/auth/passkeys/begin", "", "10.0.0.1", first.header())
		if rec.Code != http.StatusForbidden || refusal(t, rec).Field != auth.HeaderStepUp {
			t.Fatalf("begin without a step-up returned %d: %s", rec.Code, rec.Body)
		}
	})
	t.Run("begin needs the CSRF token", func(t *testing.T) {
		rec := post(t, f.mux, "/api/v1/auth/passkeys/begin", "", "10.0.0.1", session{cookies: first.cookies}.header())
		if rec.Code != http.StatusForbidden {
			t.Fatalf("begin without CSRF returned %d", rec.Code)
		}
	})
	t.Run("finish without begin", func(t *testing.T) {
		rec := finishRegistration(t, f, first.header(), "Laptop", a.register(t, "AAAA"))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("finish without begin returned %d: %s", rec.Code, rec.Body)
		}
	})
	t.Run("another session cannot finish", func(t *testing.T) {
		begun, options := beginRegistration(t, f, first)
		ceremony := withCookies(second.header(), begun)
		if rec := finishRegistration(t, f, ceremony, "Laptop", a.register(t, options.Challenge)); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("finish from another session returned %d: %s", rec.Code, rec.Body)
		}
		// A foreign session does not spend it; a failed verification does.
		owner := withCookies(first.header(), begun)
		if rec := finishRegistration(t, f, owner, "Laptop", a.register(t, "AAAA")); rec.Code != http.StatusBadRequest {
			t.Fatalf("the owner's finish with a wrong challenge returned %d: %s", rec.Code, rec.Body)
		}
		if rec := finishRegistration(t, f, owner, "Laptop", a.register(t, options.Challenge)); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("finish after a spent ceremony returned %d", rec.Code)
		}
	})
	t.Run("a credential for another origin", func(t *testing.T) {
		begun, options := beginRegistration(t, f, first)
		elsewhere := newSoftAuthenticator(t, testPasskeyRPID, "https://127.0.0.1:8446")
		rec := finishRegistration(t, f, withCookies(first.header(), begun), "Laptop", elsewhere.register(t, options.Challenge))
		if rec.Code != http.StatusBadRequest || refusal(t, rec).Field != "credential" {
			t.Fatalf("a credential from another origin returned %d: %s", rec.Code, rec.Body)
		}
	})
	t.Run("a bad name", func(t *testing.T) {
		begun, options := beginRegistration(t, f, first)
		rec := finishRegistration(t, f, withCookies(first.header(), begun), strings.Repeat("x", 65), a.register(t, options.Challenge))
		if rec.Code != http.StatusBadRequest || refusal(t, rec).Field != "name" {
			t.Fatalf("a 65-character name returned %d: %s", rec.Code, rec.Body)
		}
	})
	if got := listPasskeys(t, f, first); len(got) != 0 {
		t.Fatalf("refused registrations saved %+v", got)
	}
}

func TestPasskeyRenameAndRemove(t *testing.T) {
	f := newPasskeyFixture(t)
	s := signIn(t, f.mux)
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	enrolPasskey(t, f, s, a, "Laptop")
	id := listPasskeys(t, f, s)[0].ID

	if rec := send(t, f.mux, http.MethodPatch, "/api/v1/auth/passkeys/"+id, `{"name":"Work laptop"}`, "10.0.0.1", s.header()); rec.Code != http.StatusNoContent {
		t.Fatalf("rename returned %d: %s", rec.Code, rec.Body)
	}
	if got := listPasskeys(t, f, s)[0].Name; got != "Work laptop" {
		t.Fatalf("renamed passkey is %q", got)
	}
	if rec := send(t, f.mux, http.MethodPatch, "/api/v1/auth/passkeys/nope", `{"name":"x"}`, "10.0.0.1", s.header()); rec.Code != http.StatusNotFound {
		t.Fatalf("renaming an unknown passkey returned %d", rec.Code)
	}
	if rec := send(t, f.mux, http.MethodDelete, "/api/v1/auth/passkeys/"+id, "", "10.0.0.1", s.header()); rec.Code != http.StatusForbidden {
		t.Fatalf("remove without a step-up returned %d", rec.Code)
	}
	_, token := stepUp(t, f.mux, s, testPassword)
	if rec := send(t, f.mux, http.MethodDelete, "/api/v1/auth/passkeys/"+id, "", "10.0.0.1", with(s.header(), token)); rec.Code != http.StatusNoContent {
		t.Fatalf("remove returned %d: %s", rec.Code, rec.Body)
	}
	if got := listPasskeys(t, f, s); len(got) != 0 {
		t.Fatalf("after removal the list is %+v", got)
	}
	if rec := passkeySignIn(t, f, a, "10.0.0.9"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a removed passkey signed in: %d", rec.Code)
	}
}

func TestPasskeyCeremonyCookies(t *testing.T) {
	f := newPasskeyFixture(t)
	s := signIn(t, f.mux)
	begun, _ := beginRegistration(t, f, s)
	login := post(t, f.mux, "/api/v1/auth/login/passkey/begin", "", "10.0.0.3", nil)
	for path, rec := range map[string]*httptest.ResponseRecorder{
		"/api/v1/auth/passkeys/finish":      begun,
		"/api/v1/auth/login/passkey/finish": login,
	} {
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("begin for %s set %d cookies", path, len(cookies))
		}
		c := cookies[0]
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != path || c.MaxAge <= 0 {
			t.Errorf("ceremony cookie %+v: want HttpOnly, Secure, SameSite=Strict, scoped to %s", c, path)
		}
	}
}

func TestPasskeysOffWithoutARelyingParty(t *testing.T) {
	f := newClaimedFixture(t)
	s := signIn(t, f.mux)
	var p struct {
		PasskeyOrigin string `json:"passkeyOrigin"`
	}
	if err := json.Unmarshal(get(t, f.mux, "/api/v1/auth/session", session{}), &p); err != nil || p.PasskeyOrigin != "" {
		t.Fatalf("passkeys off, the probe names origin %q (%v)", p.PasskeyOrigin, err)
	}
	if rec := post(t, f.mux, "/api/v1/auth/login/passkey/begin", "", "10.0.0.1", nil); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("passkey sign-in with passkeys off returned %d", rec.Code)
	}
	_, token := stepUp(t, f.mux, s, testPassword)
	if rec := post(t, f.mux, "/api/v1/auth/passkeys/begin", "", "10.0.0.1", with(s.header(), token)); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("passkey enrolment with passkeys off returned %d", rec.Code)
	}

	if err := f.gate.EnablePasskeys("", testPasskeyPort); err != nil {
		t.Fatal(err)
	}
	for _, s := range []session{{}, s} {
		if err := json.Unmarshal(get(t, f.mux, "/api/v1/auth/session", s), &p); err != nil || p.PasskeyOrigin != testPasskeyOrigin {
			t.Fatalf("passkeys on, the probe names origin %q (%v), want %s", p.PasskeyOrigin, err, testPasskeyOrigin)
		}
	}
}

func TestValidatePublicOrigin(t *testing.T) {
	for origin, ok := range map[string]bool{
		"https://trellis.example.com":      true,
		"https://trellis.example.com:8446": true,
		"http://trellis.example.com":       false,
		"https://192.0.2.10:8446":          false,
		"https://[::1]:8446":               false,
		"https://trellis.example.com/app":  false,
		"https://user@trellis.example.com": false,
		"trellis.example.com":              false,
	} {
		if err := auth.ValidatePublicOrigin(origin); (err == nil) != ok {
			t.Errorf("ValidatePublicOrigin(%q) = %v, want ok=%v", origin, err, ok)
		}
	}
}

// Recovery from the host file clears every passkey, and a sign-in ceremony
// begun before it cannot finish after.
func TestFileRecoveryClearsPasskeys(t *testing.T) {
	f := newPasskeyFixture(t)
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	enrolPasskey(t, f, signIn(t, f.mux), a, "Laptop")
	token, _ := requestRecoveryToken(t, f)
	body := `{"token":"` + token + `","password":"` + otherPassword + `"}`
	if rec := post(t, f.mux, "/api/v1/recovery/complete", body, "127.0.0.1", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("recover returned %d: %s", rec.Code, rec.Body)
	}
	account, err := f.store.Account()
	if err != nil {
		t.Fatal(err)
	}
	if len(account.Passkeys) != 0 {
		t.Fatalf("file recovery left %d passkeys", len(account.Passkeys))
	}
	if rec := passkeySignIn(t, f, a, "10.0.6.1"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a passkey cleared by recovery signed in: %d", rec.Code)
	}
}

// A passkey no account here holds, a prompt that is gone and an answer that does
// not verify get one sentence, which says what to do.
func TestRefusedPasskeysReadAlike(t *testing.T) {
	t.Parallel()
	f, _ := enrolledPasskeyFixture(t)
	unknown := passkeySignIn(t, f, newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin), "10.9.1.1")
	got := refusal(t, unknown)
	if unknown.Code != http.StatusUnauthorized || got.Text == nil || got.Text.Code != string(i18n.RefusedPasskeyUnknown) {
		t.Fatalf("an unknown passkey = %d %s", unknown.Code, unknown.Body)
	}
	noPrompt := post(t, f.mux, "/api/v1/auth/login/passkey/finish", "{}", "10.9.1.2", nil)
	if again := refusal(t, noPrompt); noPrompt.Code != unknown.Code || again.Message != got.Message || again.Hint != got.Hint {
		t.Errorf("a prompt that is gone = %s, want the answer to an unknown passkey %s", noPrompt.Body, unknown.Body)
	}
}
