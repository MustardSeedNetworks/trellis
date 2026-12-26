// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/csrf"
	"github.com/MustardSeedNetworks/roots/pkg/fleet"
	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1/daemonv1connect"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1/surveyv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/version"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/emptypb"
)

// The RPCs are read out of the compiled descriptors rather than listed here, so
// an RPC added to either proto is covered by this test the day it is added —
// which is the point: the composition was previously asserted by nothing at
// all, and a hand-written list would have gone stale the same way (#520).
func rpcProcedures(t *testing.T) []string {
	t.Helper()

	var procedures []string
	for _, file := range []protoreflect.FileDescriptor{
		surveyv1.File_trellis_survey_v1_survey_proto,
		daemonv1.File_trellis_daemon_v1_daemon_proto,
	} {
		services := file.Services()
		if services.Len() != 1 {
			t.Fatalf("%s declares %d services, want 1", file.Path(), services.Len())
		}
		service := services.Get(0)
		methods := service.Methods()
		if methods.Len() == 0 {
			t.Fatalf("%s declares no RPCs; this test would assert nothing", file.Path())
		}
		for i := range methods.Len() {
			procedures = append(procedures, procedurePath(service, methods.Get(i)))
		}
	}
	return procedures
}

func procedurePath(service protoreflect.ServiceDescriptor, method protoreflect.MethodDescriptor) string {
	return "/" + string(service.FullName()) + "/" + string(method.Name())
}

// callAnonymously makes the request an unauthenticated caller would: a Connect
// POST with a valid empty JSON message and no cookies or CSRF token. The body
// has to decode, because connect-go unmarshals before the unary interceptor
// runs and a malformed one would be refused as invalid_argument without auth
// ever being consulted.
func callAnonymously(t *testing.T, mux *http.ServeMux, procedure string) (int, string) {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, procedure, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: response %d is not Connect JSON: %v (%q)", procedure, rec.Code, err, rec.Body.String())
	}
	return rec.Code, body.Code
}

func gatedMux(t *testing.T) *http.ServeMux {
	t.Helper()
	mux, _ := gatedMuxAndGate(t)
	return mux
}

// gatedMuxAndGate also hands back the gate, which the streaming tests need to
// register a test-only procedure behind the same options.
func gatedMuxAndGate(t *testing.T) (*http.ServeMux, *auth.Gate) {
	t.Helper()

	return gatedMuxWithChecks(t, api.HealthCheck{Name: "surveyStore", Run: func(context.Context) error { return nil }})
}

// gatedMuxWithChecks is gatedMuxAndGate with the readiness checks given.
func gatedMuxWithChecks(t *testing.T, checks ...api.HealthCheck) (*http.ServeMux, *auth.Gate) {
	t.Helper()

	return gatedMuxWithUI(t, http.NotFoundHandler(), checks...)
}

// gatedMuxWithUI is gatedMuxWithChecks with the page's handler given.
func gatedMuxWithUI(t *testing.T, ui http.Handler, checks ...api.HealthCheck) (*http.ServeMux, *auth.Gate) {
	t.Helper()

	gate := claimedGate(t)
	siblings, err := fleet.NewDirectory(fleet.Trellis)
	if err != nil {
		t.Fatal(err)
	}

	return newMux(muxDeps{
		survey:         surveyv1connect.UnimplementedSurveyServiceHandler{},
		daemon:         daemonv1connect.UnimplementedDaemonServiceHandler{},
		tlsFingerprint: func() string { return "" },
		gate:           gate,
		ui:             ui,
		readiness:      http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }),
		siblings:       siblings,
		health:         api.NewHealth(version.Build, time.Now(), checks...),
	}), gate
}

// TestGatedMuxRefusesEveryRPCAnonymously is the composition test: it asserts
// the wiring, not the interceptor. The interceptor has its own tests and they
// passed while nothing checked that the survey service was actually served
// behind it.
func TestGatedMuxRefusesEveryRPCAnonymously(t *testing.T) {
	mux := gatedMux(t)

	for _, procedure := range rpcProcedures(t) {
		status, code := callAnonymously(t, mux, procedure)
		// The Connect code, not merely "not 200": a typo in the path (404), a
		// wrong content type (415) or an unwrapped handler (unimplemented) all
		// refuse the call too, and none of them is authentication.
		if status != http.StatusUnauthorized || code != "unauthenticated" {
			t.Errorf("%s anonymous = %d %q, want 401 \"unauthenticated\"", procedure, status, code)
		}
	}
}

// loginThroughMux signs in the way the UI does and returns the session cookies
// and the CSRF token the login handed back.
func loginThroughMux(t *testing.T, mux *http.ServeMux) ([]*http.Cookie, string) {
	t.Helper()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"username":"`+testUsername+`","password":"`+testPassword+`"}`)))
	var body struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK || body.CSRFToken == "" {
		t.Fatalf("login = %d %q, want 200 with a CSRF token", rec.Code, rec.Body.String())
	}
	return rec.Result().Cookies(), body.CSRFToken
}

// callWithSession makes a Connect call carrying a live session, with csrf in
// the header when it is not empty.
func callWithSession(t *testing.T, mux *http.ServeMux, procedure string, cookies []*http.Cookie, csrf string) string {
	t.Helper()
	return callWithStepUp(t, mux, procedure, cookies, csrf, "")
}

// callWithStepUp is callWithSession with a step-up token as well, when it is
// not empty.
func callWithStepUp(t *testing.T, mux *http.ServeMux, procedure string, cookies []*http.Cookie, csrf, stepUp string) string {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, procedure, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if csrf != "" {
		req.Header.Set(auth.HeaderCSRFToken, csrf)
	}
	if stepUp != "" {
		req.Header.Set(auth.HeaderStepUp, stepUp)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: response %d is not Connect JSON: %v (%q)", procedure, rec.Code, err, rec.Body.String())
	}
	return body.Code
}

// TestGatedMuxRefusesEveryRPCWithoutTheCSRFToken covers the other half of the
// gate, and is the control for the anonymous test above: "failed_precondition"
// (the error interceptor's form of an unimplemented stub) is what reaching the
// handler proves, so the anonymous refusal is the gate and
// not an Unimplemented service refusing everything. Beyond that: a browser holding a live session is exactly what a cross-site request
// rides on, so every RPC — every survey write among them, the AP placements
// included — needs the token as well as the cookie. The control call with the
// token reaches the handler, so the refusal is the CSRF check and nothing else.
func TestGatedMuxRefusesEveryRPCWithoutTheCSRFToken(t *testing.T) {
	mux := gatedMux(t)
	cookies, csrf := loginThroughMux(t, mux)

	for _, procedure := range rpcProcedures(t) {
		if code := callWithSession(t, mux, procedure, cookies, ""); code != "permission_denied" {
			t.Errorf("%s with a session and no CSRF token = %q, want \"permission_denied\"", procedure, code)
		}
		if slices.Contains(hostActions, procedure) {
			continue // TestGatedMuxHoldsHostActionsToAStepUp covers the rest.
		}
		if code := callWithSession(t, mux, procedure, cookies, csrf); code != "failed_precondition" {
			t.Errorf("%s with a session and its CSRF token = %q, want the stub's \"failed_precondition\"", procedure, code)
		}
	}
}

// The page reads the new token and sends a request again only when the refusal names
// the header: another tab renewed the session and left it with the old one's token.
func TestGatedMuxNamesAStaleCSRFToken(t *testing.T) {
	mux := gatedMux(t)
	cookies, _ := loginThroughMux(t, mux)

	for _, path := range []string{rpcProcedures(t)[0], "/api/v1/auth/step-up"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(auth.HeaderCSRFToken, "another-sessions-token")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		// An RPC's refusal carries the field in a header, the other routes' in the body.
		wire := rec.Body.String()
		if meta := rec.Header().Get(apierr.ConnectMetaKey); meta != "" {
			var err error
			if wire, err = url.PathUnescape(meta); err != nil {
				t.Fatal(err)
			}
		}
		var refused struct {
			Field string `json:"field"`
		}
		if err := json.Unmarshal([]byte(wire), &refused); err != nil {
			t.Fatalf("%s: %v (%q)", path, err, wire)
		}
		if rec.Code != http.StatusForbidden || !strings.EqualFold(refused.Field, csrf.HeaderName) {
			t.Errorf("%s with a stale token = %d on %q, want 403 on %s", path, rec.Code, refused.Field, csrf.HeaderName)
		}
	}
}

// Every host action is refused with a session and its CSRF token alone, and
// reaches its handler with a step-up token minted for that session, once.
func TestGatedMuxHoldsHostActionsToAStepUp(t *testing.T) {
	if len(hostActions) == 0 {
		t.Fatal("no host actions listed; this test would assert nothing")
	}
	mux := gatedMux(t)
	cookies, csrf := loginThroughMux(t, mux)

	for _, procedure := range hostActions {
		if !slices.Contains(rpcProcedures(t), procedure) {
			t.Fatalf("host action %s is not a served RPC", procedure)
		}
		if code := callWithSession(t, mux, procedure, cookies, csrf); code != "permission_denied" {
			t.Errorf("%s without a step-up = %q, want \"permission_denied\"", procedure, code)
		}

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/step-up",
			strings.NewReader(`{"password":"`+testPassword+`"}`))
		for _, c := range cookies {
			req.AddCookie(c)
		}
		req.Header.Set(auth.HeaderCSRFToken, csrf)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var grant struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &grant); err != nil || rec.Code != http.StatusOK || grant.Token == "" {
			t.Fatalf("step-up = %d %q, want 200 with a token", rec.Code, rec.Body.String())
		}

		if code := callWithStepUp(t, mux, procedure, cookies, csrf, grant.Token); code != "failed_precondition" {
			t.Errorf("%s with a step-up = %q, want the stub's \"failed_precondition\"", procedure, code)
		}
		if code := callWithStepUp(t, mux, procedure, cookies, csrf, grant.Token); code != "permission_denied" {
			t.Errorf("%s with a spent step-up = %q, want \"permission_denied\"", procedure, code)
		}
	}
}

// The policy itself: the loop above holds whatever hostActions lists to a
// step-up, so dropping an RPC from the list would pass it. These change the
// host and must stay on it.
func TestHostActionsListTheHostChanges(t *testing.T) {
	for _, procedure := range []string{
		daemonv1connect.DaemonServiceRestartDaemonProcedure,
		daemonv1connect.DaemonServiceApproveCaptureAdapterProcedure,
		daemonv1connect.DaemonServiceWithdrawCaptureAdapterApprovalProcedure,
	} {
		if !slices.Contains(hostActions, procedure) {
			t.Errorf("%s is not a host action", procedure)
		}
	}
}

// The version endpoint is outside the gate by build-contract rule 4: a
// deployment check reads it with no credentials. The liveness and readiness
// probes are there for the same reason, and the login routes have to be
// reachable or nobody can log in.
func TestGatedMuxLeavesTheUnauthenticatedRoutesOpen(t *testing.T) {
	mux := gatedMux(t)

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/__version"},
		{http.MethodGet, api.LivePath},
		{http.MethodHead, api.LivePath},
		{http.MethodGet, api.ReadyPath},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), route.method, route.path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("anonymous %s %s = %d, want 200", route.method, route.path, rec.Code)
		}
	}

	// /api/v1/auth/login is reachable without a session; it refuses these credentials
	// rather than the caller's lack of one.
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"`+testUsername+`","password":"wrong"}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous POST /api/v1/auth/login with a bad password = %d, want 401", rec.Code)
	}
}

// The version endpoint reports the four contract keys, none empty, so a
// deployment check can tell a stamped build from an unstamped one.
func TestGatedMuxServesTheBuildContractKeys(t *testing.T) {
	mux := gatedMux(t)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/__version", nil))
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode /__version: %v", err)
	}
	for _, key := range []string{"product", "version", "commit", "buildTime", "uiBuildHash"} {
		if body[key] == "" {
			t.Errorf("/__version has no %q: %v", key, body)
		}
	}
	if body["product"] != fleet.Trellis {
		t.Errorf("/__version product = %q, want %q", body["product"], fleet.Trellis)
	}
}

// The readiness report names the host's adapters and what it lacks, so it is
// served to a signed-in operator only.
func TestGatedMuxServesReadinessOnlyWithASession(t *testing.T) {
	mux := gatedMux(t)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, api.ReadinessPath, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous GET %s = %d, want 401", api.ReadinessPath, rec.Code)
	}

	cookies, _ := loginThroughMux(t, mux)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, api.ReadinessPath, nil)
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8446}))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("signed-in GET %s = %d %q, want the readiness handler", api.ReadinessPath, rec.Code, rec.Body.String())
	}
}

// The readiness probe answers 503 while a check fails, naming the check and
// its generic failure, without a session.
func TestGatedMuxReadinessProbeFailsWithAFailingCheck(t *testing.T) {
	mux, _ := gatedMuxWithChecks(t,
		api.HealthCheck{Name: "surveyStore", Run: func(context.Context) error { return nil }},
		api.HealthCheck{Name: "operatorAccount", Run: func(context.Context) error { return errUnclaimed }},
	)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, api.ReadyPath, nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("anonymous GET %s = %d, want 503", api.ReadyPath, rec.Code)
	}
	var body api.ReadyReport
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode %s: %v", api.ReadyPath, err)
	}
	want := api.CheckResult{Status: api.StatusError, Error: errUnclaimed.Error()}
	if body.Status != api.StatusNotReady || body.Checks["operatorAccount"] != want ||
		body.Checks["surveyStore"].Status != api.StatusOK {
		t.Errorf("%s = %+v, want not_ready with operatorAccount %+v", api.ReadyPath, body, want)
	}
}

// The health report carries the build and the platform, so it is served to a
// signed-in operator only.
func TestGatedMuxServesTheHealthReportOnlyWithASession(t *testing.T) {
	mux := gatedMux(t)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, api.HealthPath, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous GET %s = %d, want 401", api.HealthPath, rec.Code)
	}

	cookies, _ := loginThroughMux(t, mux)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, api.HealthPath, nil)
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8446}))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("signed-in GET %s = %d %q, want 200", api.HealthPath, rec.Code, rec.Body.String())
	}
	var body api.HealthReport
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode %s: %v", api.HealthPath, err)
	}
	if body.Status != api.StatusReady || body.Product != fleet.Trellis || body.Version == "" ||
		body.StartedAt == "" || body.Platform.OS == "" || body.Checks["surveyStore"].Status != api.StatusOK {
		t.Errorf("%s = %+v, want a ready trellis report", api.HealthPath, body)
	}
}

// The health routes are reads. Any other method is a 405 ahead of the session
// check, like /__version.
func TestGatedMuxRefusesWritesToTheHealthRoutes(t *testing.T) {
	mux := gatedMux(t)

	for _, path := range []string{api.LivePath, api.ReadyPath, api.HealthPath} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, path, nil))
			if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
				t.Errorf("anonymous %s %s = %d (Allow %q), want 405 with GET, HEAD",
					method, path, rec.Code, rec.Header().Get("Allow"))
			}
		}
	}
}

// The sibling list says what else is installed on the host, so it is served
// to a signed-in operator only.
func TestGatedMuxServesTheSiblingsOnlyWithASession(t *testing.T) {
	mux := gatedMux(t)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, fleet.SiblingsPath, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous GET %s = %d, want 401", fleet.SiblingsPath, rec.Code)
	}

	cookies, _ := loginThroughMux(t, mux)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, fleet.SiblingsPath, nil)
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8446}))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("signed-in GET %s = %d %q, want 200", fleet.SiblingsPath, rec.Code, rec.Body.String())
	}
	var body struct {
		Siblings []fleet.Instance `json:"siblings"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body.Siblings == nil {
		t.Errorf("siblings body = %q (%v), want a siblings array", rec.Body.String(), err)
	}
}

// The version endpoint is read-only. A write to it is refused as the wrong
// method, not as an unauthenticated one, so a deployment probe that sends the
// wrong verb learns that rather than being sent to log in.
func TestGatedMuxRefusesWritesToTheVersionEndpoint(t *testing.T) {
	mux := gatedMux(t)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/__version", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("anonymous POST /__version = %d, want 405", rec.Code)
	}
}

// testStreamProcedure is a procedure no proto declares. survey.proto is unary
// throughout, so the streaming half of the composition has nothing to assert
// against until one exists — and adding a streaming RPC to the product proto
// to test it would ship an RPC nobody asked for. The message type is
// google.protobuf.Empty, which needs no generation.
const testStreamProcedure = "/trellis.test.v1.StreamService/Stream"

// testStreamSpec describes testStreamProcedure.
var testStreamSpec = connect.Spec{StreamType: connect.StreamTypeServer, Procedure: testStreamProcedure}

// handleTestStream registers that procedure on mux through newRPCServer and
// mountRPC, the way newMux serves the survey service. Registering it any other
// way would prove only that an interceptor handed to a server runs.
func handleTestStream(mux *http.ServeMux, gate *auth.Gate) {
	server := newRPCServer(gate)
	server.Register(connect.Method{
		Spec: testStreamSpec,
		Handler: func(context.Context, connect.Spec, connect.ServerStream) error {
			// The same oracle the unary control uses: reaching the handler is
			// what an unimplemented stub, shaped as failed_precondition, proves.
			return connect.NewError(connect.CodeUnimplemented, "test stream")
		},
	})
	mountRPC(mux, server)
}

// callStreamAnonymously calls it with a real Connect client over a real
// server. A streaming RPC answers HTTP 200 and carries its error in the
// end-stream envelope, so the unary helper's status assertion does not
// transfer and neither does its hand-written JSON body.
func callStreamAnonymously(t *testing.T, mux *http.ServeMux) error {
	t.Helper()
	return callStream(t, mux, http.Header{})
}

// callStream calls the test stream sending header on the opening request.
func callStream(t *testing.T, mux *http.ServeMux, header http.Header) error {
	t.Helper()

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	httpClient := server.Client()
	httpClient.Transport = headerTransport{base: httpClient.Transport, header: header}
	client := connect.NewClient(connecthttp.NewTransport(httpClient, server.URL))
	stream, err := client.CallServerStream(t.Context(), testStreamSpec, &emptypb.Empty{})
	if err != nil {
		return err
	}
	defer func() { _ = stream.Close() }()
	// Drain it; the stream error is what is asserted.
	for {
		if err := stream.Receive(&emptypb.Empty{}); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// TestGatedMuxRefusesAStreamingRPCAnonymously is the streaming half of the
// composition test. Under connect v1 a gate built from a UnaryInterceptorFunc
// left the first streaming RPC served with no authentication at all (#521);
// this keeps any later shape of the gate from doing the same.
func TestGatedMuxRefusesAStreamingRPCAnonymously(t *testing.T) {
	mux, gate := gatedMuxAndGate(t)
	handleTestStream(mux, gate)

	err := callStreamAnonymously(t, mux)
	if got := connect.CodeOf(err); got != connect.CodeUnauthenticated {
		t.Errorf("anonymous streaming RPC = %v (%v), want unauthenticated", got, err)
	}
}

// TestGatedMuxServesAStreamingRPCWithASession is its control: without it the
// assertion above could hold because the procedure is unreachable rather than
// because the gate refused it.
func TestGatedMuxServesAStreamingRPCWithASession(t *testing.T) {
	mux, gate := gatedMuxAndGate(t)
	handleTestStream(mux, gate)
	cookies, csrf := loginThroughMux(t, mux)

	header := http.Header{}
	for _, c := range cookies {
		header.Add("Cookie", c.Name+"="+c.Value)
	}
	header.Set(auth.HeaderCSRFToken, csrf)
	err := callStream(t, mux, header)
	if got := connect.CodeOf(err); got != connect.CodeFailedPrecondition {
		t.Errorf("streaming RPC with a session = %v (%v), want the stub's failed_precondition", got, err)
	}
}

// headerTransport adds a fixed set of headers to every request, standing in
// for the browser's cookie jar on a plain-HTTP test server (a real jar would
// withhold the Secure session cookies from it).
type headerTransport struct {
	base   http.RoundTripper
	header http.Header
}

func (h headerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for k, vs := range h.header {
		for _, v := range vs {
			r.Header.Add(k, v)
		}
	}
	return h.base.RoundTrip(r)
}

// The error interceptor is outside the gate, so even a refusal reaches the
// browser in the shape roots' toApiError reads: the code, the next step
// and a request ID in Msn-Error, matching X-Request-ID.
func TestGatedMuxShapesTheGatesRefusal(t *testing.T) {
	mux := gatedMux(t)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		"/trellis.survey.v1.SurveyService/ListSurveys", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	raw, err := url.PathUnescape(rec.Header().Get(apierr.ConnectMetaKey))
	if err != nil {
		t.Fatalf("%s: %v", apierr.ConnectMetaKey, err)
	}
	var meta struct {
		Code      string `json:"code"`
		Hint      string `json:"hint"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		t.Fatalf("anonymous RPC carries no %s: %v (%q)", apierr.ConnectMetaKey, err, raw)
	}
	if meta.Code != "unauthenticated" || meta.Hint == "" {
		t.Errorf("Msn-Error = %+v, want unauthenticated with a next step", meta)
	}
	if meta.RequestID == "" || meta.RequestID != rec.Header().Get("X-Request-ID") {
		t.Errorf("request ID %q, X-Request-ID %q: want one ID in both", meta.RequestID, rec.Header().Get("X-Request-ID"))
	}
}

// Changing the update mode, installing and rolling back change what runs on
// the host, so each needs a step-up; reading the status and checking now do
// not.
func TestUpdateHostActions(t *testing.T) {
	t.Parallel()
	for procedure, want := range map[string]bool{
		daemonv1connect.DaemonServiceGetUpdateStatusProcedure:       false,
		daemonv1connect.DaemonServiceCheckForUpdatesProcedure:       false,
		daemonv1connect.DaemonServiceGetUndoneUpdateLogProcedure:    false,
		daemonv1connect.DaemonServiceSetUpdateModeProcedure:         true,
		daemonv1connect.DaemonServiceRequestUpdateInstallProcedure:  true,
		daemonv1connect.DaemonServiceRequestUpdateRollbackProcedure: true,
	} {
		if got := slices.Contains(hostActions, procedure); got != want {
			t.Errorf("%s is a host action: %v, want %v", procedure, got, want)
		}
	}
}

// TestGatedMuxAnswersAnUnknownAPIAddressWith404 gives the mux a page that
// answers everything, as the built UI does for its own routes.
func TestGatedMuxAnswersAnUnknownAPIAddressWith404(t *testing.T) {
	page := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html></html>"))
	})
	mux, _ := gatedMuxWithUI(t, page)

	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	for _, address := range []string{"/api/", "/api/v1/nosuchthing", "/api/v2/auth/session", "/api/v1/auth/login/extra"} {
		for _, method := range methods {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, address, nil))
			var body struct {
				Message string `json:"message"`
				Code    string `json:"code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Errorf("%s %s: not JSON: %q", method, address, rec.Body.String())
				continue
			}
			if rec.Code != http.StatusNotFound || body.Message == "" || body.Code != "not_found" {
				t.Errorf("%s %s = %d %+v, want 404 with a reason", method, address, rec.Code, body)
			}
		}
	}

	for address, want := range map[string]int{"/coverage": http.StatusOK, "/api/v1/setup/status": http.StatusOK} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", address, rec.Code, want)
		}
	}
}
