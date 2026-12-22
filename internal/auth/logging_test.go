// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/authlog"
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

// auditRecords are the log lines carrying event, in order.
func auditRecords(logs *bytes.Buffer, event string) []string {
	var records []string
	for line := range strings.Lines(logs.String()) {
		if strings.Contains(line, " event="+event+" ") {
			records = append(records, line)
		}
	}
	return records
}

// wantAudit requires exactly one record of event, from 10.0.0.1 and naming
// the account, that holds every attribute in attrs.
func wantAudit(t *testing.T, logs *bytes.Buffer, event string, attrs ...string) {
	t.Helper()
	records := auditRecords(logs, event)
	if len(records) != 1 {
		t.Fatalf("%d %s records, want 1:\n%s", len(records), event, logs)
	}
	for _, attr := range append(attrs, "client_ip=10.0.0.1", "username="+testUsername) {
		if !strings.Contains(records[0], attr) {
			t.Errorf("the %s record lacks %s: %s", event, attr, records[0])
		}
	}
}

// A factor that is gained or lost is audited once it is, and a refused
// attempt is not mistaken for one.
func TestAuthenticatorChangesAreLogged(t *testing.T) {
	f := newTOTPFixture(t)
	logs := captureLogs(t)

	begun := f.begin(t, f.session)
	if rec := f.confirm(t, f.session, "000000"); rec.Code == http.StatusNoContent {
		t.Fatal("a wrong code enrolled the authenticator")
	}
	if records := auditRecords(logs, "auth.factor.enrolled"); len(records) != 0 {
		t.Fatalf("a refused enrolment was logged as one: %q", records)
	}
	var enrolment struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(begun.Body.Bytes(), &enrolment); err != nil {
		t.Fatal(err)
	}
	if rec := f.confirm(t, f.session, f.code(t, enrolment.Secret)); rec.Code != http.StatusNoContent {
		t.Fatalf("confirm = %d: %s", rec.Code, rec.Body)
	}
	wantAudit(t, logs, "auth.factor.enrolled", "factor="+string(authlog.FactorTOTP))

	_, token := stepUp(t, f.mux, f.session, testPassword)
	body := `{"code":"` + f.code(t, enrolment.Secret) + `"}`
	if rec := post(t, f.mux, "/api/v1/auth/totp/remove", body, "10.0.0.1", with(f.session.header(), token)); rec.Code != http.StatusNoContent {
		t.Fatalf("remove = %d: %s", rec.Code, rec.Body)
	}
	wantAudit(t, logs, "auth.factor.removed", "factor="+string(authlog.FactorTOTP))
	if strings.Contains(logs.String(), enrolment.Secret) {
		t.Error("the authenticator's secret is in the log")
	}
}

func TestPasskeyChangesAreLogged(t *testing.T) {
	f := newPasskeyFixture(t)
	s := signIn(t, f.mux)
	logs := captureLogs(t)

	enrolPasskey(t, f, s, newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin), "Laptop")
	wantAudit(t, logs, "auth.factor.enrolled", "factor="+string(authlog.FactorPasskey), "name=Laptop")

	path := "/api/v1/auth/passkeys/" + listPasskeys(t, f, s)[0].ID
	if rec := send(t, f.mux, http.MethodDelete, path, "", "10.0.0.1", s.header()); rec.Code != http.StatusForbidden {
		t.Fatalf("remove without a step-up = %d", rec.Code)
	}
	if records := auditRecords(logs, "auth.factor.removed"); len(records) != 0 {
		t.Fatalf("a refused removal was logged as one: %q", records)
	}
	_, token := stepUp(t, f.mux, s, testPassword)
	if rec := send(t, f.mux, http.MethodDelete, path, "", "10.0.0.1", with(s.header(), token)); rec.Code != http.StatusNoContent {
		t.Fatalf("remove = %d: %s", rec.Code, rec.Body)
	}
	wantAudit(t, logs, "auth.factor.removed", "factor="+string(authlog.FactorPasskey))
}

func TestPasswordChangeIsLogged(t *testing.T) {
	_, mux := newGateMux(t)
	_, s := login(t, mux, testUsername, testPassword)
	logs := captureLogs(t)

	if rec := changePassword(t, mux, s, "not-the-password", otherPassword); rec.Code != http.StatusForbidden {
		t.Fatalf("change with a wrong password = %d", rec.Code)
	}
	if records := auditRecords(logs, "auth.password_changed"); len(records) != 0 {
		t.Fatalf("a refused change was logged as one: %q", records)
	}
	if rec := changePassword(t, mux, s, testPassword, otherPassword); rec.Code != http.StatusOK {
		t.Fatalf("change = %d: %s", rec.Code, rec.Body)
	}
	wantAudit(t, logs, "auth.password_changed")
}

// Recovery from the host file is audited like recovery by passkey, and as
// itself rather than as the factors it clears.
func TestFileRecoveryIsLogged(t *testing.T) {
	f := newClaimedFixture(t)
	token, _ := requestRecoveryToken(t, f)
	logs := captureLogs(t)

	body := `{"token":"` + token + `","password":"` + otherPassword + `"}`
	if rec := post(t, f.mux, "/api/v1/recovery/complete", body, "10.0.0.1", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("recover = %d: %s", rec.Code, rec.Body)
	}
	wantAudit(t, logs, "auth.recovery")
	if records := auditRecords(logs, "auth.factor.removed"); len(records) != 0 {
		t.Errorf("recovery was logged as a factor removal: %q", records)
	}
}
