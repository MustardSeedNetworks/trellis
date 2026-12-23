// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// stepUp asks for a step-up token with password, from s's browser.
func stepUp(t *testing.T, mux *http.ServeMux, s session, password string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"password": password})
	if err != nil {
		t.Fatal(err)
	}
	rec := post(t, mux, "/api/v1/auth/step-up", string(body), "10.0.0.1", s.header())
	var out struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expiresAt"`
	}
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Token == "" || out.ExpiresAt.IsZero() {
			t.Fatalf("step-up answered 200 without a token and expiry: %q", rec.Body.String())
		}
	}
	return rec.Code, out.Token
}

// with returns h with a step-up token added.
func with(h http.Header, token string) http.Header {
	h = h.Clone()
	h.Set(auth.HeaderStepUp, token)
	return h
}

// The step-up route itself: only the signed-in browser, proven by its CSRF
// token, gets a token, and only for the right password. A wrong one is a 403 on
// the password field, never a 401, so the UI keeps the operator signed in.
func TestStepUpGrant(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		session    func(session) session
		password   string
		wantStatus int
		wantCode   string
		wantField  string
	}{
		{name: "right password", session: func(s session) session { return s }, password: testPassword, wantStatus: http.StatusOK},
		{
			name: "wrong password", session: func(s session) session { return s }, password: "not-the-password",
			wantStatus: http.StatusForbidden, wantCode: "permission_denied", wantField: "password",
		},
		{
			name: "no session", session: func(session) session { return session{} }, password: testPassword,
			wantStatus: http.StatusUnauthorized, wantCode: "unauthenticated",
		},
		{
			name: "session without its CSRF token", session: func(s session) session { return session{cookies: s.cookies} },
			password: testPassword, wantStatus: http.StatusForbidden, wantCode: "permission_denied", wantField: "X-CSRF-Token",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, mux := newGateMux(t)
			_, s := login(t, mux, testUsername, testPassword)
			rec := post(t, mux, "/api/v1/auth/step-up", `{"password":"`+tc.password+`"}`, "10.0.0.1", tc.session(s).header())
			if rec.Code != tc.wantStatus {
				t.Fatalf("step-up = %d, want %d (%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == http.StatusOK {
				return
			}
			got := refusal(t, rec)
			if string(got.Code) != tc.wantCode || got.Field != tc.wantField {
				t.Errorf("refusal = %+v, want code %s field %q", got, tc.wantCode, tc.wantField)
			}
		})
	}
}

// Wrong step-up passwords count toward the sign-in lock: after the limit, the
// right password is refused at sign-in too.
func TestStepUpFailuresCountTowardTheSignInLock(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	for range 5 {
		if code, _ := stepUp(t, mux, s, "not-the-password"); code != http.StatusForbidden {
			t.Fatalf("wrong step-up password = %d, want 403", code)
		}
	}
	rec, _ := loginFrom(t, mux, testUsername, testPassword, "10.0.0.2")
	if rec.Code == http.StatusOK {
		t.Fatal("sign-in succeeded after five wrong step-up passwords; the lock did not count them")
	}
}

// A host action needs a token minted for the caller's own session, once.
func TestHostActionNeedsAStepUp(t *testing.T) {
	t.Parallel()
	g, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	_, other := loginFrom(t, mux, testUsername, testPassword, "10.0.0.3")

	guarded := func(h http.Header) (bool, error) {
		return call(t, g, h, connect.StreamTypeUnary, testProcedure)
	}
	isStepUpRequired := func(err error) bool {
		var ce *connect.Error
		return errors.As(err, &ce) && ce.Code() == connect.CodePermissionDenied
	}

	if reached, err := guarded(s.header()); reached || !isStepUpRequired(err) {
		t.Fatalf("host action without a token: reached=%v err=%v, want refused as permission_denied", reached, err)
	}
	if reached, err := guarded(with(s.header(), "forged")); reached || !isStepUpRequired(err) {
		t.Fatalf("host action with a forged token: reached=%v err=%v", reached, err)
	}

	_, token := stepUp(t, mux, s, testPassword)
	if reached, err := guarded(with(other.header(), token)); reached || !isStepUpRequired(err) {
		t.Fatalf("another session's token was accepted: reached=%v err=%v", reached, err)
	}

	_, token = stepUp(t, mux, s, testPassword)
	if reached, err := guarded(with(s.header(), token)); !reached || err != nil {
		t.Fatalf("host action with a fresh token: reached=%v err=%v, want served", reached, err)
	}
	if reached, err := guarded(with(s.header(), token)); reached || !isStepUpRequired(err) {
		t.Fatalf("a spent token was accepted again: reached=%v err=%v", reached, err)
	}

	// A host action without a session is refused as unauthenticated, before
	// any token is looked at.
	if _, err := guarded(with(session{}.header(), token)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("anonymous host action refused with %v, want unauthenticated", connect.CodeOf(err))
	}
}

// Procedures not listed as host actions need only the session.
func TestOrdinaryRPCNeedsNoStepUp(t *testing.T) {
	t.Parallel()
	g, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	if reached, err := call(t, g, s.header(), connect.StreamTypeUnary, "/trellis.test.v1.TestService/Other"); !reached || err != nil {
		t.Fatalf("an ordinary RPC was held to a step-up: reached=%v err=%v", reached, err)
	}
}
