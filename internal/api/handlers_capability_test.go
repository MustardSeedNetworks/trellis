// SPDX-License-Identifier: BUSL-1.1

package api_test

// handlers_capability_test.go pins what a host with no radio tells a client.
//
// The daemon has always logged "no Wi-Fi capture backend on this host" and then
// served a UI that offered to walk a floor anyway; the first thing an operator
// learned was a failed capture. This RPC is what lets the UI say it first, and
// the point of these tests is that "cannot measure" is never confused with
// "cannot be used": imports, analysis and reports are unaffected.

import (
	"context"
	"testing"

	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/capture"

	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
)

func TestCaptureCapabilityWithoutARadio(t *testing.T) {
	handler := api.NewSurveyServiceHandler(mustManager(t, t.TempDir(), nil, nil, nil, nil))

	resp, err := handler.GetCaptureCapability(context.Background(),
		&surveyv1.GetCaptureCapabilityRequest{})
	if err != nil {
		t.Fatalf("GetCaptureCapability: %v", err)
	}
	if resp.GetAvailable() {
		t.Error("a manager with no scanner reported a radio")
	}
	if resp.GetReason() == "" {
		t.Error("unavailable with no reason — the client has nothing to show the operator")
	}
}

func TestCaptureCapabilityReportsWhatTheDaemonLearned(t *testing.T) {
	handler := api.NewSurveyServiceHandler(mustManager(t, t.TempDir(), nil, nil, nil, nil))
	// What the readiness scan reports on a Mac whose Location Services
	// authorization is missing: a radio that scans and cannot name what it
	// hears, which is a different sentence from having no radio at all.
	handler.SetCaptureCapability(api.CaptureCapability{
		Reason: "capture: permission denied",
		Remedy: "enable Trellis in System Settings",
	})

	resp, err := handler.GetCaptureCapability(context.Background(),
		&surveyv1.GetCaptureCapabilityRequest{})
	if err != nil {
		t.Fatalf("GetCaptureCapability: %v", err)
	}
	if resp.GetReason() != "capture: permission denied" ||
		resp.GetRemedy() != "enable Trellis in System Settings" {
		t.Errorf("reported %q / %q", resp.GetReason(), resp.GetRemedy())
	}
}

// The consent is read on every call, so a grant made in the OS's settings
// while Trellis runs shows on the next one.
func TestCaptureCapabilityReadsTheConsentLive(t *testing.T) {
	handler := api.NewSurveyServiceHandler(mustManager(t, t.TempDir(), nil, nil, nil, nil))
	get := func() surveyv1.LocationConsent {
		t.Helper()
		resp, err := handler.GetCaptureCapability(t.Context(), &surveyv1.GetCaptureCapabilityRequest{})
		if err != nil {
			t.Fatalf("GetCaptureCapability: %v", err)
		}
		return resp.GetLocationConsent()
	}
	if got := get(); got != surveyv1.LocationConsent_LOCATION_CONSENT_UNSPECIFIED {
		t.Errorf("no consent source: %v, want not applicable", got)
	}

	state := capture.ConsentDenied
	handler.SetLocationConsent(func(context.Context) capture.Consent { return state })
	for _, tt := range []struct {
		state capture.Consent
		want  surveyv1.LocationConsent
	}{
		{capture.ConsentDenied, surveyv1.LocationConsent_LOCATION_CONSENT_DENIED},
		{capture.ConsentGranted, surveyv1.LocationConsent_LOCATION_CONSENT_GRANTED},
		{capture.ConsentNotDetermined, surveyv1.LocationConsent_LOCATION_CONSENT_NOT_DETERMINED},
		{capture.ConsentUnknown, surveyv1.LocationConsent_LOCATION_CONSENT_UNKNOWN},
		{capture.ConsentNotApplicable, surveyv1.LocationConsent_LOCATION_CONSENT_UNSPECIFIED},
	} {
		state = tt.state
		if got := get(); got != tt.want {
			t.Errorf("consent %v reported as %v, want %v", tt.state, got, tt.want)
		}
	}
}
