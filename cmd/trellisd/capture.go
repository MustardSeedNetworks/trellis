// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/MustardSeedNetworks/roots/pkg/supervise"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/scanhelper"
)

// reportCaptureReadiness asks the OS for capture permission and then performs
// one scan, so an operator learns whether this host can contribute measured
// survey points before walking a building rather than after.
//
// The scan is the check. On macOS a survey without Location Services
// authorization does not fail — it records the right number of networks with
// every name and BSSID emptied — so [capture.Scanner] reports that state as
// [capture.ErrPermission] and a successful scan is proof that identifiers came
// back. That makes the count below meaningful and keeps identifiers, which say
// where the operator is, out of the log.
//
// It runs in its own goroutine: an active scan takes three to four seconds and
// nothing else should wait on it.
// It also reports the outcome to the API handler, so a client can say what
// this host can do before an operator walks a building. The log line alone was
// only ever visible to whoever started the daemon, which on a packaged install
// is nobody.
func reportCaptureReadiness(ctx context.Context, scanner survey.Scanner, h *api.SurveyServiceHandler) {
	if err := capture.Authorize(); err != nil {
		slog.Warn("capture permission incomplete", "error", err)
	}

	sweep, err := scanner.Scan(ctx)
	if ctx.Err() != nil {
		// Superseded by another adapter, or the daemon is stopping: what
		// this scan learned is no longer about the radio in use.
		return
	}
	switch {
	case errors.Is(err, capture.ErrPermission):
		slog.Error("capture cannot read network names; a survey would record nameless BSSIDs",
			"error", err,
			"fix", capture.PermissionRemedy)
		h.SetCaptureCapability(api.CaptureCapability{
			Reason: err.Error(),
			Remedy: capture.PermissionRemedy,
		})
	case errors.Is(err, scanhelper.ErrNoHelper):
		slog.Warn("no scan helper connected; the service scans once a user signs in", "error", err)
		h.SetCaptureCapability(api.CaptureCapability{Reason: err.Error(), Remedy: scanhelper.Remedy})
	case err != nil:
		slog.Error("capture scan failed", "error", err)
		h.SetCaptureCapability(api.CaptureCapability{Reason: err.Error(), Remedy: serviceRemedy(err)})
	default:
		slog.Info("capture ready", "networks", len(sweep.Networks))
		h.SetCaptureCapability(api.CaptureCapability{Available: true})
	}
}

// serviceRemedy is the next step when Windows' Wi-Fi service is what is
// missing, and empty for a failure nobody can name a fix for.
func serviceRemedy(err error) string {
	if errors.Is(err, capture.ErrServiceOff) {
		return capture.ServiceOffRemedy
	}
	return ""
}

// captureReadiness checks the radio again whenever the backend changes, so what
// a client is told about this host follows the adapter in use.
//
// radio is the survey manager, not the backend: the probe takes its turn at
// the one radio like a walk or the live view does. A monitor sweep run beside
// another would find the other's monitor interface, take it for a crashed
// run's leftover and delete it mid-sweep.
type captureReadiness struct {
	ctx     context.Context
	radio   survey.Scanner
	handler *api.SurveyServiceHandler
	group   *supervise.Group
}

// use reports a backend that could not be opened, or starts the readiness
// scan of the one just installed. Until that scan answers, the new backend is
// reported available, as a backend that opened is at start.
func (r *captureReadiness) use(err error) {
	r.stop()
	if err != nil {
		slog.Warn("no Wi-Fi capture backend on this host; imported surveys only", "error", err)
		r.handler.SetCaptureCapability(api.CaptureCapability{Reason: err.Error(), Remedy: serviceRemedy(err)})
		return
	}
	r.handler.SetCaptureCapability(api.CaptureCapability{Available: true})
	r.group = superviseCaptureReadiness(r.ctx, r.radio, r.handler)
}

// stop ends the running readiness scan, waiting no longer than its grace: a
// scan in a driver call cannot be interrupted, and its result is dropped.
func (r *captureReadiness) stop() {
	if r.group == nil {
		return
	}
	stopCtx, cancel := context.WithTimeout(context.Background(), readinessStopGrace)
	defer cancel()
	if err := r.group.Stop(stopCtx); err != nil {
		slog.Debug("readiness scan outlived its stop grace", "error", err)
	}
	r.group = nil
}

// superviseCaptureReadiness runs the readiness scan under roots'
// supervisor and returns the group so the caller can stop it.
//
// The scan reaches a Wi-Fi driver through an OS permission check, which is
// exactly the kind of call that faults rather than returning an error. Run bare
// it was one panic away from taking the daemon down before it had served a
// request (D-TRL-6).
//
// Giving up is not fatal. A host with no backend still serves imported surveys,
// which is why a missing backend is already reported and not fatal above; a
// backend that panicked is the same answer for the operator, said the same way.
func superviseCaptureReadiness(
	ctx context.Context,
	scanner survey.Scanner,
	h *api.SurveyServiceHandler,
) *supervise.Group {
	group := supervise.New(nil)
	group.Add("capture-readiness", supervise.RestartN(captureReadinessRestarts),
		func(ctx context.Context) error {
			reportCaptureReadiness(ctx, scanner, h)
			return nil
		})
	group.Start(ctx)

	go func() {
		if err := group.Wait(); err != nil {
			slog.Error("capture readiness gave up; this host reports no capture backend", "error", err)
			h.SetCaptureCapability(api.CaptureCapability{Reason: err.Error()})
		}
	}()
	return group
}
