// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// fakeHost has wlan0, the auto-detected adapter, and wlan1, each readable in
// modes, and refuses every mode with missing when it is set.
type fakeHost struct {
	modes   []capture.Mode
	missing error
}

func linuxHost() fakeHost {
	return fakeHost{modes: []capture.Mode{capture.ModeScan, capture.ModeMonitor}}
}

func (h fakeHost) Adapters() ([]capture.Adapter, error) {
	return []capture.Adapter{
		{Name: "wlan0", Label: "wlan0", AutoDetected: true, Modes: h.modes},
		{Name: "wlan1", Label: "wlan1", Modes: h.modes},
		{Name: "en1", Label: "en1", Unsupported: "macOS scans with the default Wi-Fi adapter only"},
	}, nil
}

func (h fakeHost) RequireCapabilities(capture.Mode) error { return h.missing }

func (fakeHost) Open(string, capture.Mode) (survey.Scanner, error) { return silentRadio{}, nil }

type silentRadio struct{}

func (silentRadio) Scan(context.Context) (wifi.Sweep, error) { return wifi.Sweep{}, nil }

type noRadio struct{}

func (noRadio) Adapters() ([]capture.Adapter, error) { return nil, nil }

func (noRadio) RequireCapabilities(capture.Mode) error { return nil }

func (noRadio) Open(string, capture.Mode) (survey.Scanner, error) { return nil, capture.ErrNoInterface }

func startedController(t *testing.T, host captureadapter.Host) *captureadapter.Controller {
	t.Helper()
	c := captureadapter.NewController(captureadapter.Open(t.TempDir()), host, func(survey.Scanner, error) {})
	c.Start()
	return c
}

func TestApproveCaptureAdapter(t *testing.T) {
	noRaw := &capture.CapabilityError{Mode: capture.ModeMonitor, Missing: []string{"CAP_NET_RAW"}}
	tests := []struct {
		name     string
		host     fakeHost
		adapter  string
		mode     string
		wantCode apierr.Code
		wantHint string
	}{
		{"approves another adapter", linuxHost(), "wlan1", "scan", "", ""},
		{"approves monitor mode", linuxHost(), "wlan0", "monitor", "", ""},
		{"refuses an adapter the host does not have", linuxHost(), "wlan7", "scan", apierr.InterfaceNotFound, ""},
		{"refuses monitor mode off Linux", fakeHost{modes: []capture.Mode{capture.ModeScan}},
			"wlan1", "monitor", apierr.Precondition, "Choose OS scan"},
		{"refuses an adapter the OS cannot scan with", linuxHost(), "en1", "scan", apierr.Precondition, ""},
		{"refuses a missing capability and names the service", fakeHost{modes: linuxHost().modes, missing: noRaw},
			"wlan1", "monitor", apierr.PermissionDenied, "trellisd service"},
		{"refuses a mode Trellis does not have", linuxHost(), "wlan1", "promiscuous", apierr.InvalidInput, ""},
		{"refuses an empty name", linuxHost(), "", "scan", apierr.InvalidInput, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, tt.host), nil)
			resp, err := h.ApproveCaptureAdapter(t.Context(),
				&daemonv1.ApproveCaptureAdapterRequest{Name: tt.adapter, Mode: tt.mode})
			if tt.wantCode != "" {
				e, ok := apierr.As(err)
				if !ok || e.Code != tt.wantCode {
					t.Fatalf("ApproveCaptureAdapter = %v, want %s", err, tt.wantCode)
				}
				if !strings.Contains(e.Hint, tt.wantHint) {
					t.Errorf("hint = %q, want it to contain %q", e.Hint, tt.wantHint)
				}
				return
			}
			if err != nil {
				t.Fatalf("ApproveCaptureAdapter: %v", err)
			}
			if resp.GetCaptureMode() != tt.mode {
				t.Errorf("capture mode = %q, want %q", resp.GetCaptureMode(), tt.mode)
			}
			var selected []string
			for _, a := range resp.GetAdapters() {
				for _, m := range a.GetModes() {
					if m.GetSelected() {
						selected = append(selected, a.GetName()+" "+m.GetMode())
					}
				}
			}
			if want := tt.adapter + " " + tt.mode; len(selected) != 1 || selected[0] != want {
				t.Errorf("selected = %v, want only %q", selected, want)
			}
		})
	}
}

func TestListCaptureAdaptersMarksWhatNeedsApproval(t *testing.T) {
	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, linuxHost()), nil)
	resp, err := h.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
	if err != nil {
		t.Fatalf("ListCaptureAdapters: %v", err)
	}
	needs := map[string]bool{}
	for _, a := range resp.GetAdapters() {
		for _, m := range a.GetModes() {
			needs[a.GetName()+" "+m.GetMode()] = m.GetNeedsApproval()
		}
	}
	want := map[string]bool{"wlan0 scan": false, "wlan0 monitor": true, "wlan1 scan": true, "wlan1 monitor": true}
	for k, v := range want {
		if got, ok := needs[k]; !ok || got != v {
			t.Errorf("%s needs approval = %v (listed %v), want %v", k, got, ok, v)
		}
	}
	if en1 := resp.GetAdapters()[2]; len(en1.GetModes()) != 0 || en1.GetUnsupportedReason() != "adapter_not_default" {
		t.Errorf("en1 = %v, want it listed with no modes and the code of its reason", en1)
	}
}

// pending_approval is set only for a stored choice Start fell back from for
// want of its approval, and approving that pair clears it.
func TestListCaptureAdaptersReportsThePendingApproval(t *testing.T) {
	dir := t.TempDir()
	store := captureadapter.Open(dir)
	if err := store.Select(captureadapter.Entry{Name: "wlan1", Mode: capture.ModeMonitor}); err != nil {
		t.Fatalf("Select: %v", err)
	}
	c := captureadapter.NewController(store, linuxHost(), func(survey.Scanner, error) {})
	c.Start()
	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, c, nil)

	resp, err := h.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
	if err != nil {
		t.Fatalf("ListCaptureAdapters: %v", err)
	}
	p := resp.GetPendingApproval()
	if p.GetName() != "wlan1" || p.GetLabel() != "wlan1" || p.GetMode() != "monitor" {
		t.Fatalf("pending_approval = %v, want wlan1 in monitor mode", p)
	}
	if _, err := h.ApproveCaptureAdapter(t.Context(),
		&daemonv1.ApproveCaptureAdapterRequest{Name: p.GetName(), Mode: p.GetMode()}); err != nil {
		t.Fatalf("ApproveCaptureAdapter: %v", err)
	}
	resp, err = h.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
	if err != nil {
		t.Fatalf("ListCaptureAdapters: %v", err)
	}
	if resp.GetPendingApproval() != nil {
		t.Errorf("pending_approval = %v after approving it", resp.GetPendingApproval())
	}

	// A fresh daemon has nothing pending.
	fresh := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, linuxHost()), nil)
	resp, err = fresh.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
	if err != nil || resp.GetPendingApproval() != nil {
		t.Errorf("fresh daemon: pending_approval = %v, %v; want none", resp.GetPendingApproval(), err)
	}
}

// The audit line names the operator, the adapter, the mode and the outcome,
// on success and on refusal.
// Select needs no password, so it switches only to what is approved already
// and answers anything else with the code the UI opens the approval dialog on.
func TestSelectCaptureAdapterRefusesWhatIsNotApproved(t *testing.T) {
	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, linuxHost()), nil)
	selectAdapter := func(name, mode string) error {
		_, err := h.SelectCaptureAdapter(t.Context(), &daemonv1.SelectCaptureAdapterRequest{Name: name, Mode: mode})
		return err
	}

	err := selectAdapter("wlan1", "scan")
	if e, ok := apierr.As(err); !ok || e.Code != apierr.InterfaceNotApproved || e.Hint == "" {
		t.Fatalf("selecting an unapproved adapter = %v, want interface_not_approved with a hint", err)
	}
	if _, err := h.ApproveCaptureAdapter(t.Context(),
		&daemonv1.ApproveCaptureAdapterRequest{Name: "wlan1", Mode: "scan"}); err != nil {
		t.Fatalf("ApproveCaptureAdapter: %v", err)
	}
	for _, name := range []string{"wlan0", "wlan1"} {
		if err := selectAdapter(name, "scan"); err != nil {
			t.Errorf("switching to %s, which needs no new approval = %v", name, err)
		}
	}
	if e, ok := apierr.As(selectAdapter("wlan1", "monitor")); !ok || e.Code != apierr.InterfaceNotApproved {
		t.Errorf("monitor on an adapter approved for scanning = %v, want interface_not_approved", e)
	}
}

func TestApproveCaptureAdapterAuditsTheChoice(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, linuxHost()), nil)
	if _, err := h.ApproveCaptureAdapter(t.Context(),
		&daemonv1.ApproveCaptureAdapterRequest{Name: "wlan1", Mode: "monitor"}); err != nil {
		t.Fatalf("ApproveCaptureAdapter: %v", err)
	}
	if _, err := h.ApproveCaptureAdapter(t.Context(),
		&daemonv1.ApproveCaptureAdapterRequest{Name: "wlan7", Mode: "scan"}); err == nil {
		t.Fatal("an unknown adapter was selected")
	}
	for _, want := range []string{
		"event=capture.adapter_approved", "adapter=wlan1", "mode=monitor", "outcome=added",
		"event=capture.adapter_approval_failed", "adapter=wlan7",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("audit log lacks %q:\n%s", want, buf.String())
		}
	}
}

// A host with no radio lists nothing and says capture is unavailable.
func TestListCaptureAdaptersOnAHostWithNoRadio(t *testing.T) {
	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, noRadio{}), nil)
	resp, err := h.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
	if err != nil || len(resp.GetAdapters()) != 0 {
		t.Fatalf("ListCaptureAdapters = %v, %v; want an empty list", resp, err)
	}
	if _, err := h.SelectCaptureAdapter(t.Context(),
		&daemonv1.SelectCaptureAdapterRequest{Name: "wlan0", Mode: "scan"}); !errors.Is(err, captureadapter.ErrUnknownAdapter) {
		t.Errorf("selecting on a host with no radio = %v, want unknown adapter", err)
	}
}

// An approvals file that does not parse, as one of a later version, approves
// nothing: the list is still shown, the auto-detected adapter is still
// selectable, and choosing another names the file. Approving sets it aside.
func TestAMalformedApprovalsFileApprovesNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, captureadapter.ApprovalsFile)
	if err := os.WriteFile(path, []byte("wlan1 sideways\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := captureadapter.NewController(captureadapter.Open(dir), linuxHost(), func(survey.Scanner, error) {})
	c.Start()
	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, c, nil)

	resp, err := h.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
	if err != nil {
		t.Fatalf("ListCaptureAdapters: %v", err)
	}
	if wlan1 := resp.GetAdapters()[1]; !wlan1.GetModes()[0].GetNeedsApproval() {
		t.Errorf("wlan1 = %v, want it to need approval", wlan1)
	}
	if _, err := h.SelectCaptureAdapter(t.Context(),
		&daemonv1.SelectCaptureAdapterRequest{Name: "wlan0", Mode: "scan"}); err != nil {
		t.Errorf("the auto-detected adapter = %v, want it selectable", err)
	}
	_, err = h.SelectCaptureAdapter(t.Context(), &daemonv1.SelectCaptureAdapterRequest{Name: "wlan1", Mode: "scan"})
	if e, ok := apierr.As(err); !ok || e.Code != apierr.ConfigInvalid || !strings.Contains(e.Message, path) {
		t.Errorf("choosing wlan1 = %v, want config_invalid naming %s", err, path)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != "wlan1 sideways\n" {
		t.Errorf("the refused file holds %q, %v; want it as it was", got, readErr)
	}
	if _, err = h.ApproveCaptureAdapter(t.Context(),
		&daemonv1.ApproveCaptureAdapterRequest{Name: "wlan1", Mode: "scan"}); err != nil {
		t.Errorf("approving wlan1 = %v, want the unreadable file replaced", err)
	}
}

// Withdrawing an approval answers with the list as it now stands; withdrawing
// the adapter in use falls back to the auto-detected one with nothing left
// pending, and one with no approval is refused with a next step.
func TestWithdrawCaptureAdapterApproval(t *testing.T) {
	tests := []struct {
		name         string
		approve      string
		reselect     string
		withdraw     string
		wantCode     apierr.Code
		wantSelected string
	}{
		{"withdraws an adapter not in use", "wlan1 scan", "wlan0", "wlan1", "", "wlan0 scan"},
		{"withdraws the adapter in use", "wlan1 monitor", "", "wlan1", "", "wlan0 scan"},
		{"withdraws monitor mode on the auto-detected adapter", "wlan0 monitor", "", "wlan0", "", "wlan0 scan"},
		{"refuses an adapter with no approval", "wlan1 scan", "", "wlan0", apierr.NotFound, "wlan1 scan"},
		{"refuses an adapter the host has never approved", "", "", "wlan7", apierr.NotFound, "wlan0 scan"},
		{"refuses an empty name", "", "", "", apierr.InvalidInput, "wlan0 scan"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, linuxHost()), nil)
			if name, mode, ok := strings.Cut(tt.approve, " "); ok {
				if _, err := h.ApproveCaptureAdapter(t.Context(),
					&daemonv1.ApproveCaptureAdapterRequest{Name: name, Mode: mode}); err != nil {
					t.Fatalf("ApproveCaptureAdapter: %v", err)
				}
			}
			if tt.reselect != "" {
				if _, err := h.SelectCaptureAdapter(t.Context(),
					&daemonv1.SelectCaptureAdapterRequest{Name: tt.reselect, Mode: "scan"}); err != nil {
					t.Fatalf("SelectCaptureAdapter: %v", err)
				}
			}

			resp, err := h.WithdrawCaptureAdapterApproval(t.Context(),
				&daemonv1.WithdrawCaptureAdapterApprovalRequest{Name: tt.withdraw})
			if tt.wantCode != "" {
				if e, ok := apierr.As(err); !ok || e.Code != tt.wantCode || e.Hint == "" {
					t.Fatalf("WithdrawCaptureAdapterApproval = %v, want %s with a hint", err, tt.wantCode)
				}
			} else if err != nil {
				t.Fatalf("WithdrawCaptureAdapterApproval: %v", err)
			}

			list, err := h.ListCaptureAdapters(t.Context(), &daemonv1.ListCaptureAdaptersRequest{})
			if err != nil {
				t.Fatalf("ListCaptureAdapters: %v", err)
			}
			if list.GetPendingApproval() != nil {
				t.Errorf("pending_approval = %v, want none", list.GetPendingApproval())
			}
			adapters := list.GetAdapters()
			if tt.wantCode == "" {
				adapters = resp.GetAdapters()
				if resp.GetCaptureMode() != "scan" {
					t.Errorf("capture mode = %q, want scan", resp.GetCaptureMode())
				}
			}
			var selected []string
			for _, a := range adapters {
				for _, m := range a.GetModes() {
					if m.GetSelected() {
						selected = append(selected, a.GetName()+" "+m.GetMode())
					}
					if tt.wantCode == "" && a.GetName() == tt.withdraw && m.GetApproved() {
						t.Errorf("%s %s is still approved", a.GetName(), m.GetMode())
					}
				}
			}
			if len(selected) != 1 || selected[0] != tt.wantSelected {
				t.Errorf("selected = %v, want only %q", selected, tt.wantSelected)
			}
		})
	}
}

func TestWithdrawCaptureAdapterApprovalAuditsIt(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, startedController(t, linuxHost()), nil)
	if _, err := h.ApproveCaptureAdapter(t.Context(),
		&daemonv1.ApproveCaptureAdapterRequest{Name: "wlan1", Mode: "scan"}); err != nil {
		t.Fatalf("ApproveCaptureAdapter: %v", err)
	}
	withdraw := &daemonv1.WithdrawCaptureAdapterApprovalRequest{Name: "wlan1"}
	if _, err := h.WithdrawCaptureAdapterApproval(t.Context(), withdraw); err != nil {
		t.Fatalf("WithdrawCaptureAdapterApproval: %v", err)
	}
	if _, err := h.WithdrawCaptureAdapterApproval(t.Context(), withdraw); err == nil {
		t.Fatal("an approval was withdrawn twice")
	}
	for _, want := range []string{
		"event=capture.adapter_approval_withdrawn", "adapter=wlan1",
		"event=capture.adapter_withdrawal_failed",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("audit log lacks %q:\n%s", want, buf.String())
		}
	}
}
