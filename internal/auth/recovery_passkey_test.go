// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// The passkey recovery routes carry no CSRF token. Each test below pins one
// of the conditions that exemption rests on: the attempt budget, cookies a
// cross-site request cannot send, no reliance on a session, and a reset that
// ends every session.

// proveRecovery runs begin and finish with a from a browser holding h, and
// returns the finish answer and the browser's cookies after it.
func proveRecovery(t *testing.T, f *fixture, a *softAuthenticator, client string, h http.Header) (*httptest.ResponseRecorder, http.Header) {
	t.Helper()
	if h == nil {
		h = http.Header{}
	}
	begun := post(t, f.mux, "/api/v1/recovery/passkey/begin", "", client, h)
	if begun.Code != http.StatusOK {
		return begun, h
	}
	var options requestOptions
	if err := json.Unmarshal(begun.Body.Bytes(), &options); err != nil {
		t.Fatalf("recovery options: %v", err)
	}
	if options.UserVerification != "required" || options.RPID != testPasskeyRPID {
		t.Fatalf("recovery options %+v: want user verification on %s", options, testPasskeyRPID)
	}
	account, err := f.store.Account()
	if err != nil {
		t.Fatal(err)
	}
	finished := post(t, f.mux, "/api/v1/recovery/passkey/finish",
		string(a.assert(t, options.Challenge, account.UserHandle)), client, withCookies(h, begun))
	return finished, withCookies(h, finished)
}

type grant struct {
	Grant string `json:"grant"`
}

func readGrant(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("recovery finish returned %d: %s", rec.Code, rec.Body)
	}
	var out grant
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Grant == "" {
		t.Fatalf("recovery finish answered %q without a grant", rec.Body)
	}
	return out.Grant
}

func completeRecovery(t *testing.T, f *fixture, client string, h http.Header, token, password string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]string{"grant": token, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	return post(t, f.mux, "/api/v1/recovery/passkey/complete", string(body), client, h)
}

// enrolledPasskeyFixture is a passkey daemon whose operator holds a.
func enrolledPasskeyFixture(t *testing.T) (*fixture, *softAuthenticator) {
	t.Helper()
	f := newPasskeyFixture(t)
	a := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	enrolPasskey(t, f, signIn(t, f.mux), a, "Laptop")
	return f, a
}

// The reset ends every session and keeps the factors the operator proved.
func TestPasskeyRecoveryEndsEverySession(t *testing.T) {
	f, a := enrolledPasskeyFixture(t)
	if err := f.store.Update(func(acct *credstore.Account) error {
		acct.TOTPSecret = "JBSWY3DPEHPK3PXP"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	first, second := signIn(t, f.mux), signIn(t, f.mux)
	logs := captureLogs(t)

	finished, browser := proveRecovery(t, f, a, "10.1.0.1", nil)
	if rec := completeRecovery(t, f, "10.1.0.1", browser, readGrant(t, finished), otherPassword); rec.Code != http.StatusNoContent {
		t.Fatalf("complete returned %d: %s", rec.Code, rec.Body)
	}
	for i, s := range []session{first, second} {
		if p := probe(t, f.mux, s); p.Authenticated {
			t.Errorf("session %d survived the passkey reset", i)
		}
	}
	if rec, _ := login(t, f.mux, testUsername, testPassword); rec.Code != http.StatusUnauthorized {
		t.Errorf("the old password returned %d after the reset", rec.Code)
	}
	if rec, _ := login(t, f.mux, testUsername, otherPassword); rec.Code != http.StatusOK {
		t.Errorf("the new password returned %d after the reset: %s", rec.Code, rec.Body)
	}
	account, err := f.store.Account()
	if err != nil {
		t.Fatal(err)
	}
	if len(account.Passkeys) != 1 || account.TOTPSecret == "" {
		t.Errorf("the reset kept %d passkeys and TOTP %q, want both kept", len(account.Passkeys), account.TOTPSecret)
	}
	if !strings.Contains(logs.String(), "event=auth.recovery") {
		t.Errorf("the reset was not logged as auth.recovery:\n%s", logs)
	}
}

// A browser's session is no part of recovery: it neither stands in for the
// grant nor survives the reset.
func TestPasskeyRecoveryIgnoresTheCallersSession(t *testing.T) {
	f, a := enrolledPasskeyFixture(t)
	s := signIn(t, f.mux)

	if rec := completeRecovery(t, f, "10.2.0.1", s.header(), "not-a-grant", otherPassword); rec.Code != http.StatusUnauthorized {
		t.Fatalf("complete with a live session and no grant returned %d", rec.Code)
	}
	finished, browser := proveRecovery(t, f, a, "10.2.0.2", s.header())
	if rec := completeRecovery(t, f, "10.2.0.2", browser, readGrant(t, finished), otherPassword); rec.Code != http.StatusNoContent {
		t.Fatalf("complete from a signed-in browser returned %d: %s", rec.Code, rec.Body)
	}
	if p := probe(t, f.mux, s); p.Authenticated {
		t.Fatal("the recovering browser's own session survived the reset")
	}
}

// The ceremony and grant cookies are what a cross-site request cannot send.
func TestPasskeyRecoveryCookies(t *testing.T) {
	f, a := enrolledPasskeyFixture(t)
	begun := post(t, f.mux, "/api/v1/recovery/passkey/begin", "", "10.3.0.1", nil)
	finished, _ := proveRecovery(t, f, a, "10.3.0.2", nil)
	readGrant(t, finished)
	check := func(rec *httptest.ResponseRecorder, name, path string) {
		t.Helper()
		for _, c := range rec.Result().Cookies() {
			if c.Name != name || c.MaxAge < 0 {
				continue
			}
			if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != path || c.MaxAge == 0 {
				t.Errorf("cookie %+v: want HttpOnly, Secure, SameSite=Strict, scoped to %s", c, path)
			}
			return
		}
		t.Errorf("no %s cookie set", name)
	}
	check(begun, "trellis_passkey_recovery", "/api/v1/recovery/passkey/finish")
	check(finished, "trellis_recovery_grant", "/api/v1/recovery/passkey/complete")
}

// Each route spends from the client's attempt budget; a refused proof is
// logged but never counts toward the password lock.
func TestPasskeyRecoveryIsRateLimitedNotLocking(t *testing.T) {
	f, _ := enrolledPasskeyFixture(t)
	stranger := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin)
	logs := captureLogs(t)

	for i := range 5 {
		rec, _ := proveRecovery(t, f, stranger, "10.4.0."+string(rune('1'+i)), nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unknown passkey %d returned %d, want 401", i, rec.Code)
		}
	}
	if !strings.Contains(logs.String(), "event=auth.forbidden") {
		t.Fatalf("refused proofs were not logged as auth.forbidden:\n%s", logs)
	}
	if rec, _ := loginFrom(t, f.mux, testUsername, testPassword, "10.4.1.1"); rec.Code != http.StatusOK {
		t.Fatalf("the password after five refused proofs returned %d, want no lock", rec.Code)
	}

	for i, path := range []string{"begin", "finish", "complete"} {
		client := "10.4.2." + string(rune('1'+i))
		for range 5 {
			post(t, f.mux, "/api/v1/recovery/passkey/"+path, "{}", client, nil)
		}
		if rec := post(t, f.mux, "/api/v1/recovery/passkey/"+path, "{}", client, nil); rec.Code != http.StatusTooManyRequests {
			t.Errorf("a sixth %s returned %d, want 429", path, rec.Code)
		}
	}
}

// The new password is hashed on the gate's capped path, and only for a live
// grant: a caller without one never reaches Argon2.
func TestPasskeyRecoveryHashesOnlyForAGrant(t *testing.T) {
	f, a := enrolledPasskeyFixture(t)
	var hashed int
	auth.SetHasher(f.gate, func(plaintext string) (string, error) {
		hashed++
		return password.Hash(plaintext)
	})
	if rec := completeRecovery(t, f, "10.6.0.1", http.Header{}, "not-a-grant", otherPassword); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a made-up grant returned %d", rec.Code)
	}
	if hashed != 0 {
		t.Fatalf("a made-up grant reached the hasher %d times", hashed)
	}
	finished, browser := proveRecovery(t, f, a, "10.6.0.2", nil)
	if rec := completeRecovery(t, f, "10.6.0.2", browser, readGrant(t, finished), otherPassword); rec.Code != http.StatusNoContent {
		t.Fatalf("complete returned %d: %s", rec.Code, rec.Body)
	}
	if hashed != 1 {
		t.Fatalf("the reset hashed %d times, want once on the gate's hasher", hashed)
	}
}

func TestPasskeyRecoveryGrantRefusals(t *testing.T) {
	f, a := enrolledPasskeyFixture(t)
	finished, browser := proveRecovery(t, f, a, "10.5.0.1", nil)
	token := readGrant(t, finished)

	if rec := completeRecovery(t, f, "10.5.0.2", http.Header{}, token, otherPassword); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a grant from another browser returned %d", rec.Code)
	}
	rec := completeRecovery(t, f, "10.5.0.3", browser, token, "short")
	if rec.Code != http.StatusBadRequest || refusal(t, rec).Field != "password" {
		t.Fatalf("a refused password returned %d: %s", rec.Code, rec.Body)
	}
	if rec := completeRecovery(t, f, "10.5.0.4", browser, token, otherPassword); rec.Code != http.StatusNoContent {
		t.Fatalf("the grant after a refused password returned %d: %s", rec.Code, rec.Body)
	}
	if rec := completeRecovery(t, f, "10.5.0.5", browser, token, otherPassword); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a spent grant returned %d", rec.Code)
	}
}
