// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/authlog"

	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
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

// What a person types into the forms before anybody is signed in may be a secret:
// none of it reaches the log or the answer.
func TestRefusalsKeepWhatWasTyped(t *testing.T) {
	const typed = "typed-secret"
	unclaimed, claimed := newFixture(t), newClaimedFixture(t)
	requestRecoveryToken(t, claimed)
	logs := captureLogs(t)
	for i, tt := range []struct {
		mux        *http.ServeMux
		path, body string
	}{
		{unclaimed.mux, "/api/v1/setup/complete", setupBody(typed+"-code", typed+"-name", typed+"-password")},
		{unclaimed.mux, "/api/v1/setup/complete", `{"code":"` + typed},
		{claimed.mux, "/api/v1/auth/login", `{"username":"` + typed + `-name","password":"` + typed + `-password"}`},
		{claimed.mux, "/api/v1/auth/login", `{"username":"` + testUsername + `","password":"` + typed + `-password"}`},
		{claimed.mux, "/api/v1/auth/login/totp", `{"mfaToken":"` + typed + `-token","code":"` + typed + `-code"}`},
		{claimed.mux, "/api/v1/recovery/complete", `{"token":"` + typed + `-token","password":"` + typed + `-password"}`},
	} {
		rec := post(t, tt.mux, tt.path, tt.body, fmt.Sprintf("10.9.0.%d", i), nil)
		if got := refusal(t, rec); got.Text == nil {
			t.Errorf("%s = %d %s, want a refusal with a text code", tt.path, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), typed) {
			t.Errorf("%s answers with what was typed: %s", tt.path, rec.Body)
		}
	}
	if strings.Contains(logs.String(), typed) {
		t.Errorf("the log holds what was typed:\n%s", logs)
	}
}

// A fault reads the same whatever failed, and the log says what did under the
// request ID of the answer.
func TestFaultsAreToldApartInTheLogAlone(t *testing.T) {
	f := newClaimedFixture(t)
	token, _ := requestRecoveryToken(t, f)
	auth.SetHasher(f.gate, func(string) (string, error) { return "", errors.New("the hasher broke") })
	logs := captureLogs(t)

	body := `{"token":"` + token + `","password":"` + otherPassword + `"}`
	rec := post(t, f.mux, "/api/v1/recovery/complete", body, "10.0.0.1", nil)
	got := refusal(t, rec)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "account") ||
		strings.Contains(rec.Body.String(), "hasher") {
		t.Errorf("a recovery that breaks = %d %s, want a fault that names nothing", rec.Code, rec.Body)
	}
	for line := range strings.Lines(logs.String()) {
		if strings.Contains(line, "request_id="+got.RequestID) &&
			strings.Contains(line, "could not save the account: the hasher broke") {
			return
		}
	}
	t.Errorf("no line under %s says what failed:\n%s", got.RequestID, logs)
}

// The open recovery form asks every few seconds: one cause is one line, and it is
// logged again when it comes back.
func TestRecoveryCauseIsLoggedOnce(t *testing.T) {
	setMode := func(trigger string, mode os.FileMode) error { return os.Chmod(filepath.Dir(trigger), mode) }
	noRead := func(trigger string) error { return os.WriteFile(trigger, nil, 0) }
	noWrite := func(trigger string) error {
		return errors.Join(os.WriteFile(trigger, nil, 0o600), setMode(trigger, 0o500))
	}
	allow := func(trigger string) error { return errors.Join(setMode(trigger, 0o700), os.Remove(trigger)) }
	if runtime.GOOS == "windows" {
		// An entry that denies everyone (S-1-1-0) stops an administrator too.
		icacls := func(args ...string) error {
			out, err := exec.CommandContext(t.Context(), "icacls", args...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("icacls %q: %w: %s", args, err, out)
			}
			return nil
		}
		noRead = func(trigger string) error {
			return errors.Join(os.WriteFile(trigger, nil, 0o600), icacls(trigger, "/deny", "*S-1-1-0:(RD)"))
		}
		noWrite = func(trigger string) error {
			return errors.Join(os.WriteFile(trigger, nil, 0o600), icacls(filepath.Dir(trigger), "/deny", "*S-1-1-0:(WD)"))
		}
		allow = func(trigger string) error {
			return errors.Join(icacls(filepath.Dir(trigger), "/remove:d", "*S-1-1-0"),
				icacls(trigger, "/remove:d", "*S-1-1-0"), os.Remove(trigger))
		}
	}
	for _, tt := range []struct {
		name  string
		code  i18n.Refusal
		block func(trigger string) error
		clear func(trigger string) error
	}{
		{"a folder for a request", i18n.RefusedRecoveryFileUntrusted, func(trigger string) error { return os.Mkdir(trigger, 0o700) }, os.Remove},
		{"a link for a request", i18n.RefusedRecoveryFileUntrusted, func(trigger string) error { return os.Symlink(t.TempDir(), trigger) }, os.Remove},
		{"no read access", i18n.RefusedRecoveryFileDenied, noRead, allow},
		{"no write access", i18n.RefusedRecoveryFileDenied, noWrite, allow},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.code == i18n.RefusedRecoveryFileDenied && os.Geteuid() == 0 {
				t.Skip("a mode does not stop this account")
			}
			f := newClaimedFixture(t)
			trigger := recoveryStatus(t, f.mux).TriggerStep.File
			logs := captureLogs(t)
			for want := 1; want <= 2; want++ {
				if err := tt.block(trigger); err != nil {
					t.Skipf("cannot make %s here: %v", tt.name, err)
				}
				for range 3 {
					rec := httptest.NewRecorder()
					f.mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/recovery/status", nil))
					got := refusal(t, rec)
					if rec.Code != http.StatusServiceUnavailable || got.Text == nil || got.Text.Code != string(tt.code) {
						t.Fatalf("recovery status = %d %s", rec.Code, rec.Body)
					}
				}
				if err := tt.clear(trigger); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(logs.String(), strings.Trim(strconv.Quote(filepath.Dir(trigger)), `"`)) {
					t.Errorf("the log does not name the folder:\n%s", logs)
				}
				if n := strings.Count(logs.String(), "action failed"); n != want {
					t.Errorf("%d lines after the cause came %d times:\n%s", n, want, logs)
				}
				recoveryStatus(t, f.mux)
			}
		})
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
