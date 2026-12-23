// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// changePassword posts a password change from s's browser.
func changePassword(t *testing.T, mux *http.ServeMux, s session, current, next string) *httptest.ResponseRecorder {
	t.Helper()
	return changePasswordFrom(t, mux, s, current, next, "10.0.0.1")
}

func changePasswordFrom(t *testing.T, mux *http.ServeMux, s session, current, next, client string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]string{"currentPassword": current, "newPassword": next})
	if err != nil {
		t.Fatal(err)
	}
	return post(t, mux, "/api/v1/auth/password", string(body), client, s.header())
}

// A refused change answers in the fleet's error shape on the field at fault,
// writes nothing and keeps the caller signed in.
func TestPasswordChangeRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		session    func(session) session
		current    string
		next       string
		wantStatus int
		wantCode   string
		wantField  string
	}{
		{
			name: "wrong current password", session: func(s session) session { return s },
			current: "not-the-password", next: otherPassword,
			wantStatus: http.StatusForbidden, wantCode: "permission_denied", wantField: "password",
		},
		{
			name: "new password too weak", session: func(s session) session { return s },
			current: testPassword, next: "password",
			wantStatus: http.StatusBadRequest, wantCode: "invalid_input", wantField: "newPassword",
		},
		{
			name: "new password names the product", session: func(s session) session { return s },
			current: testPassword, next: "trellistrellis",
			wantStatus: http.StatusBadRequest, wantCode: "invalid_input", wantField: "newPassword",
		},
		{
			name: "new password is the current one", session: func(s session) session { return s },
			current: testPassword, next: testPassword,
			wantStatus: http.StatusBadRequest, wantCode: "invalid_input", wantField: "newPassword",
		},
		{
			name: "no CSRF token", session: func(s session) session { return session{cookies: s.cookies} },
			current: testPassword, next: otherPassword,
			wantStatus: http.StatusForbidden, wantCode: "permission_denied", wantField: "X-CSRF-Token",
		},
		{
			name: "no session", session: func(session) session { return session{} },
			current: testPassword, next: otherPassword,
			wantStatus: http.StatusUnauthorized, wantCode: "unauthenticated",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, mux := newGateMux(t)
			_, s := login(t, mux, testUsername, testPassword)
			rec := changePassword(t, mux, tc.session(s), tc.current, tc.next)
			b := refusal(t, rec)
			if rec.Code != tc.wantStatus || string(b.Code) != tc.wantCode || b.Field != tc.wantField {
				t.Fatalf("change = %d %s on %q, want %d %s on %q",
					rec.Code, b.Code, b.Field, tc.wantStatus, tc.wantCode, tc.wantField)
			}
			if p := probe(t, mux, s); !p.Authenticated {
				t.Fatal("a refused change ended the session")
			}
			if rec, _ := login(t, mux, testUsername, testPassword); rec.Code != http.StatusOK {
				t.Fatalf("old password after a refused change = %d, want 200", rec.Code)
			}
		})
	}
}

// Wrong current passwords count toward the sign-in lock, and a locked account
// is answered as rate limited, with the wait, even from a client with attempts
// left and with the right password.
func TestPasswordChangeLocks(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	for range 5 {
		if rec := changePassword(t, mux, s, "not-the-password", otherPassword); rec.Code != http.StatusForbidden {
			t.Fatalf("wrong current password = %d, want 403", rec.Code)
		}
	}
	rec := changePasswordFrom(t, mux, s, testPassword, otherPassword, "10.0.0.9")
	if b := refusal(t, rec); rec.Code != http.StatusTooManyRequests || string(b.Code) != "rate_limited" {
		t.Fatalf("change while locked = %d %s, want 429 rate_limited", rec.Code, b.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("a locked change carries no Retry-After")
	}
}

// A completed change hands the caller a new session and a new CSRF token, ends
// every other session, and the new password is the one that signs in.
func TestPasswordChange(t *testing.T) {
	t.Parallel()
	_, mux := newGateMux(t)
	_, caller := login(t, mux, testUsername, testPassword)
	_, other := loginFrom(t, mux, testUsername, testPassword, "10.0.0.9")

	rec := changePassword(t, mux, caller, testPassword, otherPassword)
	if rec.Code != http.StatusOK {
		t.Fatalf("change = %d (%s), want 200", rec.Code, rec.Body)
	}
	renewed := renewedSession(t, rec)
	if renewed.csrf == "" || renewed.csrf == caller.csrf {
		t.Fatal("the change did not hand back a new CSRF token")
	}
	if p := probe(t, mux, renewed); !p.Authenticated {
		t.Fatal("the caller's new session is not signed in")
	}
	// The new session's token is what the next mutation carries.
	if code, _ := stepUp(t, mux, renewed, otherPassword); code != http.StatusOK {
		t.Fatalf("step-up on the new session = %d, want 200", code)
	}
	for name, s := range map[string]session{"the caller's old session": caller, "another session": other} {
		if p := probe(t, mux, s); p.Authenticated {
			t.Errorf("%s survived the change", name)
		}
	}
	if rec, _ := login(t, mux, testUsername, testPassword); rec.Code != http.StatusUnauthorized {
		t.Errorf("old password after the change = %d, want 401", rec.Code)
	}
	if rec, _ := login(t, mux, testUsername, otherPassword); rec.Code != http.StatusOK {
		t.Errorf("new password after the change = %d, want 200", rec.Code)
	}
}
