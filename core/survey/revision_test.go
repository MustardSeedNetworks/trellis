// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"errors"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// Two windows open on one floor: the second to save must not undo the first.
func TestUpdateFloorRefusesAnEditOfWhatHasChanged(t *testing.T) {
	mgr := mustManager(t, t.TempDir(), nil, nil, nil, nil)
	s, err := mgr.CreateSurvey("Office", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	floorID, read := s.Floors[0].ID, s.Floors[0].Revision()
	if err = mgr.UpdateFloor(s.ID, floorID, read, "Ground", 0); err != nil {
		t.Fatal(err)
	}

	if err = mgr.UpdateFloor(s.ID, floorID, read, "Lobby", 0); !errors.Is(err, survey.ErrStaleEdit) {
		t.Fatalf("a save over another window's = %v, want ErrStaleEdit", err)
	}
	floor, err := mgr.GetFloor(s.ID, floorID)
	if err != nil {
		t.Fatal(err)
	}
	if floor.Name != "Ground" {
		t.Errorf("name = %q, want the first save kept", floor.Name)
	}
	if err = mgr.UpdateFloor(s.ID, floorID, floor.Revision(), "Lobby", 0); err != nil {
		t.Errorf("the same change made on the current values: %v", err)
	}
}

// A walk stores readings the whole time, and each one touches the floor.
func TestARenameDuringAWalkIsNotStale(t *testing.T) {
	mgr, id := throughputSurvey(t, &scriptedMeter{sample: survey.ThroughputSample{DownloadMbps: 1}})
	s, err := mgr.GetSurvey(id)
	if err != nil {
		t.Fatal(err)
	}
	floorID, read := s.Floors[0].ID, s.Floors[0].Revision()
	if _, err = mgr.MeasureThroughput(t.Context(), id, 10, 10); err != nil {
		t.Fatal(err)
	}
	if err = mgr.UpdateFloor(id, floorID, read, "Ground", 0); err != nil {
		t.Errorf("rename after a reading: %v", err)
	}
}

func TestUpdateAPPlacementRefusesAnEditOfWhatHasChanged(t *testing.T) {
	mgr := mustManager(t, t.TempDir(), nil, nil, nil, nil)
	s, err := mgr.CreateSurvey("Office", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	floorID := s.Floors[0].ID
	if err = mgr.SetFloorPlan(s.ID, floorID, planPNG(t, 200, 100)); err != nil {
		t.Fatal(err)
	}
	place := func(x int) survey.APLocation {
		t.Helper()
		ap, addErr := mgr.AddAPPlacement(s.ID, floorID, survey.APPlacementEdit{X: x, Y: 5})
		if addErr != nil {
			t.Fatal(addErr)
		}
		return ap
	}
	first, second := place(10), place(20)
	power := 20.0
	if _, err = mgr.UpdateAPPlacement(s.ID, floorID, first.ID, first.Revision(),
		survey.APPlacementEdit{X: 10, Y: 5, TxPowerDBm: &power}); err != nil {
		t.Fatal(err)
	}

	// The other window drags the AP, still holding it without that power.
	if _, err = mgr.UpdateAPPlacement(s.ID, floorID, first.ID, first.Revision(),
		survey.APPlacementEdit{X: 90, Y: 5}); !errors.Is(err, survey.ErrStaleEdit) {
		t.Errorf("a move over another window's power = %v, want ErrStaleEdit", err)
	}
	if _, err = mgr.UpdateAPPlacement(s.ID, floorID, second.ID, second.Revision(),
		survey.APPlacementEdit{X: 30, Y: 5}); err != nil {
		t.Errorf("an edit of another placement: %v", err)
	}
}
