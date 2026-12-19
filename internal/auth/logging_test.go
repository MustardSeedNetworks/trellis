// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// captureLogs routes the default logger into a buffer for the test. It
// changes process-wide state, so tests using it do not run in parallel.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

// People type their password into the username field. A failed login whose
// name is not the account's must never put that text in the log; one that
// names the account may, since the name is already known.
func TestFailedLoginNeverLogsAnUnknownUsername(t *testing.T) {
	_, mux := newGateMux(t)
	logs := captureLogs(t)

	typed := "my-password-typed-in-the-wrong-box"
	// Enough failures from separate clients to lock the account, so both the
	// wrong-name and the locked branch run with the unknown name.
	for i := range 7 {
		loginFrom(t, mux, typed, "anything", fmt.Sprintf("10.5.0.%d", i))
	}
	for i := range 6 {
		loginFrom(t, mux, testUsername, "wrong", fmt.Sprintf("10.6.0.%d", i))
	}
	loginFrom(t, mux, typed, testPassword, "10.7.0.1")

	out := logs.String()
	if strings.Contains(out, typed) {
		t.Fatalf("a failed login logged the unverified username:\n%s", out)
	}
	if !strings.Contains(out, "reason=locked") {
		t.Fatalf("the locked branch did not run; the test proves less than it claims:\n%s", out)
	}
	if !strings.Contains(out, "username="+testUsername) {
		t.Errorf("a failed login for the real account should name it:\n%s", out)
	}
}

// Sign-in, step-up and sign-out are logged with the fleet's event names and
// keys, so one SIEM rule reads them in every product.
func TestAuthenticationSuccessesAreLogged(t *testing.T) {
	_, mux := newGateMux(t)
	logs := captureLogs(t)

	_, s := login(t, mux, testUsername, testPassword)
	if rec := post(t, mux, "/api/v1/auth/step-up", `{"password":"`+testPassword+`"}`, "10.0.0.1", s.header()); rec.Code != http.StatusOK {
		t.Fatalf("step-up returned %d: %s", rec.Code, rec.Body)
	}
	logout(t, mux, s)

	out := logs.String()
	for _, event := range []string{"auth.login", "auth.step_up", "auth.logout"} {
		found := false
		for line := range strings.Lines(out) {
			found = found || strings.Contains(line, "event="+event+" client_ip=10.0.0.1") &&
				strings.Contains(line, "username="+testUsername)
		}
		if !found {
			t.Errorf("no %s record from 10.0.0.1 naming the account:\n%s", event, out)
		}
	}
}
