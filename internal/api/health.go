// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
)

// The fleet's health routes. LivePath and ReadyPath answer without a session,
// for a service manager or a load balancer; HealthPath is the signed-in
// operator's view, with the build and the platform.
const (
	LivePath   = "/health/live"
	ReadyPath  = "/health/ready"
	HealthPath = "/api/v1/health"
)

// The values of a report's and a check's status field.
const (
	StatusOK       = "ok"
	StatusError    = "error"
	StatusReady    = "ready"
	StatusNotReady = "not_ready"
)

// healthCheckTimeout bounds every check of one request together. The checks
// are reads of state the daemon already holds; one that takes longer than
// this is not ready.
const healthCheckTimeout = 2 * time.Second

// HealthCheck is one thing the daemon needs before it can take a survey.
//
// Run's error is served to anonymous callers as it is, so its message must
// be generic: no path, adapter or account name. A check logs the cause
// itself.
type HealthCheck struct {
	Name string
	Run  func(context.Context) error
}

// CheckResult is one check's outcome in a readiness or health report.
type CheckResult struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// ReadyReport is the body of ReadyPath.
type ReadyReport struct {
	Status string                 `json:"status"`
	Checks map[string]CheckResult `json:"checks"`
}

// Platform is what the daemon runs on and was built with.
type Platform struct {
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	GoVersion string `json:"goVersion"`
}

// HealthReport is the body of HealthPath.
type HealthReport struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Product string `json:"product"`
	// Uptime is whole seconds since StartedAt.
	Uptime    int64                  `json:"uptime"`
	StartedAt string                 `json:"startedAt"`
	Platform  Platform               `json:"platform"`
	Checks    map[string]CheckResult `json:"checks"`
}

// Health serves the three health routes over one set of checks.
type Health struct {
	build   func() buildinfo.Info
	started time.Time
	checks  []HealthCheck
	now     func() time.Time
}

// NewHealth reports on checks for a run that started at started, the time
// /__version reports through buildinfo.StartedAt.
func NewHealth(build func() buildinfo.Info, started time.Time, checks ...HealthCheck) *Health {
	return &Health{build: build, started: started, checks: checks, now: time.Now}
}

// LiveHandler answers while the process serves at all. It checks nothing, so
// a service manager never restarts a daemon that is only waiting for its
// operator.
func (h *Health) LiveHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeHealth(w, r, http.StatusOK, struct {
			Status string `json:"status"`
		}{StatusOK})
	})
}

// ReadyHandler answers 503 while any check fails.
func (h *Health) ReadyHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		report := h.ready(r.Context())
		code := http.StatusOK
		if report.Status != StatusReady {
			code = http.StatusServiceUnavailable
		}
		writeHealth(w, r, code, report)
	})
}

// Handler is the signed-in report. It is a 200 whatever the checks say: the
// page reading it shows a failing check, where a probe needs the status code.
func (h *Health) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ready := h.ready(r.Context())
		info := h.build()
		writeHealth(w, r, http.StatusOK, HealthReport{
			Status:    ready.Status,
			Version:   info.Version,
			Commit:    info.Commit,
			Product:   info.Product,
			Uptime:    int64(h.now().Sub(h.started) / time.Second),
			StartedAt: buildinfo.StartedAt(h.started),
			Platform:  Platform{OS: runtime.GOOS, Arch: runtime.GOARCH, GoVersion: runtime.Version()},
			Checks:    ready.Checks,
		})
	})
}

func (h *Health) ready(ctx context.Context) ReadyReport {
	ctx, cancel := context.WithTimeout(ctx, healthCheckTimeout)
	defer cancel()

	report := ReadyReport{Status: StatusReady, Checks: make(map[string]CheckResult, len(h.checks))}
	for _, check := range h.checks {
		if err := check.Run(ctx); err != nil {
			report.Status = StatusNotReady
			report.Checks[check.Name] = CheckResult{Status: StatusError, Error: err.Error()}
			continue
		}
		report.Checks[check.Name] = CheckResult{Status: StatusOK}
	}
	return report
}

func writeHealth(w http.ResponseWriter, r *http.Request, code int, body any) {
	w.Header().Set("Cache-Control", "no-store")
	apierr.WriteJSON(w, r, slog.Default(), code, body)
}
