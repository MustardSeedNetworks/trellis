// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/recovery"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// The test operator. The passwords are generated the way `trellisd setup
// --generate-password` makes one, so they clear the fleet policy exactly as a
// real one would, and no credential is written into the source.
const testUsername = "surveyor"

var (
	testPassword  = mustGeneratePassword()
	otherPassword = mustGeneratePassword()
)

func mustGeneratePassword() string {
	p, err := setupcode.GeneratePassword()
	if err != nil {
		panic(err)
	}
	return p
}

// The cookie names are wire contract: the UI and any operator script see them.
const (
	cookieAccess  = "trellis_access"
	cookieRefresh = "trellis_refresh"
)

// fixture is one daemon's auth state: its data directory, store and gate.
type fixture struct {
	dataDir string
	store   *credstore.Store
	gate    *auth.Gate
	mux     *http.ServeMux
}

// newFixture returns an unclaimed daemon's gate in a data directory of its own.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	dataDir := t.TempDir()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	return startGate(t, dataDir, store)
}

// newClaimedFixture returns a daemon whose store the test operator claimed.
func newClaimedFixture(t *testing.T) *fixture {
	t.Helper()
	dataDir := t.TempDir()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err := auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	return startGate(t, dataDir, store)
}

func startGate(t *testing.T, dataDir string, store *credstore.Store) *fixture {
	t.Helper()
	g, err := auth.NewGate(dataDir, store, testTrust(t), "")
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	t.Cleanup(g.Close)
	mux := http.NewServeMux()
	g.RegisterRoutes(mux)
	return &fixture{dataDir: dataDir, store: store, gate: g, mux: mux}
}

// newGateMux is the claimed daemon's gate and routes, for tests that need
// nothing else.
func newGateMux(t *testing.T) (*auth.Gate, *http.ServeMux) {
	t.Helper()
	f := newClaimedFixture(t)
	return f.gate, f.mux
}

// session is what a browser holds after a successful login.
type session struct {
	cookies []*http.Cookie
	csrf    string
	// raw overrides cookies when a test needs to send a value under a name it
	// was not issued under, which no real http.Cookie would carry.
	raw []string
}

// post sends a JSON POST from client and returns the recorder.
func post(t *testing.T, mux *http.ServeMux, path, body, client string, h http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	if h != nil {
		req.Header = h
	}
	req.RemoteAddr = client + ":54321"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func login(t *testing.T, mux *http.ServeMux, user, password string) (*httptest.ResponseRecorder, session) {
	t.Helper()
	return loginFrom(t, mux, user, password, "10.0.0.1")
}

func loginFrom(t *testing.T, mux *http.ServeMux, user, password, client string) (*httptest.ResponseRecorder, session) {
	t.Helper()
	rec := post(t, mux, "/api/v1/auth/login", `{"username":"`+user+`","password":"`+password+`"}`, client, nil)
	var out struct {
		CSRFToken string `json:"csrfToken"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, session{cookies: rec.Result().Cookies(), csrf: out.CSRFToken}
}

// refresh sends the refresh request a browser holding s would send.
func refresh(t *testing.T, mux *http.ServeMux, s session) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, mux, "/api/v1/auth/refresh", "", "10.0.0.1", s.header())
}

// probeResponse is /api/v1/auth/session's answer.
type probeResponse struct {
	Claimed       bool   `json:"claimed"`
	Authenticated bool   `json:"authenticated"`
	Username      string `json:"username"`
	CSRFToken     string `json:"csrfToken"`
}

func probe(t *testing.T, mux *http.ServeMux, s session) probeResponse {
	t.Helper()
	var out probeResponse
	if err := json.Unmarshal(get(t, mux, "/api/v1/auth/session", s), &out); err != nil {
		t.Fatalf("session probe response: %v", err)
	}
	return out
}

// get sends a GET a browser holding s would send and returns the body of its
// 200 answer.
func get(t *testing.T, mux *http.ServeMux, path string, s session) []byte {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header = s.header()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s returned %d: %s", path, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

// setupStatus is /api/v1/setup/status's answer.
func setupStatus(t *testing.T, mux *http.ServeMux) setupcode.Status {
	t.Helper()
	var out setupcode.Status
	if err := json.Unmarshal(get(t, mux, "/api/v1/setup/status", session{}), &out); err != nil {
		t.Fatalf("setup status response: %v", err)
	}
	return out
}

// setupCodeFile is the file the setup status names, where the operator on
// the host reads the code.
func setupCodeFile(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	status := setupStatus(t, mux)
	if status.SetupCodeStep == nil {
		t.Fatalf("setup status names no setup code: %+v", status)
	}
	return status.SetupCodeStep.File
}

// recoveryStatus is /api/v1/recovery/status's answer. Asking is what makes
// the daemon look for the trigger file.
func recoveryStatus(t *testing.T, mux *http.ServeMux) recovery.Status {
	t.Helper()
	var out recovery.Status
	if err := json.Unmarshal(get(t, mux, "/api/v1/recovery/status", session{}), &out); err != nil {
		t.Fatalf("recovery status response: %v", err)
	}
	return out
}

// probeSession returns the session /api/v1/auth/session hands back to a caller
// holding s: the reload path, and the recovery path a logout has to close.
func probeSession(t *testing.T, mux *http.ServeMux, s session) session {
	t.Helper()
	return session{cookies: s.cookies, csrf: probe(t, mux, s).CSRFToken}
}

// logout sends the logout request a browser holding s would send.
func logout(t *testing.T, mux *http.ServeMux, s session) {
	t.Helper()
	rec := post(t, mux, "/api/v1/auth/logout", "", "10.0.0.1", s.header())
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout returned %d, want 204: %s", rec.Code, rec.Body)
	}
	cleared := map[string]bool{}
	for _, c := range rec.Result().Cookies() {
		cleared[c.Name] = c.Value == "" && c.MaxAge < 0
	}
	if !cleared[cookieAccess] || !cleared[cookieRefresh] {
		t.Errorf("logout left a cookie in the browser: %v", cleared)
	}
}

// renewedSession reads the session a successful refresh handed back.
func renewedSession(t *testing.T, rec *httptest.ResponseRecorder) session {
	t.Helper()
	var out struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("refresh response: %v", err)
	}
	return session{cookies: rec.Result().Cookies(), csrf: out.CSRFToken}
}

// header builds the request headers a browser would send carrying s.
func (s session) header() http.Header {
	h := http.Header{}
	for _, c := range s.cookies {
		h.Add("Cookie", c.Name+"="+c.Value)
	}
	for _, c := range s.raw {
		h.Add("Cookie", c)
	}
	if s.csrf != "" {
		h.Set(auth.HeaderCSRFToken, s.csrf)
	}
	return h
}

// cookieByName returns the session a browser would still hold if it kept only
// one of the two cookies.
func cookieByName(s session, name string) session {
	var kept []*http.Cookie
	for _, c := range s.cookies {
		if c.Name == name {
			kept = append(kept, c)
		}
	}
	return session{cookies: kept}
}

// refusal reads a refusal in the fleet's error shape, failing the test when
// it lacks what every refusal owes the operator: a sentence, a next step and
// the request ID that finds its log line.
func refusal(t *testing.T, rec *httptest.ResponseRecorder) apierr.Body {
	t.Helper()
	var out apierr.Body
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("refusal body %q: %v", rec.Body, err)
	}
	if out.Message == "" || out.Hint == "" || out.RequestID == "" {
		t.Errorf("refusal %q lacks a message, a next step or a request ID", rec.Body)
	}
	if got := rec.Header().Get("X-Request-ID"); got != out.RequestID {
		t.Errorf("X-Request-ID %q, body requestId %q: want the same ID", got, out.RequestID)
	}
	return out
}

// readFile returns a file's contents, failing the test when it is unreadable.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return strings.TrimSpace(string(b))
}

// testTrust is the trust production uses, so the tests hold on a Windows
// identity that is neither SYSTEM nor an administrator.
func testTrust(t *testing.T) securedir.Options {
	t.Helper()
	trust, err := auth.Trust()
	if err != nil {
		t.Fatalf("Trust: %v", err)
	}
	return trust
}
