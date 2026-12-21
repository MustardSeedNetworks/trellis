// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/readiness"

	daemonv1connect "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1/daemonv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

func TestReadinessItems(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		capability CaptureCapability
		consent    capture.Consent
		goos       string
		iperf3     bool
		want       map[string]readiness.State
		wantReady  bool
	}{
		{
			name:       "a Linux host with everything",
			capability: CaptureCapability{Available: true},
			consent:    capture.ConsentNotApplicable,
			goos:       "linux",
			iperf3:     true,
			want:       map[string]readiness.State{"capture": readiness.StateReady, "iperf3": readiness.StateReady},
			wantReady:  true,
		},
		{
			name:       "missing capabilities and iperf3 are installer items",
			capability: CaptureCapability{Reason: "no CAP_NET_ADMIN", Remedy: "reinstall the package"},
			consent:    capture.ConsentNotApplicable,
			goos:       "linux",
			want:       map[string]readiness.State{"capture": readiness.StateMissing, "iperf3": readiness.StateMissing},
		},
		{
			name:       "macOS without location consent",
			capability: CaptureCapability{Available: true},
			consent:    capture.ConsentNotDetermined,
			goos:       "darwin",
			iperf3:     true,
			want: map[string]readiness.State{
				"capture": readiness.StateReady, "location": readiness.StateConsent, "iperf3": readiness.StateReady,
			},
		},
		{
			name:       "Windows with location granted",
			capability: CaptureCapability{Available: true},
			consent:    capture.ConsentGranted,
			goos:       "windows",
			iperf3:     true,
			want: map[string]readiness.State{
				"capture": readiness.StateReady, "location": readiness.StateReady, "iperf3": readiness.StateReady,
			},
			wantReady: true,
		},
		{
			name:       "Windows with location denied",
			capability: CaptureCapability{Available: true},
			consent:    capture.ConsentDenied,
			goos:       "windows",
			want: map[string]readiness.State{
				"capture": readiness.StateReady, "location": readiness.StateConsent, "iperf3": readiness.StateMissing,
			},
		},
		{
			name:       "an unexplained capture failure still names a remedy",
			capability: CaptureCapability{Reason: "scan failed"},
			consent:    capture.ConsentNotApplicable,
			goos:       "linux",
			iperf3:     true,
			want:       map[string]readiness.State{"capture": readiness.StateMissing, "iperf3": readiness.StateReady},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := &SurveyServiceHandler{}
			h.SetCaptureCapability(tc.capability)
			h.SetLocationConsent(func(context.Context) capture.Consent { return tc.consent })

			report, err := readiness.New(h.readinessItems(t.Context(), tc.goos, tc.iperf3)...)
			if err != nil {
				t.Fatalf("readiness.New: %v", err)
			}
			got := make(map[string]readiness.State, len(report.Items))
			for _, it := range report.Items {
				got[it.ID] = it.State
			}
			if len(got) != len(tc.want) {
				t.Fatalf("items = %v, want %v", got, tc.want)
			}
			for id, state := range tc.want {
				if got[id] != state {
					t.Errorf("%s = %q, want %q", id, got[id], state)
				}
			}
			if report.Ready != tc.wantReady {
				t.Errorf("Ready = %v, want %v", report.Ready, tc.wantReady)
			}
		})
	}
}

// iperf3 is installed with the platform's own tool, so the missing item names
// that tool rather than a generic instruction.
func TestIperf3ItemNamesThePlatformsInstaller(t *testing.T) {
	t.Parallel()
	for goos, want := range map[string]string{
		"linux": "sudo apt install iperf3", "darwin": "brew install iperf3", "windows": "iperf.fr",
	} {
		item := iperf3Item(false, goos)
		if item.Action == nil || !strings.Contains(item.Action.Installer, want) {
			t.Errorf("iperf3Item(%s) = %+v, want %q in the installer step", goos, item.Action, want)
		}
	}
}

func TestReadinessHandlerServesJSON(t *testing.T) {
	t.Parallel()
	h := &SurveyServiceHandler{}
	h.SetCaptureCapability(CaptureCapability{Available: true})

	rec := httptest.NewRecorder()
	h.ReadinessHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, ReadinessPath, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %q", ReadinessPath, rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), `"id":"capture"`) {
		t.Errorf("body = %q, want the capture item", rec.Body.String())
	}
}

// A stored adapter choice waiting on approval is an approve item that names
// the adapter and mode and calls the RPC Settings uses; with none, there is
// no item.
func TestAdapterApprovalItem(t *testing.T) {
	t.Parallel()
	pending := captureadapter.Pending{Name: "wlan1", Label: "Alfa AWUS036ACM", Mode: capture.ModeMonitor}
	tests := []struct {
		name    string
		pending func() (captureadapter.Pending, bool)
		want    bool
	}{
		{"no reader", nil, false},
		{"nothing pending", func() (captureadapter.Pending, bool) { return captureadapter.Pending{}, false }, false},
		{"a selection waiting on approval", func() (captureadapter.Pending, bool) { return pending, true }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := &SurveyServiceHandler{}
			h.SetCaptureCapability(CaptureCapability{Available: true})
			if tc.pending != nil {
				h.SetPendingAdapter(tc.pending)
			}
			report, err := readiness.New(h.readinessItems(t.Context(), "linux", true)...)
			if err != nil {
				t.Fatalf("readiness.New: %v", err)
			}
			var item *readiness.Item
			for i := range report.Items {
				if report.Items[i].ID == readinessAdapter {
					item = &report.Items[i]
				}
			}
			if (item != nil) != tc.want {
				t.Fatalf("adapter item = %+v, want present %v", item, tc.want)
			}
			if item == nil {
				if !report.Ready {
					t.Error("a host with nothing pending is not ready")
				}
				return
			}
			if item.State != readiness.StateApprove || report.Ready {
				t.Errorf("state = %q, ready = %v; want approve, not ready", item.State, report.Ready)
			}
			if item.Action.Procedure != daemonv1connect.DaemonServiceApproveCaptureAdapterProcedure {
				t.Errorf("procedure = %q", item.Action.Procedure)
			}
			if !strings.Contains(item.Detail, "Alfa AWUS036ACM") || !strings.Contains(item.Detail, "monitor") {
				t.Errorf("detail %q does not name the adapter and mode it approves", item.Detail)
			}
		})
	}
}
