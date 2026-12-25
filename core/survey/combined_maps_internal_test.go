package survey

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// storedWalks is a manager holding count surveys that each walked one floor of
// the same plan, and the walks of a combined map of all of them, the first one
// being the main.
func storedWalks(t *testing.T, count int) (*Manager, []CombinedWalk) {
	t.Helper()
	embedded, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "trellis.db")
	db, err := openWith(path, embedded, newUpgradeCopier(path))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mgr := &Manager{db: db, surveys: map[string]*Survey{}}
	var walks []CombinedWalk
	for i := range count {
		walk, createErr := mgr.CreateSurvey("Walk "+string(rune('A'+i)), "", "", TypePassive)
		if createErr != nil {
			t.Fatal(createErr)
		}
		if err = mgr.UpdateFloorPlan(walk.ID, &FloorPlan{ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.05}); err != nil {
			t.Fatal(err)
		}
		if err = mgr.StartSurvey(walk.ID); err != nil {
			t.Fatal(err)
		}
		for x := range 5 {
			sample := passiveSample([]wifi.ScannedNetwork{{BSSID: "aa:bb:cc:00:00:01", Signal: -50 - i}})
			if err = mgr.addReading(walk.ID, x*20, 50, sample, unit("", "scan")); err != nil {
				t.Fatal(err)
			}
		}
		walks = append(walks, CombinedWalk{SurveyID: walk.ID, FloorID: walk.ActiveFloorID, Main: i == 0})
	}
	return mgr, walks
}

func storedMap(t *testing.T, mgr *Manager, walks []CombinedWalk) *CombinedMap {
	t.Helper()
	c, err := mgr.CreateCombinedMap(" North wing ", walks)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// usesWalks checks which walks the stored map has, by their place in all.
func usesWalks(t *testing.T, mgr *Manager, id string, all []CombinedWalk, want ...int) {
	t.Helper()
	c, err := mgr.CombinedMap(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Walks) != len(want) {
		t.Fatalf("the map has %d walks, want %d", len(c.Walks), len(want))
	}
	for i, n := range want {
		if c.Walks[i] != all[n] {
			t.Errorf("walk %d is %+v, want %+v", i, c.Walks[i], all[n])
		}
	}
}

// Every edit of a survey rewrites its floors. The maps that use them must not
// notice.
func TestEditingASurveyKeepsItInItsMaps(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 2)
	id := storedMap(t, mgr, walks).ID

	first := walks[0]
	floor, err := mgr.GetFloor(first.SurveyID, first.FloorID)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.UpdateFloor(first.SurveyID, first.FloorID, floor.Revision(), "Renamed", 2); err != nil {
		t.Fatal(err)
	}
	if _, err = mgr.AddAPPlacement(first.SurveyID, first.FloorID, APPlacementEdit{X: 1, Y: 1}); err != nil {
		t.Fatal(err)
	}
	usesWalks(t, mgr, id, walks, 0, 1)
}

func TestDeletedWalksLeaveTheirMaps(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 3)
	id := storedMap(t, mgr, walks).ID

	if _, err := mgr.AddFloor(walks[1].SurveyID, "Another", 2); err != nil {
		t.Fatal(err)
	}
	if err := mgr.DeleteFloor(walks[1].SurveyID, walks[1].FloorID); err != nil {
		t.Fatal(err)
	}
	usesWalks(t, mgr, id, walks, 0, 2)
	if err := mgr.DeleteSurvey(walks[0].SurveyID); err != nil {
		t.Fatal(err)
	}
	usesWalks(t, mgr, id, walks, 2)
	combined, _, err := mgr.OpenCombinedMap(id)
	if err != nil || len(combined.Adapters) != 1 {
		t.Errorf("the map does not open with the walk it has left: %v", err)
	}
	if err = mgr.DeleteSurvey(walks[2].SurveyID); err != nil {
		t.Fatal(err)
	}
	if _, _, err = mgr.OpenCombinedMap(id); !errors.Is(err, ErrNothingToCombine) {
		t.Errorf("a map without walks: %v", err)
	}
}

func TestDeletingAMapKeepsItsWalks(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 2)
	id := storedMap(t, mgr, walks).ID
	if err := mgr.DeleteCombinedMap(id); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.CombinedMap(id); !errors.Is(err, ErrCombinedMapNotFound) {
		t.Errorf("the deleted map: %v", err)
	}
	if err := mgr.DeleteCombinedMap(id); !errors.Is(err, ErrCombinedMapNotFound) {
		t.Errorf("deleting it twice: %v", err)
	}
	reopened := &Manager{db: mgr.db, surveys: map[string]*Survey{}}
	if err := reopened.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	for _, walk := range walks {
		if floor, err := reopened.GetFloor(walk.SurveyID, walk.FloorID); err != nil || len(floor.Samples) != 5 {
			t.Errorf("walk %s lost readings: %v", walk.SurveyID, err)
		}
	}
}

func TestAMapSaysWhichWalkNoLongerFits(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		walks    int
		replaced int
		plan     FloorPlan
		want     error
		leftOut  int
	}{
		"another image":        {2, 1, FloorPlan{ImageData: "new", Width: 400, Height: 100, ScaleM: 0.05}, ErrDifferentPlans, 1},
		"another scale":        {2, 1, FloorPlan{ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.1}, ErrDifferentScales, 1},
		"the main one's image": {2, 0, FloorPlan{ImageData: "new", Width: 400, Height: 100, ScaleM: 0.05}, ErrDifferentPlans, 1},
		"the main one's image, which two others keep": {
			3, 0, FloorPlan{ImageData: "new", Width: 400, Height: 100, ScaleM: 0.05}, ErrDifferentPlans, 0,
		},
	} {
		mgr, walks := storedWalks(t, test.walks)
		id := storedMap(t, mgr, walks).ID
		if err := mgr.UpdateFloorPlan(walks[test.replaced].SurveyID, &test.plan); err != nil {
			t.Fatal(err)
		}
		combined, leftOut, err := mgr.OpenCombinedMap(id)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(leftOut) != 1 || !errors.Is(leftOut[0].Reason, test.want) || leftOut[0].Walk.Floor.ID != walks[test.leftOut].FloorID {
			t.Errorf("%s: left out %+v", name, leftOut)
		}
		if len(combined.Adapters) != test.walks-1 {
			t.Errorf("%s: %d adapters on the map, want %d", name, len(combined.Adapters), test.walks-1)
		}
	}
}

func TestCombinedMapsThatAreRefused(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 3)
	if err := mgr.UpdateFloorPlan(walks[2].SurveyID, &FloorPlan{ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.1}); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		name  string
		walks []CombinedWalk
		want  error
	}{
		"no name":        {" ", walks[:2], ErrCombinedMapNameEmpty},
		"one walk twice": {"Map", []CombinedWalk{walks[0], walks[0]}, ErrNothingToCombine},
		"another scale":  {"Map", walks, ErrDifferentScales},
		"no such survey": {"Map", []CombinedWalk{walks[0], {SurveyID: "x", FloorID: "y"}}, ErrSurveyNotFound},
		"no such floor":  {"Map", []CombinedWalk{walks[0], {SurveyID: walks[1].SurveyID, FloorID: "y"}}, ErrFloorNotFound},
	} {
		if _, err := mgr.CreateCombinedMap(test.name, test.walks); !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
	}
	empty, err := mgr.CreateSurvey("Not walked yet", "", "", TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.UpdateFloorPlan(empty.ID, &FloorPlan{ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.05}); err != nil {
		t.Fatal(err)
	}
	_, err = mgr.CreateCombinedMap("Map", append(walks[:2:2], CombinedWalk{SurveyID: empty.ID, FloorID: empty.ActiveFloorID}))
	var named *EmptyWalkError
	if !errors.As(err, &named) || named.Name != "Not walked yet" {
		t.Errorf("a walk without readings: %v", err)
	}
	if maps, listErr := mgr.CombinedMaps(); listErr != nil || len(maps) != 0 {
		t.Errorf("%d refused maps were stored, %v", len(maps), listErr)
	}
}

func TestAStaleEditOfAMapIsRefused(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 3)
	c := storedMap(t, mgr, walks)
	seen := c.Revision()
	changed, err := mgr.UpdateCombinedMap(c.ID, seen, "South wing", walks[1:])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = mgr.UpdateCombinedMap(c.ID, seen, "East wing", walks); !errors.Is(err, ErrStaleEdit) {
		t.Errorf("an edit of what is gone: %v", err)
	}
	stored, err := mgr.CombinedMap(c.ID)
	if err != nil || stored.Name != "South wing" || stored.Revision() != changed.Revision() {
		t.Errorf("stored %+v, %v", stored, err)
	}
	usesWalks(t, mgr, c.ID, walks, 1, 2)
}

func TestWhichWalksCanBeCombined(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 4)
	for i, plan := range map[int]*FloorPlan{
		1: {ImageData: "other", Width: 400, Height: 100, ScaleM: 0.05},
		2: {ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.1},
	} {
		if err := mgr.UpdateFloorPlan(walks[i].SurveyID, plan); err != nil {
			t.Fatal(err)
		}
	}
	found, err := mgr.WalksOnPlan(walks[0].SurveyID, walks[0].FloorID)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, walk := range found {
		names = append(names, walk.Name)
	}
	if len(names) != 3 || names[0] != "Walk A" || names[1] != "Walk D" || names[2] != "Walk C" {
		t.Errorf("walks on the plan: %q, want A, then D and C", names)
	}
}

// Going back to a Trellis without combined maps and forward again loses the
// maps and nothing else.
func TestTheSchemaGoesBackFromCombinedMaps(t *testing.T) {
	t.Parallel()
	const beforeCombinedMaps = 8
	mgr, walks := storedWalks(t, 2)
	storedMap(t, mgr, walks)
	embedded, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, mgr.db, embedded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.DownTo(t.Context(), beforeCombinedMaps); err != nil {
		t.Fatalf("go back: %v", err)
	}
	var left int
	if err = mgr.db.QueryRowContext(t.Context(), `
		SELECT (SELECT count(*) FROM sqlite_schema WHERE name LIKE '%combined_map%')
			+ (SELECT count(*) FROM pragma_foreign_key_check)`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d traces of combined maps, or broken references, are left", left)
	}
	if _, err = provider.Up(t.Context()); err != nil {
		t.Fatalf("go forward again: %v", err)
	}
	reopened := &Manager{db: mgr.db, surveys: map[string]*Survey{}}
	if err = reopened.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	for _, walk := range walks {
		if floor, floorErr := reopened.GetFloor(walk.SurveyID, walk.FloorID); floorErr != nil || len(floor.Samples) != 5 {
			t.Errorf("walk %s lost readings: %v", walk.SurveyID, floorErr)
		}
	}
	storedMap(t, reopened, walks)
}

func TestAMapWhoseWalksLostTheirReadings(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 2)
	id := storedMap(t, mgr, walks).ID
	for _, walk := range walks {
		mgr.surveys[walk.SurveyID].GetActiveFloor().Samples = nil
	}
	if _, _, err := mgr.OpenCombinedMap(id); !errors.Is(err, ErrNoReadings) {
		t.Errorf("a map without a reading: %v", err)
	}
	if _, err := mgr.GenerateCombinedReport(id, DefaultReportOptions()); !errors.Is(err, ErrNoReadings) {
		t.Errorf("the report of a map without a reading: %v", err)
	}
}
