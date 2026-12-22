// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// buildAMP synthesizes a minimal but valid AirMapper (.amp) archive: a JSON
// `.serial` metadata file plus a real PNG floor plan of the given size. This is
// what a user's exported AirMapper survey looks like on disk (a zip), so the
// import path is exercised end-to-end, not mocked.
func buildAMP(t *testing.T, w, h int, scalePpf float64, limits []survey.InsitesLimit) []byte {
	t.Helper()

	// Real PNG so image.DecodeConfig recovers the true dimensions.
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{255, 255, 255, 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}

	serial := survey.SerialMetadata{
		FileName:          "floorplan.png",
		FloorPlanScalePpf: scalePpf, // pixels per foot → drives Calibration.ScaleM
		Propagation:       15,
		PropagationUnit:   "feet",
		// Zero on purpose: this fixture carries no .SurveyResult member, so it
		// exercises the plan-only import path. Measurement import is covered
		// against the real corpus in import_corpus_test.go — a synthetic
		// fixture cannot validate a format read without its schema, because it
		// would only ever encode what the parser already believes.
		SurveyPointCount: 0,
		InsitesLimits:    limits,
	}
	serialJSON, err := json.Marshal(serial)
	if err != nil {
		t.Fatalf("marshal serial: %v", err)
	}

	var ampBuf bytes.Buffer
	zw := zip.NewWriter(&ampBuf)
	writeEntry := func(name string, data []byte) {
		f, wErr := zw.Create(name)
		if wErr != nil {
			t.Fatalf("zip create %s: %v", name, wErr)
		}
		if _, wErr := f.Write(data); wErr != nil {
			t.Fatalf("zip write %s: %v", name, wErr)
		}
	}
	writeEntry("survey.serial", serialJSON)
	writeEntry("floorplan.png", pngBuf.Bytes())
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return ampBuf.Bytes()
}

// TestImportAirMapperRoundTrip proves the full import→store→reopen flow: a real
// .amp archive is imported into a survey (floor plan dimensions recovered from
// the PNG, calibration from the .serial), persisted to disk, and reloaded by a
// fresh Manager with everything intact. The imported survey is then usable by
// the heatmap engine (its dimensions come from the recovered floor plan).
func TestImportAirMapperRoundTrip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	// Import needs no live capture — all seams are nil.
	mgr := mustManager(t, dir, nil, nil, nil, nil)

	const (
		w, h     = 1600, 1200
		scalePpf = 20.0 // 20 px/ft → 0.3048/20 m/px
	)
	amp := buildAMP(t, w, h, scalePpf, []survey.InsitesLimit{
		{Option: "rssi", Name: "Signal", Limit: -70, Suffix: "dBm", Enabled: true, Mode: "passive"},
	})

	svy, err := mgr.ImportAirMapper("Head office", amp)
	if err != nil {
		t.Fatalf("ImportAirMapper: %v", err)
	}

	// --- Survey shape from the import --------------------------------------
	if svy.Name != "Head office" {
		t.Errorf("Name = %q, want Head office", svy.Name)
	}
	floor := svy.GetActiveFloor()
	if floor == nil || floor.FloorPlan == nil {
		t.Fatal("imported survey has no active floor plan")
	}
	if floor.FloorPlan.Width != w || floor.FloorPlan.Height != h {
		t.Errorf("floor plan dims = %dx%d, want %dx%d (recovered from PNG)",
			floor.FloorPlan.Width, floor.FloorPlan.Height, w, h)
	}
	// 1/20 px per foot × 0.3048 m/ft = 0.01524 m/px.
	if got, want := floor.FloorPlan.ScaleM, 0.3048/scalePpf; abs(got-want) > 1e-9 {
		t.Errorf("ScaleM = %.6f, want %.6f (from FloorPlanScalePpf)", got, want)
	}
	if floor.FloorPlan.ImageData == "" {
		t.Error("floor plan image data URL not populated")
	}
	if len(svy.PassFailCriteria) != 1 || svy.PassFailCriteria[0].Option != "rssi" {
		t.Errorf("pass/fail criteria not imported: %+v", svy.PassFailCriteria)
	}
	if len(svy.PassFailCriteria) == 1 && !svy.PassFailCriteria[0].Imported {
		t.Error("imported criterion should be marked Imported")
	}

	// --- Persistence round-trip: a fresh Manager reloads it ----------------
	reopened := mustManager(t, dir, nil, nil, nil, nil)
	if err := reopened.LoadSurveys(); err != nil {
		t.Fatalf("LoadSurveys: %v", err)
	}
	got, err := reopened.GetSurvey(svy.ID)
	if err != nil {
		t.Fatalf("reopened GetSurvey(%s): %v", svy.ID, err)
	}
	if got.Name != "Head office" {
		t.Errorf("reopened Name = %q, want Head office", got.Name)
	}
	rf := got.GetActiveFloor()
	if rf == nil || rf.FloorPlan == nil || rf.FloorPlan.Width != w || rf.FloorPlan.Height != h {
		t.Errorf("reopened floor plan not intact: %+v", rf)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// An import writes its points a batch per transaction. Across batch
// boundaries every point must still land, in walk order, on a survey whose
// closing status reached the store.
func TestImportAirMapperSpanningBatchesReloadsEveryPoint(t *testing.T) {
	const points = 2_500 // three batches, the last one partial
	dir := t.TempDir()
	mgr := mustManager(t, dir, nil, nil, nil, nil)
	svy, err := mgr.ImportAirMapper("batches", benchAMP(t, points))
	if err != nil {
		t.Fatalf("ImportAirMapper: %v", err)
	}

	reopened := mustManager(t, dir, nil, nil, nil, nil)
	if err := reopened.LoadSurveys(); err != nil {
		t.Fatalf("LoadSurveys: %v", err)
	}
	got, err := reopened.GetSurvey(svy.ID)
	if err != nil {
		t.Fatalf("reopened GetSurvey(%s): %v", svy.ID, err)
	}
	if got.Status != survey.StatusCompleted {
		t.Errorf("reopened status = %s, want %s", got.Status, survey.StatusCompleted)
	}
	want, gotPoints := svy.GetActiveFloor().Samples, got.GetActiveFloor().Samples
	if len(gotPoints) != points || len(want) != points {
		t.Fatalf("points: imported %d, reloaded %d, want %d", len(want), len(gotPoints), points)
	}
	for i := range gotPoints {
		if gotPoints[i].X != want[i].X || gotPoints[i].Y != want[i].Y {
			t.Fatalf("point %d reloaded at (%d,%d), imported at (%d,%d)",
				i, gotPoints[i].X, gotPoints[i].Y, want[i].X, want[i].Y)
		}
		ps, ok := gotPoints[i].SampleData.(*survey.PassiveSample)
		if !ok || len(ps.Networks) != benchHeardPerP {
			t.Fatalf("point %d reloaded with %T, want %d networks", i, gotPoints[i].SampleData, benchHeardPerP)
		}
	}
}
