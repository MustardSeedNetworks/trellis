// SPDX-License-Identifier: BUSL-1.1

package api_test

// The PDF used to be analysed at the RSSI default whatever the operator chose
// on the Coverage page: the Go report options had a metric and threshold, the
// wire message did not (#509). These tests read the findings back out of the
// rendered PDF, because the mapping is only fixed if the document says so.

import (
	"context"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/pdfdoc/pdfdoctest"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
)

// marginFloorSurvey walks a floor at -55 dBm with a 22 dB margin: clean
// against either metric's default, short of a 25 dB SNR threshold.
func marginFloorSurvey(t *testing.T) (*api.SurveyServiceHandler, string) {
	t.Helper()

	manager := mustManager(t, t.TempDir(), scriptedScanner{networks: []wifi.ScannedNetwork{
		{SSID: "margin", BSSID: "aa:bb:cc:00:00:0a", Signal: -55, NoiseFloor: -77, SNR: 22, Channel: 6, Frequency: 2437},
	}}, nil, nil, nil)
	handler := api.NewSurveyServiceHandler(manager)
	ctx := context.Background()

	created, err := handler.CreateSurvey(ctx,
		&surveyv1.CreateSurveyRequest{Name: "margin", Interface: "en0"})
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	id := created.GetSurvey().GetId()
	if _, err := handler.StartSurvey(ctx,
		&surveyv1.StartSurveyRequest{Id: id}); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	for _, at := range []struct{ x, y int32 }{{10, 10}, {60, 10}, {110, 10}, {160, 10}} {
		if _, err := handler.CapturePoint(ctx,
			&surveyv1.CapturePointRequest{SurveyId: id, X: at.x, Y: at.y}); err != nil {
			t.Fatalf("CapturePoint: %v", err)
		}
	}
	return handler, id
}

func generateFindings(t *testing.T, options *surveyv1.ReportOptions) string {
	t.Helper()
	handler, id := marginFloorSurvey(t)
	resp, err := handler.GenerateReport(context.Background(),
		&surveyv1.GenerateReportRequest{SurveyId: id, Options: options, Language: "en"})
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}
	return strings.Join(pdfdoctest.Text(t, resp.GetPdf()), "\n")
}

func TestGenerateReport_AnalysesAtTheRequestedMetricAndThreshold(t *testing.T) {
	t.Parallel()

	text := generateFindings(t, &surveyv1.ReportOptions{
		IncludeRecommendations: true, Metric: "snr", Threshold: 25,
	})

	if !strings.Contains(text, "a margin between 20 and 25 dB") {
		t.Errorf("the findings are not the SNR analysis at the requested 25 dB:\n%s", text)
	}
}

func TestGenerateReport_NoMetricOrThresholdIsTheRSSIDefault(t *testing.T) {
	t.Parallel()

	text := generateFindings(t, &surveyv1.ReportOptions{IncludeRecommendations: true})

	if !strings.Contains(text, "No significant dead zones detected.") {
		t.Errorf("an unset metric was not analysed as RSSI at its default:\n%s", text)
	}
	if strings.Contains(text, "noise") {
		t.Errorf("an unset metric produced SNR findings:\n%s", text)
	}
}

func TestGenerateReport_RefusesAMetricWithNoDeadZoneRule(t *testing.T) {
	t.Parallel()

	handler, id := marginFloorSurvey(t)
	_, err := handler.GenerateReport(context.Background(),
		&surveyv1.GenerateReportRequest{
			SurveyId: id, Language: "en", Options: &surveyv1.ReportOptions{Metric: "throughput"},
		})

	if wireCode(err) != connect.CodeInvalidArgument {
		t.Errorf("err = %v, want InvalidArgument", err)
	}
}

func TestGenerateReport_IsWrittenInTheRequestedLanguage(t *testing.T) {
	t.Parallel()
	handler, id := marginFloorSurvey(t)
	for language, title := range map[string]string{
		"en": "Wi-Fi Site Survey Report", "es": "Informe del estudio Wi-Fi",
	} {
		resp, err := handler.GenerateReport(t.Context(), &surveyv1.GenerateReportRequest{SurveyId: id, Language: language})
		if err != nil {
			t.Fatalf("%s: %v", language, err)
		}
		if text := pdfdoctest.Text(t, resp.GetPdf()); !slices.Contains(text, title) {
			t.Errorf("%s: the report has no title %q", language, title)
		}
	}
}

func TestGenerateReport_RefusesARequestWithoutALanguageOfOurs(t *testing.T) {
	t.Parallel()
	handler, id := marginFloorSurvey(t)
	for _, language := range []string{"", "fr"} {
		_, err := handler.GenerateReport(t.Context(), &surveyv1.GenerateReportRequest{SurveyId: id, Language: language})
		if e, ok := apierr.As(err); !ok || e.Code != apierr.InvalidInput || e.Field != "language" {
			t.Errorf("%q: err = %v, want invalid_input on language", language, err)
		}
	}
}
