// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/MustardSeedNetworks/roots/pkg/readiness"

	daemonv1connect "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1/daemonv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
	"github.com/MustardSeedNetworks/trellis/internal/throughput"
)

// ReadinessPath is the host-readiness report the setup wizard and Settings
// show.
const ReadinessPath = "/api/v1/readiness"

// Readiness item ids, stable for the page.
const (
	readinessCapture  = "capture"
	readinessLocation = "location"
	readinessIperf3   = "iperf3"
	readinessAdapter  = "capture-adapter"
)

// ReadinessHandler serves this host's readiness report. Every item is built
// from what the daemon already knows — the capture backend's last report, the
// location consent and whether iperf3 is on the PATH — so a page reload never
// starts a scan.
func (h *SurveyServiceHandler) ReadinessHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		report, err := readiness.New(h.readinessItems(r.Context(), runtime.GOOS, throughput.Installed())...)
		if err != nil {
			slog.Error("readiness report is invalid", "error", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(report.For(r)); err != nil {
			slog.Warn("write readiness report", "error", err)
		}
	})
}

func (h *SurveyServiceHandler) readinessItems(ctx context.Context, goos string, iperf3 bool) []readiness.Item {
	h.captureMu.RLock()
	read := h.consent
	pending := h.pendingAdapter
	h.captureMu.RUnlock()
	consent := capture.ConsentNotApplicable
	if read != nil {
		consent = read(ctx)
	}

	items := []readiness.Item{captureItem(h.captureCapability())}
	if pending != nil {
		if p, ok := pending(); ok {
			items = append(items, adapterItem(p))
		}
	}
	if item, ok := locationItem(consent, goos); ok {
		items = append(items, item)
	}
	return append(items, iperf3Item(iperf3, goos))
}

func captureItem(c CaptureCapability) readiness.Item {
	const title = "Wi-Fi capture"
	if c.Available {
		return readiness.Ready(readinessCapture, title, "This host can take Wi-Fi readings.")
	}
	remedy := c.Remedy
	if remedy == "" {
		remedy = "Run Trellis on a host with a supported Wi-Fi adapter, or reinstall it with the package for this platform."
	}
	return readiness.Missing(readinessCapture, title, c.Reason, remedy)
}

// adapterItem is an adapter chosen earlier whose approval is no longer
// recorded. It names the adapter and mode, so the password prompt says what it
// approves, and it calls the RPC Settings approves adapters with.
func adapterItem(p captureadapter.Pending) readiness.Item {
	return readiness.ApproveProcedure(readinessAdapter, "Wi-Fi adapter approval",
		fmt.Sprintf("Approve %s in %s mode: it was chosen for surveys, but its approval is no longer recorded, "+
			"so Trellis surveys with the adapter detected automatically.", p.Label, p.Mode),
		daemonv1connect.DaemonServiceApproveCaptureAdapterProcedure)
}

// locationItem is the OS location consent that lets Trellis read network
// names, on the platforms that gate them behind it.
func locationItem(c capture.Consent, goos string) (readiness.Item, bool) {
	const title = "Location access"
	switch c {
	case capture.ConsentNotApplicable:
		return readiness.Item{}, false
	case capture.ConsentGranted:
		return readiness.Ready(readinessLocation, title, "Trellis can read Wi-Fi network names."), true
	}
	detail := "The operating system hides Wi-Fi network names until Trellis is allowed to use location."
	switch goos {
	case "darwin":
		return readiness.Consent(readinessLocation, title, detail, goos, []string{
			"Open System Settings → Privacy & Security → Location Services.",
			"Turn on Location Services, then turn on Trellis.",
		}, "x-apple.systempreferences:com.apple.preference.security?Privacy_LocationServices"), true
	case "windows":
		return readiness.Consent(readinessLocation, title, detail, goos, []string{
			"Open Settings → Privacy & security → Location.",
			"Turn on Location services and Let desktop apps access your location.",
		}, "ms-settings:privacy-location"), true
	default:
		return readiness.Item{}, false
	}
}

// iperf3Item is optional for a survey: without iperf3 only the throughput
// test is unavailable, so the item says how to install it and nothing more.
func iperf3Item(installed bool, goos string) readiness.Item {
	const title = "iperf3 for throughput tests"
	if installed {
		return readiness.Ready(readinessIperf3, title, "Surveys can measure throughput.")
	}
	return readiness.Missing(readinessIperf3, title,
		"Surveys still record signal; only the throughput test needs iperf3.",
		throughput.InstallHint(goos))
}
