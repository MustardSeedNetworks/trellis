// SPDX-License-Identifier: BUSL-1.1

package main

// capture_test.go pins what the readiness scan tells the API, which is the
// only route by which an operator learns their host cannot measure — the log
// line it also writes is invisible on a packaged install.

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

// fixedScanner answers one way, forever. The readiness probe scans once.
type fixedScanner struct {
	networks []wifi.ScannedNetwork
	err      error
}

func (s fixedScanner) Scan(context.Context) (wifi.Sweep, error) {
	return wifi.Sweep{Networks: s.networks}, s.err
}

func capabilityOf(t *testing.T, h *api.SurveyServiceHandler) *surveyv1.GetCaptureCapabilityResponse {
	t.Helper()
	resp, err := h.GetCaptureCapability(context.Background(),
		&surveyv1.GetCaptureCapabilityRequest{})
	if err != nil {
		t.Fatalf("GetCaptureCapability: %v", err)
	}
	return resp
}

func handlerForTest(t *testing.T, scanner survey.Scanner) *api.SurveyServiceHandler {
	t.Helper()
	mgr, err := survey.NewManager(t.TempDir(), scanner, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })
	return api.NewSurveyServiceHandler(mgr)
}

func TestReadinessReportsAWorkingRadio(t *testing.T) {
	scanner := fixedScanner{networks: []wifi.ScannedNetwork{{SSID: "ap", BSSID: "00:00:00:00:00:01"}}}
	h := handlerForTest(t, scanner)

	reportCaptureReadiness(context.Background(), scanner, h)

	if got := capabilityOf(t, h); !got.GetAvailable() {
		t.Errorf("a scan that returned networks reported unavailable: %+v", got)
	}
}

// The failure that is not a missing radio: on macOS an unauthorised scan
// returns the right number of networks with every name emptied, which the
// backend reports as ErrPermission. An operator can fix that, so the remedy
// has to reach them.
func TestReadinessCarriesThePermissionRemedy(t *testing.T) {
	scanner := fixedScanner{err: capture.ErrPermission}
	h := handlerForTest(t, scanner)

	reportCaptureReadiness(context.Background(), scanner, h)

	got := capabilityOf(t, h)
	if got.GetAvailable() {
		t.Fatal("a permission failure reported an available radio")
	}
	if got.GetReason() == "" {
		t.Error("no reason given")
	}
	if got.GetRemedy() != capture.PermissionRemedy {
		t.Errorf("remedy = %q, want the platform's own %q", got.GetRemedy(), capture.PermissionRemedy)
	}
}

func TestReadinessReportsAFailedScanWithoutARemedy(t *testing.T) {
	scanner := fixedScanner{err: errors.New("radio is busy")}
	h := handlerForTest(t, scanner)

	reportCaptureReadiness(context.Background(), scanner, h)

	got := capabilityOf(t, h)
	switch {
	case got.GetAvailable():
		t.Error("a failed scan reported an available radio")
	case got.GetReason() != "radio is busy":
		t.Errorf("reason = %q, want the scanner's own error", got.GetReason())
	case got.GetRemedy() != "":
		// Inventing a step the operator cannot take is worse than silence.
		t.Errorf("remedy = %q for a failure with no known fix", got.GetRemedy())
	}
}

// A stopped Wi-Fi service is met when the adapter is opened, or later by a scan.
func TestReadinessNamesTheStoppedWiFiService(t *testing.T) {
	stopped := fmt.Errorf("%w: 1062", capture.ErrServiceOff)

	mgr, h := managerForTest(t)
	(&captureReadiness{ctx: t.Context(), radio: mgr, handler: h}).use(stopped)
	if got := capabilityOf(t, h); got.GetAvailable() || got.GetRemedy() != capture.ServiceOffRemedy {
		t.Errorf("opening the adapter: %+v, want the service's remedy", got)
	}

	scanner := fixedScanner{err: stopped}
	h = handlerForTest(t, scanner)
	reportCaptureReadiness(t.Context(), scanner, h)
	if got := capabilityOf(t, h); got.GetAvailable() || got.GetRemedy() != capture.ServiceOffRemedy {
		t.Errorf("scanning: %+v, want the service's remedy", got)
	}
}

func TestManagerWithoutAScannerSaysSoOnItsOwn(t *testing.T) {
	// No readiness probe runs when the backend failed to build, so the store
	// itself is what answers — and it must not claim a radio it does not hold.
	if got := capabilityOf(t, handlerForTest(t, nil)); got.GetAvailable() {
		t.Error("a manager with no scanner reported an available radio")
	}
}

// managerForTest is a survey store with no backend, and the API over it.
func managerForTest(t *testing.T) (*survey.Manager, *api.SurveyServiceHandler) {
	t.Helper()
	mgr, err := survey.NewManager(t.TempDir(), nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })
	return mgr, api.NewSurveyServiceHandler(mgr)
}

// Choosing another adapter checks the new radio: a backend that fails to open
// is reported with its reason, and one that opens is scanned again.
func TestReadinessFollowsTheAdapterInUse(t *testing.T) {
	mgr, h := managerForTest(t)
	r := &captureReadiness{ctx: t.Context(), radio: mgr, handler: h}
	t.Cleanup(r.stop)

	r.use(capture.ErrNoInterface)
	if got := capabilityOf(t, h); got.GetAvailable() || got.GetReason() == "" {
		t.Fatalf("a backend that did not open = %+v, want unavailable with its reason", got)
	}

	mgr.SetScanner(fixedScanner{err: capture.ErrPermission})
	r.use(nil)
	waitFor(t, "the new radio's readiness scan", func() bool {
		return capabilityOf(t, h).GetRemedy() == capture.PermissionRemedy
	})
}

// exclusiveRadio fails a sweep that starts while another is running, which is
// what two monitor sweeps on one adapter amount to.
type exclusiveRadio struct {
	inFlight, overlaps, sweeps atomic.Int32
}

func (r *exclusiveRadio) Scan(context.Context) (wifi.Sweep, error) {
	if r.inFlight.Add(1) > 1 {
		r.overlaps.Add(1)
	}
	defer r.inFlight.Add(-1)
	r.sweeps.Add(1)
	time.Sleep(20 * time.Millisecond)
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{{SSID: "lab", BSSID: "aa:bb:cc:00:00:01"}}}, nil
}

// The readiness scan of a newly chosen adapter waits its turn behind a walk
// or the live view rather than sweeping beside them.
func TestReadinessTakesItsTurnAtTheRadio(t *testing.T) {
	mgr, h := managerForTest(t)
	radio := &exclusiveRadio{}
	mgr.SetScanner(radio)
	r := &captureReadiness{ctx: t.Context(), radio: mgr, handler: h}
	t.Cleanup(r.stop)

	const liveScans = 4
	var wg sync.WaitGroup
	r.use(nil)
	for range liveScans {
		wg.Go(func() { _, _ = mgr.Scan(t.Context()) })
	}
	wg.Wait()
	waitFor(t, "the readiness scan", func() bool { return radio.sweeps.Load() == liveScans+1 })
	if n := radio.overlaps.Load(); n != 0 {
		t.Errorf("%d sweeps started while another was running", n)
	}
}
