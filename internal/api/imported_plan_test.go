// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
)

// importedPlan is a survey imported from an AirMapper archive, and the plan in it.
func importedPlan(t *testing.T) (*api.SurveyServiceHandler, *survey.Manager, string, []byte) {
	t.Helper()
	archive := buildAMP(t, 80, 60, 20)
	parsed, err := survey.ParseAirMapperFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	manager := mustManager(t, t.TempDir(), nil, nil, nil, nil)
	handler := api.NewSurveyServiceHandler(manager)
	imported, err := handler.ImportAirMapper(context.Background(), &surveyv1.ImportAirMapperRequest{Name: "Imported", AmpData: archive})
	if err != nil {
		t.Fatal(err)
	}
	return handler, manager, imported.GetSurvey().GetId(), parsed.FloorPlan
}

func TestAnImportedPlanIsTheOneInTheFile(t *testing.T) {
	t.Parallel()
	handler, _, id, plan := importedPlan(t)
	got, err := handler.GetFloorPlanImage(context.Background(), &surveyv1.GetFloorPlanImageRequest{SurveyId: id})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.GetImage(), plan) || got.GetWidth() != 80 || got.GetHeight() != 60 {
		t.Errorf("got %d bytes of %dx%d, want the %d of the file, 80x60", len(got.GetImage()), got.GetWidth(), got.GetHeight(), len(plan))
	}
}

func TestAPlanImportedAndUploadedIsOnePlan(t *testing.T) {
	t.Parallel()
	handler, manager, imported, plan := importedPlan(t)
	walked, err := manager.CreateSurvey("Walked", "", "", survey.TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err = manager.SetFloorPlan(walked.ID, walked.Floors[0].ID, plan); err != nil {
		t.Fatal(err)
	}
	if err = manager.StartSurvey(walked.ID); err != nil {
		t.Fatal(err)
	}
	if err = manager.AddSample(walked.ID, 10, 10, &survey.PassiveSample{Networks: []*wifi.ScannedNetwork{{
		SSID: "corp", BSSID: westAP, Signal: -50, Channel: 1, Frequency: 2412,
	}}}); err != nil {
		t.Fatal(err)
	}
	got, err := handler.ListWalksOnPlan(context.Background(), &surveyv1.ListWalksOnPlanRequest{SurveyId: imported})
	if err != nil {
		t.Fatal(err)
	}
	if walks := got.GetWalks(); len(walks) != 1 || walks[0].GetWalk().GetSurveyId() != walked.ID {
		t.Errorf("walks on the imported plan = %v, want the one on the uploaded plan", walks)
	}
}

// Earlier versions stored the plan of an import as a data URL.
func TestAPlanOfAnEarlierImportSaysWhatToDo(t *testing.T) {
	t.Parallel()
	handler, manager, id, plan := importedPlan(t)
	old := &survey.FloorPlan{ImageData: "data:image/png;base64," + base64.StdEncoding.EncodeToString(plan), Width: 80, Height: 60, ScaleM: 0.05}
	if err := manager.UpdateFloorPlan(id, old); err != nil {
		t.Fatal(err)
	}
	request := &surveyv1.GetFloorPlanImageRequest{SurveyId: id}
	_, err := handler.GetFloorPlanImage(context.Background(), request)
	checkRefusal(t, err, "floor_plan_outdated", nil)

	uploaded, err := handler.SetFloorPlan(context.Background(), &surveyv1.SetFloorPlanRequest{SurveyId: id, Image: plan})
	if err != nil {
		t.Fatal(err)
	}
	got, err := handler.GetFloorPlanImage(context.Background(), request)
	if err != nil || !bytes.Equal(got.GetImage(), plan) || uploaded.GetFloor().GetScaleM() != 0.05 {
		t.Errorf("after the upload that the hint names: %d bytes, scale %v, %v", len(got.GetImage()), uploaded.GetFloor().GetScaleM(), err)
	}
}
