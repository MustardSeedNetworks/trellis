// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"

	"google.golang.org/protobuf/proto"
)

// twoFloorSurvey returns a handler over a survey with a strong ground floor and
// a weak upper floor, each carrying its own measurements. The two differ by
// enough that a reply about the wrong floor is visible in the numbers.
func twoFloorSurvey(t *testing.T) (*api.SurveyServiceHandler, *survey.Manager, string, string, string) {
	t.Helper()

	mgr := mustManager(t, t.TempDir(), nil, nil, nil, nil)
	svy, err := mgr.CreateSurvey("Head office", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.StartSurvey(svy.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}

	// CreateSurvey opens with "Floor 1"; the basement is added after it and is
	// the lower storey, which is what makes list order worth asserting.
	ground := svy.Floors[0].ID
	basement, err := mgr.AddFloor(svy.ID, "Basement", -1)
	if err != nil {
		t.Fatalf("AddFloor: %v", err)
	}

	addSample := func(floorID string, x, y, signal, snr int) {
		t.Helper()
		sample := &survey.PassiveSample{
			Networks: []*wifi.ScannedNetwork{{
				SSID: "corp", BSSID: "aa:bb:cc:00:00:01",
				Signal: signal, SNR: snr, Channel: 6, Frequency: 2437,
			}},
		}
		if err := mgr.AddSampleToFloor(svy.ID, floorID, x, y, sample); err != nil {
			t.Fatalf("AddSampleToFloor(%s): %v", floorID, err)
		}
	}
	addSample(ground, 10, 10, -50, 40)
	addSample(ground, 90, 90, -55, 35)
	addSample(basement.ID, 10, 10, -88, 6)
	addSample(basement.ID, 90, 90, -86, 7)
	addSample(basement.ID, 50, 50, -90, 5)

	return api.NewSurveyServiceHandler(mgr), mgr, svy.ID, ground, basement.ID
}

func TestListFloorsOrdersByStoreyAndMarksTheActiveOne(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, ground, basement := twoFloorSurvey(t)

	resp, err := handler.ListFloors(context.Background(),
		&surveyv1.ListFloorsRequest{SurveyId: surveyID})
	if err != nil {
		t.Fatalf("ListFloors: %v", err)
	}

	floors := resp.GetFloors()
	if len(floors) != 2 {
		t.Fatalf("floors = %d, want 2", len(floors))
	}
	// Basement is level -1 and was added second: storey order, not insertion
	// order.
	if floors[0].GetId() != basement {
		t.Errorf("floors[0] = %q, want the basement (level -1) first", floors[0].GetName())
	}
	if floors[0].GetLevel() != -1 {
		t.Errorf("basement level = %d, want -1", floors[0].GetLevel())
	}
	if floors[0].GetSampleCount() != 3 || floors[1].GetSampleCount() != 2 {
		t.Errorf("sample counts = %d and %d, want 3 (basement) and 2 (ground)",
			floors[0].GetSampleCount(), floors[1].GetSampleCount())
	}
	// The survey collects onto Floor 1, which is what an empty ActiveFloorID
	// means. Exactly one floor may say so.
	if floors[0].GetIsActive() {
		t.Error("basement reported active; the survey collects onto Floor 1")
	}
	if !floors[1].GetIsActive() {
		t.Error("no floor reported active, so a picker cannot say which is being walked")
	}
	if floors[1].GetId() != ground {
		t.Errorf("floors[1] = %q, want the ground floor", floors[1].GetId())
	}
	if floors[0].GetHasFloorPlan() {
		t.Error("HasFloorPlan = true for a floor walked without a plan")
	}
}

func TestGetFloorAnswersAboutTheFloorAsked(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, basement := twoFloorSurvey(t)

	resp, err := handler.GetFloor(context.Background(),
		&surveyv1.GetFloorRequest{SurveyId: surveyID, FloorId: basement})
	if err != nil {
		t.Fatalf("GetFloor: %v", err)
	}
	if got := resp.GetFloor(); got.GetName() != "Basement" || got.GetSampleCount() != 3 {
		t.Errorf("floor = %q with %d samples, want Basement with 3",
			got.GetName(), got.GetSampleCount())
	}

	_, err = handler.GetFloor(context.Background(),
		&surveyv1.GetFloorRequest{SurveyId: surveyID, FloorId: "no-such-floor"})
	if wireCode(err) != connect.CodeNotFound {
		t.Errorf("GetFloor(unknown) = %v, want NotFound", wireCode(err))
	}

	_, err = handler.GetFloor(context.Background(),
		&surveyv1.GetFloorRequest{SurveyId: surveyID})
	if wireCode(err) != connect.CodeInvalidArgument {
		t.Errorf("GetFloor(no floor_id) = %v, want InvalidArgument", wireCode(err))
	}
}

// The reason floor_id exists: without it both floors are answered with the
// same picture and the same score.
func TestHeatmapAndCoverageAreScopedToTheNamedFloor(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, ground, basement := twoFloorSurvey(t)
	ctx := context.Background()

	groundMap, err := handler.GetHeatmap(ctx, &surveyv1.GetHeatmapRequest{
		SurveyId: surveyID, FloorId: ground,
	})
	if err != nil {
		t.Fatalf("GetHeatmap(ground): %v", err)
	}
	basementMap, err := handler.GetHeatmap(ctx, &surveyv1.GetHeatmapRequest{
		SurveyId: surveyID, FloorId: basement,
	})
	if err != nil {
		t.Fatalf("GetHeatmap(basement): %v", err)
	}

	if groundMap.GetSampleCount() != 2 || basementMap.GetSampleCount() != 3 {
		t.Errorf("sample counts = %d and %d, want 2 (ground) and 3 (basement)",
			groundMap.GetSampleCount(), basementMap.GetSampleCount())
	}
	if groundMap.GetMin() < -60 {
		t.Errorf("ground floor min = %.1f dBm, want its own (~-55), not the basement's",
			groundMap.GetMin())
	}
	if basementMap.GetMax() > -70 {
		t.Errorf("basement max = %.1f dBm, want its own (~-86)", basementMap.GetMax())
	}

	groundCoverage, err := handler.GetCoverage(ctx, &surveyv1.GetCoverageRequest{
		SurveyId: surveyID, Threshold: proto.Int32(-75), FloorId: ground,
	})
	if err != nil {
		t.Fatalf("GetCoverage(ground): %v", err)
	}
	basementCoverage, err := handler.GetCoverage(ctx, &surveyv1.GetCoverageRequest{
		SurveyId: surveyID, Threshold: proto.Int32(-75), FloorId: basement,
	})
	if err != nil {
		t.Fatalf("GetCoverage(basement): %v", err)
	}

	if groundCoverage.GetCoverageScore() != 100 || groundCoverage.GetDeadZoneCount() != 0 {
		t.Errorf("ground coverage = %.1f%% with %d dead zones, want 100%% and none",
			groundCoverage.GetCoverageScore(), groundCoverage.GetDeadZoneCount())
	}
	if basementCoverage.GetCoverageScore() != 0 || basementCoverage.GetDeadZoneCount() == 0 {
		t.Errorf("basement coverage = %.1f%% with %d dead zones, want 0%% and at least one",
			basementCoverage.GetCoverageScore(), basementCoverage.GetDeadZoneCount())
	}
}

// An unnamed floor is the survey's active one, which is what every
// single-floor caller relies on.
func TestHeatmapWithoutAFloorUsesTheActiveOne(t *testing.T) {
	t.Parallel()

	handler, mgr, surveyID, _, basement := twoFloorSurvey(t)
	ctx := context.Background()

	active, err := handler.GetHeatmap(ctx,
		&surveyv1.GetHeatmapRequest{SurveyId: surveyID})
	if err != nil {
		t.Fatalf("GetHeatmap(no floor): %v", err)
	}
	if active.GetSampleCount() != 2 {
		t.Errorf("sample count = %d, want the active floor's 2", active.GetSampleCount())
	}

	if err := mgr.SetActiveFloor(surveyID, basement); err != nil {
		t.Fatalf("SetActiveFloor: %v", err)
	}
	moved, err := handler.GetHeatmap(ctx,
		&surveyv1.GetHeatmapRequest{SurveyId: surveyID})
	if err != nil {
		t.Fatalf("GetHeatmap after SetActiveFloor: %v", err)
	}
	if moved.GetSampleCount() != 3 {
		t.Errorf("sample count = %d, want the basement's 3 once it is active",
			moved.GetSampleCount())
	}
}

func TestHeatmapAndCoverageRejectAnUnknownFloor(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, _ := twoFloorSurvey(t)
	ctx := context.Background()

	_, err := handler.GetHeatmap(ctx, &surveyv1.GetHeatmapRequest{
		SurveyId: surveyID, FloorId: "no-such-floor",
	})
	if wireCode(err) != connect.CodeNotFound {
		t.Errorf("GetHeatmap(unknown floor) = %v, want NotFound rather than the active floor",
			wireCode(err))
	}

	_, err = handler.GetCoverage(ctx, &surveyv1.GetCoverageRequest{
		SurveyId: surveyID, FloorId: "no-such-floor",
	})
	if wireCode(err) != connect.CodeNotFound {
		t.Errorf("GetCoverage(unknown floor) = %v, want NotFound", wireCode(err))
	}
}

func TestListFloorsRequiresASurvey(t *testing.T) {
	t.Parallel()

	handler := api.NewSurveyServiceHandler(mustManager(t, t.TempDir(), nil, nil, nil, nil))
	ctx := context.Background()

	_, err := handler.ListFloors(ctx, &surveyv1.ListFloorsRequest{})
	if wireCode(err) != connect.CodeInvalidArgument {
		t.Errorf("ListFloors(no survey_id) = %v, want InvalidArgument", wireCode(err))
	}

	_, err = handler.ListFloors(ctx,
		&surveyv1.ListFloorsRequest{SurveyId: "no-such-survey"})
	if wireCode(err) != connect.CodeNotFound {
		t.Errorf("ListFloors(unknown survey) = %v, want NotFound", wireCode(err))
	}
}

// planPNG encodes an image of a given size for use as a floor plan.
func planPNG(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode plan: %v", err)
	}
	return buf.Bytes()
}

func TestSetFloorPlanAndCalibrateIt(t *testing.T) {
	t.Parallel()

	handler, id := walkedSurvey(t, scriptedScanner{})
	floors, err := handler.ListFloors(context.Background(),
		&surveyv1.ListFloorsRequest{SurveyId: id})
	if err != nil {
		t.Fatalf("ListFloors: %v", err)
	}
	floorID := floors.GetFloors()[0].GetId()

	stored, err := handler.SetFloorPlan(context.Background(),
		&surveyv1.SetFloorPlanRequest{
			SurveyId: id, FloorId: floorID, Image: planPNG(t, 800, 600),
		})
	if err != nil {
		t.Fatalf("SetFloorPlan: %v", err)
	}
	floor := stored.GetFloor()
	if !floor.GetHasFloorPlan() || floor.GetPlanWidth() != 800 || floor.GetPlanHeight() != 600 {
		t.Fatalf("floor = %v, want an 800x600 plan", floor)
	}
	// Not calibrated yet, and the reply must say so rather than implying a
	// scale nobody set.
	if floor.GetScaleM() != 0 {
		t.Errorf("scale = %v on an uncalibrated plan, want 0", floor.GetScaleM())
	}

	calibrated, err := handler.CalibrateFloorPlan(context.Background(),
		&surveyv1.CalibrateFloorPlanRequest{
			SurveyId: id, FloorId: floorID,
			X1: 100, Y1: 100, X2: 300, Y2: 100, Metres: 10,
		})
	if err != nil {
		t.Fatalf("CalibrateFloorPlan: %v", err)
	}
	if got := calibrated.GetFloor().GetScaleM(); got != 0.05 {
		t.Errorf("scale = %v m/px, want 0.05 (10 m over 200 px)", got)
	}
}

func TestSetFloorPlanRejectsAFileThatIsNotAnImage(t *testing.T) {
	t.Parallel()

	handler, id := walkedSurvey(t, scriptedScanner{})

	// Stored anyway, it would be served to a browser that renders nothing —
	// a plan that silently is not there. That is the caller's mistake, and the
	// code has to say so rather than reporting a server fault.
	_, err := handler.SetFloorPlan(context.Background(),
		&surveyv1.SetFloorPlanRequest{
			SurveyId: id, Image: []byte("not an image"),
		})
	if wireCode(err) != connect.CodeInvalidArgument {
		t.Fatalf("uploading a non-image = %v (%s), want invalid_argument", err, wireCode(err))
	}
}

func TestCalibratingAFloorWithNoPlan(t *testing.T) {
	t.Parallel()

	handler, id := walkedSurvey(t, scriptedScanner{})

	_, err := handler.CalibrateFloorPlan(context.Background(),
		&surveyv1.CalibrateFloorPlanRequest{
			SurveyId: id, X1: 0, Y1: 0, X2: 100, Y2: 0, Metres: 10,
		})
	if wireCode(err) != connect.CodeFailedPrecondition {
		t.Fatalf("calibrating with no plan = %v (%s), want failed_precondition", err, wireCode(err))
	}
}

func TestCreateFloorAddsAStoreyWithoutSwitchingToIt(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, ground, _ := twoFloorSurvey(t)

	resp, err := handler.CreateFloor(context.Background(),
		&surveyv1.CreateFloorRequest{
			SurveyId: surveyID, Name: "Mezzanine", Level: 2,
		})
	if err != nil {
		t.Fatalf("CreateFloor: %v", err)
	}

	created := resp.GetFloor()
	if created.GetName() != "Mezzanine" || created.GetLevel() != 2 {
		t.Errorf("created floor = %q level %d, want Mezzanine level 2",
			created.GetName(), created.GetLevel())
	}
	if created.GetSampleCount() != 0 || created.GetHasFloorPlan() {
		t.Errorf("new floor carries %d samples and hasPlan=%v, want an empty floor",
			created.GetSampleCount(), created.GetHasFloorPlan())
	}
	// Adding a storey must not move the walk onto it: an operator lays out the
	// floors of a building up front and walks them one at a time.
	if created.GetIsActive() {
		t.Error("created floor is active; creating a floor must not switch the walk onto it")
	}

	listed, err := handler.ListFloors(context.Background(),
		&surveyv1.ListFloorsRequest{SurveyId: surveyID})
	if err != nil {
		t.Fatalf("ListFloors: %v", err)
	}
	floors := listed.GetFloors()
	if len(floors) != 3 {
		t.Fatalf("floors after create = %d, want 3", len(floors))
	}
	// Level 2 sorts last, and the ground floor is still the one being walked.
	if floors[2].GetId() != created.GetId() {
		t.Errorf("floors[2] = %q, want the new level-2 floor last", floors[2].GetName())
	}
	for _, floor := range floors {
		if floor.GetIsActive() && floor.GetId() != ground {
			t.Errorf("active floor = %q, want the ground floor unchanged", floor.GetName())
		}
	}
}

func TestCreateFloorRejectsAnEmptyName(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, _ := twoFloorSurvey(t)

	// AddFloor stores whatever it is given, so an unnamed floor would land in
	// the rail as a blank row nothing can pick out. The refusal is here.
	_, err := handler.CreateFloor(context.Background(),
		&surveyv1.CreateFloorRequest{SurveyId: surveyID, Level: 2})
	if wireCode(err) != connect.CodeInvalidArgument {
		t.Fatalf("CreateFloor with no name = %v, want InvalidArgument", err)
	}
}

func TestCreateFloorOnAnUnknownSurveyIsNotFound(t *testing.T) {
	t.Parallel()

	handler, _, _, _, _ := twoFloorSurvey(t)

	_, err := handler.CreateFloor(context.Background(),
		&surveyv1.CreateFloorRequest{SurveyId: "nope", Name: "Mezzanine"})
	if wireCode(err) != connect.CodeNotFound {
		t.Fatalf("CreateFloor on an unknown survey = %v, want NotFound", err)
	}
}

func TestSetActiveFloorMovesTheWalkAndIsVisibleInTheList(t *testing.T) {
	t.Parallel()

	handler, mgr, surveyID, ground, basement := twoFloorSurvey(t)

	resp, err := handler.SetActiveFloor(context.Background(),
		&surveyv1.SetActiveFloorRequest{
			SurveyId: surveyID, FloorId: basement,
		})
	if err != nil {
		t.Fatalf("SetActiveFloor: %v", err)
	}
	if resp.GetFloor().GetId() != basement || !resp.GetFloor().GetIsActive() {
		t.Errorf("reply floor = %q active=%v, want the basement marked active",
			resp.GetFloor().GetName(), resp.GetFloor().GetIsActive())
	}

	listed, err := handler.ListFloors(context.Background(),
		&surveyv1.ListFloorsRequest{SurveyId: surveyID})
	if err != nil {
		t.Fatalf("ListFloors: %v", err)
	}
	for _, floor := range listed.GetFloors() {
		if floor.GetIsActive() != (floor.GetId() == basement) {
			t.Errorf("floor %q active=%v, want only the basement active",
				floor.GetName(), floor.GetIsActive())
		}
	}

	// A capture must land on the floor that was switched to, which is the whole
	// point of the RPC: the store, not just the reply, has to have moved.
	if err := mgr.AddSample(surveyID, 20, 20, &survey.PassiveSample{}); err != nil {
		t.Fatalf("AddSample after switching floors: %v", err)
	}
	after, err := mgr.GetFloor(surveyID, basement)
	if err != nil {
		t.Fatalf("GetFloor(basement): %v", err)
	}
	if len(after.Samples) != 4 {
		t.Errorf("basement samples = %d, want 4; the capture landed elsewhere", len(after.Samples))
	}
	groundFloor, err := mgr.GetFloor(surveyID, ground)
	if err != nil {
		t.Fatalf("GetFloor(ground): %v", err)
	}
	if len(groundFloor.Samples) != 2 {
		t.Errorf("ground samples = %d, want 2 unchanged", len(groundFloor.Samples))
	}
}

func TestSetActiveFloorOnAnUnknownFloorIsNotFound(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, _ := twoFloorSurvey(t)

	_, err := handler.SetActiveFloor(context.Background(),
		&surveyv1.SetActiveFloorRequest{
			SurveyId: surveyID, FloorId: "nope",
		})
	if wireCode(err) != connect.CodeNotFound {
		t.Fatalf("SetActiveFloor on an unknown floor = %v, want NotFound", err)
	}
}

func TestUpdateFloorRenamesAndRestoreys(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, basement := twoFloorSurvey(t)

	resp, err := handler.UpdateFloor(context.Background(),
		&surveyv1.UpdateFloorRequest{
			SurveyId: surveyID, FloorId: basement, Name: "Lower ground", Level: 0,
			Revision: floorRevision(t, handler, surveyID, basement),
		})
	if err != nil {
		t.Fatalf("UpdateFloor: %v", err)
	}
	got := resp.GetFloor()
	if got.GetName() != "Lower ground" || got.GetLevel() != 0 {
		t.Errorf("renamed floor = %q level %d, want Lower ground level 0",
			got.GetName(), got.GetLevel())
	}
	// A rename touches metadata only: the measurements walked on the floor are
	// still its own.
	if got.GetSampleCount() != 3 {
		t.Errorf("sample count after rename = %d, want 3", got.GetSampleCount())
	}
}

func floorRevision(t *testing.T, h *api.SurveyServiceHandler, surveyID, floorID string) string {
	t.Helper()
	got, err := h.GetFloor(t.Context(), &surveyv1.GetFloorRequest{SurveyId: surveyID, FloorId: floorID})
	if err != nil {
		t.Fatalf("GetFloor: %v", err)
	}
	return got.GetFloor().GetRevision()
}

func TestUpdateFloorSaysWhenAnotherWindowSavedFirst(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, basement := twoFloorSurvey(t)
	read := floorRevision(t, handler, surveyID, basement)
	save := func(name string) error {
		_, err := handler.UpdateFloor(t.Context(), &surveyv1.UpdateFloorRequest{
			SurveyId: surveyID, FloorId: basement, Name: name, Revision: read,
		})
		return err
	}
	if err := save("Lower ground"); err != nil {
		t.Fatal(err)
	}
	err := save("Cellar")
	if wireCode(err) != connect.CodeAlreadyExists || !strings.Contains(err.Error(), "changed in another window") {
		t.Errorf("a save over another window's = %v, want it refused and said so", err)
	}
}

func TestUpdateFloorRejectsAnEmptyName(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, basement := twoFloorSurvey(t)

	_, err := handler.UpdateFloor(context.Background(),
		&surveyv1.UpdateFloorRequest{
			SurveyId: surveyID, FloorId: basement, Name: "   ",
			Revision: floorRevision(t, handler, surveyID, basement),
		})
	if wireCode(err) != connect.CodeInvalidArgument {
		t.Fatalf("UpdateFloor with a blank name = %v, want InvalidArgument", err)
	}
}

func TestUpdateFloorOnAnUnknownFloorIsNotFound(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, _ := twoFloorSurvey(t)

	_, err := handler.UpdateFloor(context.Background(),
		&surveyv1.UpdateFloorRequest{
			SurveyId: surveyID, FloorId: "no-such-floor", Name: "Anywhere", Revision: "any",
		})
	if wireCode(err) != connect.CodeNotFound {
		t.Fatalf("UpdateFloor of an unknown floor = %v, want NotFound", err)
	}
}

func TestDeleteFloorReturnsTheStoreysThatRemain(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, ground, basement := twoFloorSurvey(t)

	resp, err := handler.DeleteFloor(context.Background(),
		&surveyv1.DeleteFloorRequest{
			SurveyId: surveyID, FloorId: basement,
		})
	if err != nil {
		t.Fatalf("DeleteFloor: %v", err)
	}
	// The reply is what the rail redraws from, so it has to describe the
	// survey after the delete rather than acknowledge the request.
	floors := resp.GetFloors()
	if len(floors) != 1 || floors[0].GetId() != ground {
		t.Fatalf("floors after delete = %d, want only the ground floor", len(floors))
	}
	if !floors[0].GetIsActive() {
		t.Error("the surviving floor is not active; a survey collects onto a floor")
	}

	// And the deleted floor's measurements went with it.
	coverage, err := handler.ListSamples(context.Background(),
		&surveyv1.ListSamplesRequest{SurveyId: surveyID})
	if err != nil {
		t.Fatalf("ListSamples: %v", err)
	}
	if got := len(coverage.GetSamples()); got != 2 {
		t.Errorf("samples after deleting the basement = %d, want the ground floor's 2", got)
	}
}

func TestDeleteFloorMovesTheWalkWhenItDeletesTheWalkedFloor(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, ground, basement := twoFloorSurvey(t)

	if _, err := handler.SetActiveFloor(context.Background(),
		&surveyv1.SetActiveFloorRequest{
			SurveyId: surveyID, FloorId: basement,
		}); err != nil {
		t.Fatalf("SetActiveFloor: %v", err)
	}

	resp, err := handler.DeleteFloor(context.Background(),
		&surveyv1.DeleteFloorRequest{
			SurveyId: surveyID, FloorId: basement,
		})
	if err != nil {
		t.Fatalf("DeleteFloor: %v", err)
	}
	floors := resp.GetFloors()
	if len(floors) != 1 || floors[0].GetId() != ground || !floors[0].GetIsActive() {
		t.Errorf("after deleting the walked floor the walk did not move to the survivor: %+v", floors)
	}
}

func TestDeleteFloorRefusesTheLastStorey(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, ground, basement := twoFloorSurvey(t)

	if _, err := handler.DeleteFloor(context.Background(),
		&surveyv1.DeleteFloorRequest{
			SurveyId: surveyID, FloorId: basement,
		}); err != nil {
		t.Fatalf("DeleteFloor basement: %v", err)
	}

	// A survey collects onto a floor, so the refusal is a true statement about
	// the survey's state rather than a fault in the request.
	_, err := handler.DeleteFloor(context.Background(),
		&surveyv1.DeleteFloorRequest{
			SurveyId: surveyID, FloorId: ground,
		})
	if wireCode(err) != connect.CodeFailedPrecondition {
		t.Fatalf("DeleteFloor of the last floor = %v (%v), want FailedPrecondition",
			err, wireCode(err))
	}
}

func TestDeleteFloorOnAnUnknownFloorIsNotFound(t *testing.T) {
	t.Parallel()

	handler, _, surveyID, _, _ := twoFloorSurvey(t)

	_, err := handler.DeleteFloor(context.Background(),
		&surveyv1.DeleteFloorRequest{
			SurveyId: surveyID, FloorId: "no-such-floor",
		})
	if wireCode(err) != connect.CodeNotFound {
		t.Fatalf("DeleteFloor of an unknown floor = %v, want NotFound", err)
	}
}
