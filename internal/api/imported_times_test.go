// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/pdfdoc/pdfdoctest"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
)

// importedTimes imports a walk and returns, from a store that was opened again, the time
// that ListSamples has for each point ("" for none) and the text of the report.
func importedTimes(t *testing.T, points ...[]byte) ([]string, []string) {
	t.Helper()
	dir := t.TempDir()
	manager := mustManager(t, dir, nil, nil, nil, nil)
	imported, err := api.NewSurveyServiceHandler(manager).ImportAirMapper(context.Background(),
		&surveyv1.ImportAirMapperRequest{Name: "Imported", AmpData: airMapperWalk(t, "{}", points...)})
	if err != nil {
		t.Fatal(err)
	}
	if err = manager.Close(); err != nil {
		t.Fatal(err)
	}
	manager = mustManager(t, dir, nil, nil, nil, nil)
	if err = manager.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	id := imported.GetSurvey().GetId()
	got, err := api.NewSurveyServiceHandler(manager).ListSamples(context.Background(), &surveyv1.ListSamplesRequest{SurveyId: id})
	if err != nil {
		t.Fatal(err)
	}
	var times []string
	for _, sample := range got.GetSamples() {
		at := ""
		if sample.CapturedAt != nil {
			at = sample.GetCapturedAt().AsTime().Format(time.RFC3339)
		}
		times = append(times, at)
	}
	options := survey.DefaultReportOptions()
	options.IncludeRawData, options.Language = true, reporttext.English
	pdf, err := manager.GenerateReport(id, options)
	if err != nil {
		t.Fatal(err)
	}
	return times, pdfdoctest.Text(t, pdf)
}

func TestAnImportedWalkKeepsItsTimes(t *testing.T) {
	t.Parallel()
	const start = 1749904200000 // 2025-06-14T12:30:00Z in milliseconds
	last := time.UnixMilli(start + 9000)
	times, report := importedTimes(t,
		heard(10, 10, "corp", 6, -50, -95, start),
		heard(20, 20, "corp", 6, -55, -95, start+5000),
		associated(-60), // without a time
		heard(30, 30, "corp", 6, -60, -95, start+9000),
	)
	if want := []string{"2025-06-14T12:30:00Z", "2025-06-14T12:30:05Z", "", "2025-06-14T12:30:09Z"}; !slices.Equal(times, want) {
		t.Errorf("times = %q, want %q", times, want)
	}
	for _, want := range []string{
		"Survey Date: " + last.Format("January 2, 2006"), last.Format(time.TimeOnly),
	} {
		if !slices.Contains(report, want) {
			t.Errorf("the report does not say %q:\n%s", want, strings.Join(report, "\n"))
		}
	}
	if slices.Contains(report, "00:00:00") {
		t.Error("the report gives the point without a time one")
	}
}

func TestAWalkWithoutTimesIsNotDatedToItsImport(t *testing.T) {
	t.Parallel()
	times, report := importedTimes(t, associated(-60), associated(-70))
	if !slices.Equal(times, []string{"", ""}) {
		t.Errorf("times = %q, want none", times)
	}
	if !slices.Contains(report, "Survey Date: not recorded") {
		t.Errorf("the report does not say that the date is not recorded:\n%s", strings.Join(report, "\n"))
	}
}
