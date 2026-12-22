// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
)

func testBuild() buildinfo.Info {
	return buildinfo.Info{Product: "trellis", Version: "v1.2.3", Commit: "abc1234", BuildTime: "2026-12-01T00:00:00Z", UIBuildHash: "h"}
}

func check(name string, err error) HealthCheck {
	return HealthCheck{Name: name, Run: func(context.Context) error { return err }}
}

func serve(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	return rec
}

func TestHealthLiveChecksNothing(t *testing.T) {
	h := NewHealth(testBuild, time.Now(), check("store", errors.New("down")))

	rec := serve(t, h.LiveHandler())
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Errorf("live = %d %q, want 200 {\"status\":\"ok\"}", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestHealthReady(t *testing.T) {
	for _, tc := range []struct {
		name   string
		checks []HealthCheck
		code   int
		want   ReadyReport
	}{
		{
			name:   "every check passes",
			checks: []HealthCheck{check("store", nil), check("operator", nil)},
			code:   http.StatusOK,
			want: ReadyReport{Status: StatusReady, Checks: map[string]CheckResult{
				"store": {Status: StatusOK}, "operator": {Status: StatusOK},
			}},
		},
		{
			name:   "one check fails",
			checks: []HealthCheck{check("store", nil), check("operator", errors.New("operator account is not set up"))},
			code:   http.StatusServiceUnavailable,
			want: ReadyReport{Status: StatusNotReady, Checks: map[string]CheckResult{
				"store":    {Status: StatusOK},
				"operator": {Status: StatusError, Error: "operator account is not set up"},
			}},
		},
		{
			name:   "no checks",
			checks: nil,
			code:   http.StatusOK,
			want:   ReadyReport{Status: StatusReady, Checks: map[string]CheckResult{}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, NewHealth(testBuild, time.Now(), tc.checks...).ReadyHandler())
			if rec.Code != tc.code {
				t.Errorf("ready = %d, want %d", rec.Code, tc.code)
			}
			var got ReadyReport
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode %q: %v", rec.Body.String(), err)
			}
			if got.Status != tc.want.Status || len(got.Checks) != len(tc.want.Checks) {
				t.Fatalf("ready = %+v, want %+v", got, tc.want)
			}
			for name, want := range tc.want.Checks {
				if got.Checks[name] != want {
					t.Errorf("check %q = %+v, want %+v", name, got.Checks[name], want)
				}
			}
		})
	}
}

// A check that outlives the request's budget is not ready rather than a hung
// probe.
func TestHealthReadyBoundsAStuckCheck(t *testing.T) {
	stuck := HealthCheck{Name: "store", Run: func(ctx context.Context) error {
		<-ctx.Done()
		return errors.New("survey store is not answering")
	}}
	start := time.Now()
	rec := serve(t, NewHealth(testBuild, time.Now(), stuck).ReadyHandler())
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("ready = %d, want 503", rec.Code)
	}
	if elapsed := time.Since(start); elapsed > healthCheckTimeout+time.Second {
		t.Errorf("ready took %v, want about %v", elapsed, healthCheckTimeout)
	}
}

func TestHealthReport(t *testing.T) {
	started := time.Date(2026, 12, 21, 10, 0, 0, 500_000_000, time.UTC)
	for _, tc := range []struct {
		name   string
		checks []HealthCheck
		status string
	}{
		{"ready", []HealthCheck{check("store", nil)}, StatusReady},
		{"not ready is still a 200", []HealthCheck{check("store", errors.New("survey store is not answering"))}, StatusNotReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHealth(testBuild, started, tc.checks...)
			h.now = func() time.Time { return started.Add(90*time.Second + 900*time.Millisecond) }

			rec := serve(t, h.Handler())
			if rec.Code != http.StatusOK {
				t.Fatalf("health = %d, want 200", rec.Code)
			}
			var got HealthReport
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode %q: %v", rec.Body.String(), err)
			}
			want := HealthReport{
				Status: tc.status, Version: "v1.2.3", Commit: "abc1234", Product: "trellis",
				Uptime: 90, StartedAt: buildinfo.StartedAt(started),
				Platform: Platform{OS: runtime.GOOS, Arch: runtime.GOARCH, GoVersion: runtime.Version()},
			}
			gotChecks := got.Checks
			got.Checks = nil
			if !reflect.DeepEqual(got, want) {
				t.Errorf("health = %+v, want %+v", got, want)
			}
			if len(gotChecks) != 1 || gotChecks["store"].Status == "" {
				t.Errorf("health checks = %+v, want the store check", gotChecks)
			}
		})
	}
}
