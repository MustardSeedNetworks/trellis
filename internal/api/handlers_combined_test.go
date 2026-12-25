package api_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
)

const adapterPrefix = "00:00:5e:00:53:"

// adapterScanner hears one access point at signal, through receiver.
type adapterScanner struct {
	signal   int
	receiver *wifi.Receiver
}

func (s *adapterScanner) Scan(context.Context) (wifi.Sweep, error) {
	return wifi.Sweep{Receiver: *s.receiver, Networks: []wifi.ScannedNetwork{{
		SSID: "corp", BSSID: westAP, Signal: s.signal, Channel: 1, Frequency: 2412,
	}}}, nil
}

type combinedFixture struct {
	handler *api.SurveyServiceHandler
	manager *survey.Manager
	scanner *adapterScanner
}

func newCombinedFixture(t *testing.T) *combinedFixture {
	t.Helper()
	scanner := &adapterScanner{}
	manager := mustManager(t, t.TempDir(), scanner, nil, nil, nil)
	return &combinedFixture{handler: api.NewSurveyServiceHandler(manager), manager: manager, scanner: scanner}
}

func combinedPlan() *survey.FloorPlan {
	return &survey.FloorPlan{ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.05}
}

// walk is a survey of the shared plan with a reading every 20 pixels from x0 to
// x1, taken by the adapter whose hardware address ends in unit.
func (f *combinedFixture) walk(t *testing.T, name, unit string, x0, x1, signal int) *surveyv1.WalkChoice {
	t.Helper()
	f.scanner.signal = signal
	f.scanner.receiver = &wifi.Receiver{Name: "wlan0", Model: "Adapter", Mode: "scan", Firmware: "99"}
	if unit != "" {
		f.scanner.receiver.HardwareAddr = adapterPrefix + unit
	}
	created, err := f.manager.CreateSurvey(name, "", "", survey.TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.manager.UpdateFloorPlan(created.ID, combinedPlan()); err != nil {
		t.Fatal(err)
	}
	if err = f.manager.StartSurvey(created.ID); err != nil {
		t.Fatal(err)
	}
	for x := x0; x <= x1; x += 20 {
		if _, err = f.manager.CapturePoint(t.Context(), created.ID, x, 50); err != nil {
			t.Fatal(err)
		}
	}
	return &surveyv1.WalkChoice{SurveyId: created.ID, FloorId: created.ActiveFloorID}
}

func (f *combinedFixture) combine(t *testing.T, walks ...*surveyv1.WalkChoice) *surveyv1.CombinedMap {
	t.Helper()
	reply, err := f.handler.CreateCombinedMap(t.Context(), &surveyv1.CreateCombinedMapRequest{
		Name: "North wing", Walks: walks, MainFloorId: walks[0].GetFloorId(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return reply.GetMap()
}

func TestACombinedMapSaysWhoseReadingsItShows(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	main, other := f.walk(t, "Main", "01", 0, 200, -50), f.walk(t, "Other", "02", 0, 380, -80)
	id := f.combine(t, main, other).GetId()

	heat, err := f.handler.GetHeatmap(t.Context(), &surveyv1.GetHeatmapRequest{CombinedMapId: id, Metric: "rssi"})
	if err != nil {
		t.Fatal(err)
	}
	parts := heat.GetCombined()
	if len(parts.GetAdapters()) != 2 || len(parts.GetOwner()) != len(heat.GetGrid()) || len(heat.GetAccessPoints()) != 1 {
		t.Fatalf("%d adapters, %d owners of %d cells, %d access points",
			len(parts.GetAdapters()), len(parts.GetOwner()), len(heat.GetGrid()), len(heat.GetAccessPoints()))
	}
	for i, value := range heat.GetGrid() {
		if want := []float32{-50, -80}[parts.GetOwner()[i]]; value < want-0.01 || value > want+0.01 {
			t.Fatalf("cell %d of adapter %d is %v, want %v", i, parts.GetOwner()[i], value, want)
		}
	}
	first, second := parts.GetAdapters()[0], parts.GetAdapters()[1]
	if first.GetFloorIds()[0] != main.GetFloorId() || first.MedianDifferenceDb != nil || !first.GetUnitKnown() {
		t.Errorf("the main adapter is %v", first)
	}
	if second.MedianDifferenceDb == nil || second.GetMedianDifferenceDb() != -30 || second.GetCommonPlaces() != 11 ||
		second.GetVersions()[0].GetFirmware() != "99" {
		t.Errorf("the other adapter is %v", second)
	}
	if strings.Contains(heat.String(), adapterPrefix) {
		t.Error("the reply gives away a hardware address")
	}

	// The other adapter's weak readings count only where the main one did not
	// walk, the same places as on the picture.
	coverage, err := f.handler.GetCoverage(t.Context(), &surveyv1.GetCoverageRequest{CombinedMapId: id})
	if err != nil {
		t.Fatal(err)
	}
	if score := coverage.GetCoverageScore(); score <= 55 || score >= 70 {
		t.Errorf("the coverage score is %v, want 11 good places of 18", score)
	}
}

func TestACombinedMapNamesTheWalkItLeavesOut(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	main, plan, scale := f.walk(t, "Main", "01", 0, 100, -50), f.walk(t, "Plan", "01", 0, 100, -50), f.walk(t, "Scale", "01", 0, 100, -50)
	id := f.combine(t, main, plan, scale).GetId()
	replaced, rescaled := combinedPlan(), combinedPlan()
	replaced.ImageData, rescaled.ScaleM = "new", 0.1
	if err := f.manager.UpdateFloorPlan(plan.GetSurveyId(), replaced); err != nil {
		t.Fatal(err)
	}
	if err := f.manager.UpdateFloorPlan(scale.GetSurveyId(), rescaled); err != nil {
		t.Fatal(err)
	}
	heat, err := f.handler.GetHeatmap(t.Context(), &surveyv1.GetHeatmapRequest{CombinedMapId: id})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, out := range heat.GetCombined().GetLeftOut() {
		got[out.GetWalk().GetSurveyName()] = out.GetMismatch()
	}
	if len(got) != 2 || got["Plan"] != "plan" || got["Scale"] != "scale" {
		t.Errorf("left out %v", got)
	}

	walks, err := f.handler.ListWalksOnPlan(t.Context(),
		&surveyv1.ListWalksOnPlanRequest{SurveyId: main.GetSurveyId(), FloorId: main.GetFloorId()})
	if err != nil {
		t.Fatal(err)
	}
	if len(walks.GetWalks()) != 2 || !walks.GetWalks()[0].GetSameScale() || walks.GetWalks()[1].GetSameScale() ||
		walks.GetWalks()[1].GetWalk().GetSurveyName() != "Scale" || walks.GetWalks()[0].GetWalk().GetWalkedAt() == nil {
		t.Errorf("walks on the plan: %v", walks.GetWalks())
	}
}

func TestARefusedCombinationNamesTheWalks(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	main, scale := f.walk(t, "Main", "01", 0, 100, -50), f.walk(t, "Scale", "01", 0, 100, -50)
	empty := f.walk(t, "Empty", "01", 0, -1, 0)
	rescaled := combinedPlan()
	rescaled.ScaleM = 0.1
	if err := f.manager.UpdateFloorPlan(scale.GetSurveyId(), rescaled); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		walks []*surveyv1.WalkChoice
		main  string
		code  connect.Code
		says  []string
	}{
		"another scale": {[]*surveyv1.WalkChoice{main, scale}, "", connect.CodeFailedPrecondition, []string{"Main", "Scale", "scale"}},
		"no readings":   {[]*surveyv1.WalkChoice{main, empty}, "", connect.CodeFailedPrecondition, []string{"Empty", "no readings"}},
		"one walk":      {[]*surveyv1.WalkChoice{main}, "", connect.CodeFailedPrecondition, []string{"two walks"}},
		"unknown main":  {[]*surveyv1.WalkChoice{main, scale}, "x", connect.CodeInvalidArgument, []string{"main walk"}},
	} {
		_, err := f.handler.CreateCombinedMap(t.Context(),
			&surveyv1.CreateCombinedMapRequest{Name: "Map", Walks: test.walks, MainFloorId: test.main})
		if err == nil || wireCode(err) != test.code {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, part := range test.says {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("%s: %q does not say %q", name, err, part)
			}
		}
	}
}

// A map can lose all of its walks after it was saved. It then says so.
func TestAMapWithoutWalksGivesAPlainMessage(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	walks := []*surveyv1.WalkChoice{f.walk(t, "A", "", 0, 100, -50), f.walk(t, "B", "", 0, 100, -50)}
	id := f.combine(t, walks...).GetId()
	for _, walk := range walks {
		if err := f.manager.DeleteSurvey(walk.GetSurveyId()); err != nil {
			t.Fatal(err)
		}
	}
	_, heatErr := f.handler.GetHeatmap(t.Context(), &surveyv1.GetHeatmapRequest{CombinedMapId: id})
	_, coverageErr := f.handler.GetCoverage(t.Context(), &surveyv1.GetCoverageRequest{CombinedMapId: id})
	for _, err := range []error{heatErr, coverageErr} {
		if err == nil || wireCode(err) != connect.CodeFailedPrecondition {
			t.Errorf("a map without walks: %v", err)
		}
	}
	listed, err := f.handler.ListCombinedMaps(t.Context(), &surveyv1.ListCombinedMapsRequest{})
	if err != nil || len(listed.GetMaps()) != 1 || len(listed.GetMaps()[0].GetWalks()) != 0 {
		t.Errorf("listed %v, %v", listed, err)
	}
}

func TestCombinedMapsAreChangedAndDeleted(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	a, b, c := f.walk(t, "A", "01", 0, 100, -50), f.walk(t, "B", "02", 0, 100, -50), f.walk(t, "C", "", 0, 100, -50)
	created := f.combine(t, a, b)
	change := &surveyv1.UpdateCombinedMapRequest{
		Id: created.GetId(), Revision: created.GetRevision(), Name: "South wing",
		Walks: []*surveyv1.WalkChoice{b, c}, MainFloorId: c.GetFloorId(),
	}
	if _, err := f.handler.UpdateCombinedMap(t.Context(), change); err != nil {
		t.Fatal(err)
	}
	if _, err := f.handler.UpdateCombinedMap(t.Context(), change); err == nil || wireCode(err) != connect.CodeAlreadyExists {
		t.Errorf("a change of an outdated map: %v (%v)", err, wireCode(err))
	}
	listed, err := f.handler.ListCombinedMaps(t.Context(), &surveyv1.ListCombinedMapsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	got := listed.GetMaps()[0]
	if got.GetName() != "South wing" || got.GetMainFloorId() != c.GetFloorId() || len(got.GetWalks()) != 2 ||
		got.GetWalks()[0].GetSurveyName() != "B" || got.GetWalks()[0].GetAdapters()[0].GetModel() != "Adapter" {
		t.Errorf("the map is %v", got)
	}
	if _, err = f.handler.DeleteCombinedMap(t.Context(), &surveyv1.DeleteCombinedMapRequest{Id: got.GetId()}); err != nil {
		t.Fatal(err)
	}
	_, err = f.handler.GetHeatmap(t.Context(), &surveyv1.GetHeatmapRequest{CombinedMapId: got.GetId()})
	if err == nil || wireCode(err) != connect.CodeNotFound {
		t.Errorf("the deleted map: %v", err)
	}
}

// A floor walked again is ready to be combined with the first walk of it.
func TestAFloorIsWalkedAgain(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	first := f.walk(t, "First", "01", 0, 100, -50)
	created, err := f.handler.CreateSurvey(t.Context(), &surveyv1.CreateSurveyRequest{Name: "Second", SameFloorAs: first})
	if err != nil {
		t.Fatal(err)
	}
	id := created.GetSurvey().GetId()
	if created.GetSurvey().GetSampleCount() != 0 || !created.GetSurvey().GetHasFloorPlan() {
		t.Errorf("the new survey is %v", created.GetSurvey())
	}
	if _, err = f.handler.StartSurvey(t.Context(), &surveyv1.StartSurveyRequest{Id: id}); err != nil {
		t.Fatal(err)
	}
	if _, err = f.manager.CapturePoint(t.Context(), id, 10, 10); err != nil {
		t.Fatal(err)
	}
	// The floor is left out of the request: the survey's active one is meant.
	walks, err := f.handler.ListWalksOnPlan(t.Context(), &surveyv1.ListWalksOnPlanRequest{SurveyId: id})
	if err != nil {
		t.Fatal(err)
	}
	if got := walks.GetWalks(); len(got) != 2 || got[0].GetWalk().GetSurveyName() != "Second" || !got[1].GetSameScale() {
		t.Errorf("walks on the plan: %v", got)
	}

	bare, err := f.handler.CreateSurvey(t.Context(), &surveyv1.CreateSurveyRequest{Name: "No plan"})
	if err != nil {
		t.Fatal(err)
	}
	svy, err := f.manager.GetSurvey(bare.GetSurvey().GetId())
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.handler.CreateSurvey(t.Context(), &surveyv1.CreateSurveyRequest{
		Name: "Again", SameFloorAs: &surveyv1.WalkChoice{SurveyId: svy.ID, FloorId: svy.ActiveFloorID},
	})
	if err == nil || wireCode(err) != connect.CodeFailedPrecondition {
		t.Errorf("a floor without a plan: %v", err)
	}
}

func TestARequestIsAboutASurveyOrAMap(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	first := f.walk(t, "First", "01", 0, 100, -50)
	made := f.combine(t, first, f.walk(t, "Second", "02", 0, 100, -57))
	_, heatmap := f.handler.GetHeatmap(t.Context(), &surveyv1.GetHeatmapRequest{
		SurveyId: first.GetSurveyId(), CombinedMapId: made.GetId(),
	})
	_, coverage := f.handler.GetCoverage(t.Context(), &surveyv1.GetCoverageRequest{
		SurveyId: first.GetSurveyId(), CombinedMapId: made.GetId(),
	})
	_, report := f.handler.GenerateReport(t.Context(), &surveyv1.GenerateReportRequest{
		SurveyId: first.GetSurveyId(), CombinedMapId: made.GetId(),
	})
	for name, err := range map[string]error{"heatmap": heatmap, "coverage": coverage, "report": report} {
		if err == nil || wireCode(err) != connect.CodeInvalidArgument {
			t.Errorf("%s of both at once: %v", name, err)
		}
	}
}

func TestTheReportOfACombinedMapIsAsked(t *testing.T) {
	t.Parallel()
	f := newCombinedFixture(t)
	made := f.combine(t, f.walk(t, "First", "01", 0, 200, -50), f.walk(t, "Second", "02", 0, 380, -57))
	reply, err := f.handler.GenerateReport(t.Context(), &surveyv1.GenerateReportRequest{CombinedMapId: made.GetId(), Language: "en"})
	if err != nil || !strings.HasPrefix(string(reply.GetPdf()), "%PDF") {
		t.Errorf("no report: %v", err)
	}
	_, err = f.handler.GenerateReport(t.Context(), &surveyv1.GenerateReportRequest{CombinedMapId: "gone", Language: "en"})
	if err == nil || wireCode(err) != connect.CodeNotFound {
		t.Errorf("the report of a map that is gone: %v", err)
	}

	// Its walks have been deleted since: a plain answer, not a failure.
	for _, walk := range made.GetWalks() {
		if err = f.manager.DeleteSurvey(walk.GetSurveyId()); err != nil {
			t.Fatal(err)
		}
	}
	_, err = f.handler.GenerateReport(t.Context(), &surveyv1.GenerateReportRequest{CombinedMapId: made.GetId(), Language: "en"})
	if err == nil || wireCode(err) != connect.CodeFailedPrecondition {
		t.Errorf("the report of a map without walks: %v", err)
	}
}
