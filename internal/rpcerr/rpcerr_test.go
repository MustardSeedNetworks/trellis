// SPDX-License-Identifier: BUSL-1.1

package rpcerr_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/MustardSeedNetworks/trellis/internal/rpcerr"
)

const procedure = "/trellis.test.v1.TestService/Fail"

// serve mounts one unary procedure that fails with fail, behind the
// interceptor, and returns the server and the log it writes.
func serve(t *testing.T, fail func(connect.ServerStream) error) (*httptest.Server, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	server := connect.NewServer(rpcerr.Interceptor(logger))
	server.Register(connect.Method{
		Spec: connect.Spec{StreamType: connect.StreamTypeUnary, Procedure: procedure},
		Handler: func(_ context.Context, _ connect.Spec, stream connect.ServerStream) error {
			return fail(stream)
		},
	})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(64))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &logs
}

// reply is what a browser sees: the Connect JSON error and the Msn-Error
// metadata foundation's toApiError reads.
type reply struct {
	status    int
	code      string
	message   string
	meta      map[string]any
	requestID string
}

func post(t *testing.T, srv *httptest.Server, body string) reply {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+procedure, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	var wire struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wire); err != nil {
		t.Fatalf("response %d is not Connect JSON: %v", resp.StatusCode, err)
	}
	out := reply{status: resp.StatusCode, code: wire.Code, message: wire.Message, requestID: resp.Header.Get("X-Request-ID")}
	if raw := resp.Header.Get(apierr.ConnectMetaKey); raw != "" {
		decoded, err := url.PathUnescape(raw)
		if err != nil {
			t.Fatalf("%s is not percent-encoded: %v", apierr.ConnectMetaKey, err)
		}
		if err := json.Unmarshal([]byte(decoded), &out.meta); err != nil {
			t.Fatalf("%s is not JSON: %v (%q)", apierr.ConnectMetaKey, err, decoded)
		}
	}
	return out
}

func TestInterceptorShapesEveryFailure(t *testing.T) {
	t.Parallel()

	pathErr := &fs.PathError{Op: "open", Path: "/data/trellis.db", Err: fs.ErrPermission}
	tests := []struct {
		name       string
		fail       func(connect.ServerStream) error
		body       string
		wantStatus int
		wantCode   string // the Connect code on the wire
		wantAPI    string // the closed-set code in Msn-Error
		wantMsg    string
		wantHint   string
		wantLog    string // the cause the log line must hold
		hidden     string // raw text that must not reach the client
	}{
		{
			name: "an operator error keeps its message and next step",
			fail: func(connect.ServerStream) error {
				return apierr.Wrap(errors.New("survey abc"), apierr.Precondition,
					"The survey is not in progress.", "Start the survey, then retry.")
			},
			wantStatus: http.StatusBadRequest, wantCode: "failed_precondition", wantAPI: "precondition",
			wantMsg: "The survey is not in progress.", wantHint: "Start the survey, then retry.",
			wantLog: "survey abc",
		},
		{
			name: "a not-found error is a 404",
			fail: func(connect.ServerStream) error {
				return apierr.New(apierr.NotFound, "The survey does not exist.", "Pick it again.")
			},
			wantStatus: http.StatusNotFound, wantCode: "not_found", wantAPI: "not_found",
			wantMsg: "The survey does not exist.", wantHint: "Pick it again.",
		},
		{
			name: "an unclassified error is an internal fault with no raw text",
			fail: func(connect.ServerStream) error {
				return fmt.Errorf("sqlite: disk I/O error at /secret/path: %w", pathErr)
			},
			wantStatus: http.StatusInternalServerError, wantCode: "internal", wantAPI: "internal",
			wantMsg: "The action failed on an internal fault.",
			wantLog: "/secret/path", hidden: "/secret/path",
		},
		{
			name: "a raw Connect error from a handler is not trusted with the client",
			fail: func(connect.ServerStream) error {
				return connect.NewError(connect.CodeInternal, "stack trace at main.go:42")
			},
			wantStatus: http.StatusInternalServerError, wantCode: "internal", wantAPI: "internal",
			wantMsg: "The action failed on an internal fault.", hidden: "main.go:42",
		},
		{
			name: "a request over the size cap is the operator's to shrink",
			fail: func(s connect.ServerStream) error {
				return s.Receive(&emptypb.Empty{})
			},
			body:       `{"padding":"` + strings.Repeat("x", 256) + `"}`,
			wantStatus: http.StatusBadRequest, wantCode: "invalid_argument", wantAPI: "invalid_input",
			wantMsg: "The request is larger than the daemon accepts.",
		},
		{
			name: "an unimplemented procedure says the versions differ",
			fail: func(connect.ServerStream) error {
				return connect.NewError(connect.CodeUnimplemented, "not here")
			},
			wantStatus: http.StatusBadRequest, wantCode: "failed_precondition", wantAPI: "precondition",
			wantMsg: "This daemon does not support that action.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv, logs := serve(t, tt.fail)
			body := tt.body
			if body == "" {
				body = "{}"
			}
			got := post(t, srv, body)

			if got.status != tt.wantStatus || got.code != tt.wantCode {
				t.Errorf("wire = %d %q, want %d %q", got.status, got.code, tt.wantStatus, tt.wantCode)
			}
			if got.message != tt.wantMsg {
				t.Errorf("message = %q, want %q", got.message, tt.wantMsg)
			}
			if got.meta["code"] != tt.wantAPI {
				t.Errorf("Msn-Error code = %v, want %q", got.meta["code"], tt.wantAPI)
			}
			if tt.wantHint != "" && got.meta["hint"] != tt.wantHint {
				t.Errorf("Msn-Error hint = %v, want %q", got.meta["hint"], tt.wantHint)
			}
			id, _ := got.meta["requestId"].(string)
			if id == "" || id != got.requestID {
				t.Fatalf("request ID: Msn-Error %q, X-Request-ID %q; want one non-empty ID in both", id, got.requestID)
			}
			// The ID the operator quotes finds the log line holding the cause.
			var line string
			for l := range strings.SplitSeq(logs.String(), "\n") {
				if strings.Contains(l, "request_id="+id) {
					line = l
				}
			}
			if line == "" {
				t.Fatalf("no log line carries request_id=%s:\n%s", id, logs)
			}
			if !strings.Contains(line, "procedure="+procedure) {
				t.Errorf("log line does not name the procedure: %s", line)
			}
			if tt.wantLog != "" && !strings.Contains(line, tt.wantLog) {
				t.Errorf("log line does not hold the cause %q: %s", tt.wantLog, line)
			}
			if tt.hidden != "" && (strings.Contains(got.message, tt.hidden) || strings.Contains(fmt.Sprint(got.meta), tt.hidden)) {
				t.Errorf("raw text %q reached the client: %q %v", tt.hidden, got.message, got.meta)
			}
		})
	}
}

// A 4xx is the operator's to fix and logs at warn; only a fault of the daemon's
// is an error line, so the log's error level stays meaningful.
func TestInterceptorLogsByWhoseFaultItIs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		code  apierr.Code
		level string
	}{
		{apierr.InvalidInput, "level=WARN"},
		{apierr.PermissionDenied, "level=WARN"},
		{apierr.Unavailable, "level=ERROR"},
		{apierr.Internal, "level=ERROR"},
	}
	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			t.Parallel()
			srv, logs := serve(t, func(connect.ServerStream) error {
				return apierr.New(tt.code, "It failed.", "Retry.")
			})
			post(t, srv, "{}")
			if !strings.Contains(logs.String(), tt.level) {
				t.Errorf("log = %q, want a %s line", logs, tt.level)
			}
		})
	}
}

// A client that went away has nobody to read an error, so it is neither shaped
// nor logged as a failure.
func TestInterceptorPassesThroughACallerThatLeft(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	next := func(context.Context, connect.Spec, connect.ServerStream) error { return context.Canceled }
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := rpcerr.Interceptor(logger)(next)(ctx, connect.Spec{Procedure: procedure}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want the cancellation unchanged", err)
	}
	if logs.Len() != 0 {
		t.Errorf("a cancelled call logged %q at info or above", logs.String())
	}
}
