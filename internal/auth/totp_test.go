// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// clock is the authenticator's time; tick moves it one 30-second step, so a
// test can use a fresh code without waiting or tripping replay protection.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) tick() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(30 * time.Second)
}

// totpFixture is a claimed daemon on a controlled clock, with the test
// operator signed in.
type totpFixture struct {
	*fixture
	clock   *clock
	session session
}

func newTOTPFixture(t *testing.T) *totpFixture {
	t.Helper()
	f := newClaimedFixture(t)
	c := &clock{now: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)}
	auth.SetClock(f.gate, c.Now)
	rec, s := login(t, f.mux, testUsername, testPassword)
	if rec.Code != http.StatusOK {
		t.Fatalf("login = %d (%s)", rec.Code, rec.Body)
	}
	return &totpFixture{fixture: f, clock: c, session: s}
}

// code is secret's current code; it moves the clock on first, so every call
// returns a code no earlier call used.
func (f *totpFixture) code(t *testing.T, secret string) string {
	t.Helper()
	f.clock.tick()
	code, err := totp.GenerateCode(secret, f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// begin steps up s with the password and begins an enrolment.
func (f *totpFixture) begin(t *testing.T, s session) *httptest.ResponseRecorder {
	t.Helper()
	status, token := stepUp(t, f.mux, s, testPassword)
	if status != http.StatusOK {
		t.Fatalf("step-up = %d", status)
	}
	return post(t, f.mux, "/api/v1/auth/totp/begin", "", "10.0.0.1", with(s.header(), token))
}

func (f *totpFixture) confirm(t *testing.T, s session, code string) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, f.mux, "/api/v1/auth/totp/confirm", `{"code":"`+code+`"}`, "10.0.0.1", s.header())
}

// enrol sets up an authenticator for the signed-in operator and returns its
// secret.
func (f *totpFixture) enrol(t *testing.T) string {
	t.Helper()
	res := f.begin(t, f.session)
	if res.Code != http.StatusOK {
		t.Fatalf("begin = %d", res.Code)
	}
	var e struct {
		Secret string `json:"secret"`
		URI    string `json:"uri"`
	}
	if err := json.NewDecoder(res.Body).Decode(&e); err != nil || e.Secret == "" || e.URI == "" {
		t.Fatalf("begin answered %+v (%v)", e, err)
	}
	if res := f.confirm(t, f.session, f.code(t, e.Secret)); res.Code != http.StatusNoContent {
		t.Fatalf("confirm = %d", res.Code)
	}
	return e.Secret
}

func (f *totpFixture) enabled(t *testing.T) bool {
	t.Helper()
	var out struct {
		Enabled bool `json:"enabled"`
	}
	// A browser's GET carries the cookies only, no CSRF token.
	if err := json.Unmarshal(get(t, f.mux, "/api/v1/auth/totp", session{cookies: f.session.cookies}), &out); err != nil {
		t.Fatal(err)
	}
	return out.Enabled
}

// challenge signs in with the password and returns the MFA token the code
// step redeems.
func (f *totpFixture) challenge(t *testing.T, client string) string {
	t.Helper()
	rec, s := loginFrom(t, f.mux, testUsername, testPassword, client)
	var out struct {
		MFARequired bool   `json:"mfaRequired"`
		MFAToken    string `json:"mfaToken"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK || !out.MFARequired || out.MFAToken == "" {
		t.Fatalf("login = %d %q, want an MFA challenge", rec.Code, rec.Body)
	}
	if len(s.cookies) != 0 || s.csrf != "" {
		t.Fatal("the password step opened a session before the code step")
	}
	return out.MFAToken
}

func loginTOTP(t *testing.T, f *totpFixture, client, token, code string) *httptest.ResponseRecorder {
	t.Helper()
	body := fmt.Sprintf(`{"mfaToken":%q,"code":%q}`, token, code)
	return post(t, f.mux, "/api/v1/auth/login/totp", body, client, nil)
}

func TestTOTPSignIn(t *testing.T) {
	t.Parallel()
	f := newTOTPFixture(t)
	if f.enabled(t) {
		t.Fatal("a fresh account reports an authenticator")
	}
	secret := f.enrol(t)
	if !f.enabled(t) {
		t.Fatal("the confirmed authenticator is not reported")
	}

	res := loginTOTP(t, f, "10.0.0.2", f.challenge(t, "10.0.0.2"), f.code(t, secret))
	if res.Code != http.StatusOK {
		t.Fatalf("login/totp = %d", res.Code)
	}
	var out struct {
		Username  string `json:"username"`
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	s := session{cookies: res.Result().Cookies(), csrf: out.CSRFToken}
	if p := probe(t, f.mux, s); !p.Authenticated || p.Username != testUsername {
		t.Fatalf("after the code step the probe reads %+v", p)
	}
}

// The code step's refusals: a wrong code names the field, so the form keeps
// the code step; anything else is a spent or unknown challenge.
func TestTOTPSignInRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		attempt   func(t *testing.T, f *totpFixture, secret string) *httptest.ResponseRecorder
		wantField string
	}{
		{
			name: "wrong code",
			attempt: func(t *testing.T, f *totpFixture, secret string) *httptest.ResponseRecorder {
				return loginTOTP(t, f, "10.0.0.2", f.challenge(t, "10.0.0.2"), "000000")
			},
			wantField: "code",
		},
		{
			name: "replayed code",
			attempt: func(t *testing.T, f *totpFixture, secret string) *httptest.ResponseRecorder {
				code := f.code(t, secret)
				if res := loginTOTP(t, f, "10.0.0.2", f.challenge(t, "10.0.0.2"), code); res.Code != http.StatusOK {
					t.Fatalf("first use = %d", res.Code)
				}
				return loginTOTP(t, f, "10.0.0.3", f.challenge(t, "10.0.0.3"), code)
			},
			wantField: "code",
		},
		{
			name: "spent challenge",
			attempt: func(t *testing.T, f *totpFixture, secret string) *httptest.ResponseRecorder {
				token := f.challenge(t, "10.0.0.2")
				_ = loginTOTP(t, f, "10.0.0.2", token, "000000")
				return loginTOTP(t, f, "10.0.0.2", token, f.code(t, secret))
			},
		},
		{
			name: "unknown challenge",
			attempt: func(t *testing.T, f *totpFixture, secret string) *httptest.ResponseRecorder {
				return loginTOTP(t, f, "10.0.0.2", "not-a-challenge", f.code(t, secret))
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newTOTPFixture(t)
			res := tc.attempt(t, f, f.enrol(t))
			if res.Code != http.StatusUnauthorized {
				t.Fatalf("login/totp = %d, want 401", res.Code)
			}
			if len(res.Result().Cookies()) != 0 {
				t.Fatal("a refused code step set cookies")
			}
			var body struct {
				Code  string `json:"code"`
				Field string `json:"field"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Code != "unauthenticated" || body.Field != tc.wantField {
				t.Fatalf("refusal = %+v, want unauthenticated on field %q", body, tc.wantField)
			}
		})
	}
}

// Wrong codes count toward the same lock as wrong passwords.
func TestTOTPWrongCodesLockSignIn(t *testing.T) {
	t.Parallel()
	f := newTOTPFixture(t)
	f.enrol(t)
	for i := range 5 {
		client := fmt.Sprintf("10.0.1.%d", i)
		_ = loginTOTP(t, f, client, f.challenge(t, client), "000000")
	}
	rec, _ := loginFrom(t, f.mux, testUsername, testPassword, "10.0.2.1")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login after five wrong codes = %d (%s), want the locked 401", rec.Code, rec.Body)
	}
}

// A locked account gets no guess at the code step, even with the right code.
func TestTOTPLockedCodeStepOpensNoSession(t *testing.T) {
	t.Parallel()
	f := newTOTPFixture(t)
	secret := f.enrol(t)
	tokens := make([]string, 6)
	for i := range tokens {
		client := fmt.Sprintf("10.0.3.%d", i)
		tokens[i] = f.challenge(t, client)
	}
	for i := range 5 {
		_ = loginTOTP(t, f, fmt.Sprintf("10.0.3.%d", i), tokens[i], "000000")
	}
	res := loginTOTP(t, f, "10.0.3.5", tokens[5], f.code(t, secret))
	if res.Code == http.StatusOK || len(res.Result().Cookies()) != 0 {
		t.Fatalf("the right code on a locked account = %d with cookies, want a refusal", res.Code)
	}
}

// Enrolment needs a fresh step-up, and only the session that began it can
// confirm it.
func TestTOTPEnrolmentIsBound(t *testing.T) {
	t.Parallel()

	t.Run("begin without a step-up", func(t *testing.T) {
		t.Parallel()
		f := newTOTPFixture(t)
		rec := post(t, f.mux, "/api/v1/auth/totp/begin", "", "10.0.0.1", f.session.header())
		if b := refusal(t, rec); rec.Code != http.StatusForbidden || b.Field != auth.HeaderStepUp {
			t.Fatalf("begin = %d on %q, want 403 asking for a step-up", rec.Code, b.Field)
		}
	})

	t.Run("confirm without a begin", func(t *testing.T) {
		t.Parallel()
		f := newTOTPFixture(t)
		if res := f.confirm(t, f.session, "123456"); res.Code != http.StatusUnprocessableEntity {
			t.Fatalf("confirm = %d, want 422", res.Code)
		}
	})

	t.Run("confirm from another session", func(t *testing.T) {
		t.Parallel()
		f := newTOTPFixture(t)
		res := f.begin(t, f.session)
		var e struct {
			Secret string `json:"secret"`
		}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			t.Fatal(err)
		}
		_, other := loginFrom(t, f.mux, testUsername, testPassword, "10.0.0.9")
		if res := f.confirm(t, other, f.code(t, e.Secret)); res.Code != http.StatusUnprocessableEntity {
			t.Fatalf("confirm from another session = %d, want 422", res.Code)
		}
		if f.enabled(t) {
			t.Fatal("another session's confirm saved the factor")
		}
		// The refusal leaves the enrolment with the session that began it.
		if res := f.confirm(t, f.session, f.code(t, e.Secret)); res.Code != http.StatusNoContent {
			t.Fatalf("confirm from the beginning session = %d, want 204", res.Code)
		}
	})

	t.Run("wrong code keeps the enrolment", func(t *testing.T) {
		t.Parallel()
		f := newTOTPFixture(t)
		res := f.begin(t, f.session)
		var e struct {
			Secret string `json:"secret"`
		}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			t.Fatal(err)
		}
		if res := f.confirm(t, f.session, "000000"); res.Code != http.StatusBadRequest {
			t.Fatalf("wrong confirm = %d, want 400", res.Code)
		}
		if res := f.confirm(t, f.session, f.code(t, e.Secret)); res.Code != http.StatusNoContent {
			t.Fatalf("retried confirm = %d", res.Code)
		}
		if res := f.confirm(t, f.session, f.code(t, e.Secret)); res.Code != http.StatusUnprocessableEntity {
			t.Fatalf("second confirm of one begin = %d, want 422", res.Code)
		}
	})

	t.Run("begin when already enrolled", func(t *testing.T) {
		t.Parallel()
		f := newTOTPFixture(t)
		f.enrol(t)
		if res := f.begin(t, f.session); res.Code != http.StatusConflict {
			t.Fatalf("begin = %d, want 409", res.Code)
		}
	})
}

func TestTOTPRemove(t *testing.T) {
	t.Parallel()
	remove := func(t *testing.T, f *totpFixture, stepUpToken, code string) *httptest.ResponseRecorder {
		t.Helper()
		h := f.session.header()
		if stepUpToken != "" {
			h = with(h, stepUpToken)
		}
		return post(t, f.mux, "/api/v1/auth/totp/remove", `{"code":"`+code+`"}`, "10.0.0.1", h)
	}
	token := func(t *testing.T, f *totpFixture) string {
		t.Helper()
		_, tok := stepUp(t, f.mux, f.session, testPassword)
		return tok
	}

	tests := []struct {
		name       string
		stepUp     bool
		rightCode  bool
		wantStatus int
	}{
		{name: "step-up and current code", stepUp: true, rightCode: true, wantStatus: http.StatusNoContent},
		{name: "no step-up", stepUp: false, rightCode: true, wantStatus: http.StatusForbidden},
		{name: "wrong code", stepUp: true, rightCode: false, wantStatus: http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newTOTPFixture(t)
			secret := f.enrol(t)
			var tok string
			if tc.stepUp {
				tok = token(t, f)
			}
			code := "000000"
			if tc.rightCode {
				code = f.code(t, secret)
			}
			if res := remove(t, f, tok, code); res.Code != tc.wantStatus {
				t.Fatalf("remove = %d, want %d", res.Code, tc.wantStatus)
			}
			if want := tc.wantStatus != http.StatusNoContent; f.enabled(t) != want {
				t.Fatalf("enabled = %v after remove, want %v", !want, want)
			}
			if p := probe(t, f.mux, f.session); !p.Authenticated {
				t.Fatal("changing the factor ended the session")
			}
		})
	}
}
