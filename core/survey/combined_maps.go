package survey

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrCombinedMapNotFound is returned when no combined map has the given ID.
	ErrCombinedMapNotFound = errors.New("combined map not found")
	// ErrCombinedMapNameEmpty is returned for a combined map without a name.
	ErrCombinedMapNameEmpty = errors.New("combined map name is required")
)

// CombinedWalk names a walk that a combined map uses.
type CombinedWalk struct {
	SurveyID string
	FloorID  string
	// Main marks the walk whose adapter decides wherever it went. If no walk is
	// marked, the adapter with the most points does.
	Main bool
}

// CombinedMap is a stored choice of walks of one floor. The readings stay with
// their surveys.
type CombinedMap struct {
	ID        string
	Name      string
	Walks     []CombinedWalk
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Revision identifies what UpdateCombinedMap would replace.
func (c *CombinedMap) Revision() string { return revisionOf(c.Name, c.Walks) }

// LeftOutWalk is a walk its map cannot use any more, because its floor plan was
// replaced or given another scale since.
type LeftOutWalk struct {
	Walk Walk
	// Reason is ErrDifferentPlans or ErrDifferentScales.
	Reason error
}

// CombinedMaps returns every combined map, by name.
func (m *Manager) CombinedMaps() ([]*CombinedMap, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.loadCombinedMaps("")
}

// CombinedMap returns one combined map.
func (m *Manager) CombinedMap(id string) (*CombinedMap, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.loadCombinedMap(id)
}

// CreateCombinedMap stores a map of walks, which must be of one floor plan in
// one scale.
func (m *Manager) CreateCombinedMap(name string, walks []CombinedWalk) (*CombinedMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	return m.saveCombinedMap(&CombinedMap{
		ID: uuid.New().String(), Name: name, Walks: walks, CreatedAt: now, UpdatedAt: now,
	})
}

// UpdateCombinedMap replaces a map's name and walks. revision is the map's
// [CombinedMap.Revision] as the caller read it; ErrStaleEdit means it has
// changed.
func (m *Manager) UpdateCombinedMap(id, revision, name string, walks []CombinedWalk) (*CombinedMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	stored, err := m.loadCombinedMap(id)
	if err != nil {
		return nil, err
	}
	if stored.Revision() != revision {
		return nil, fmt.Errorf("combined map %s: %w", id, ErrStaleEdit)
	}
	stored.Name, stored.Walks, stored.UpdatedAt = name, walks, time.Now()
	return m.saveCombinedMap(stored)
}

// DeleteCombinedMap removes a combined map. Its walks stay.
func (m *Manager) DeleteCombinedMap(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	result, err := m.db.ExecContext(context.Background(), `DELETE FROM combined_maps WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete combined map: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: %s", ErrCombinedMapNotFound, id)
	}
	return nil
}

// openedMap is a stored map with its walks put together, all from one moment.
type openedMap struct {
	stored  *CombinedMap
	floor   *CombinedFloor
	walks   []Walk
	leftOut []LeftOutWalk
}

// OpenCombinedMap puts the walks of a stored map together. A walk whose plan is not
// the one that most of them share is left out and returned beside the map.
func (m *Manager) OpenCombinedMap(id string) (*CombinedFloor, []LeftOutWalk, error) {
	opened, err := m.openCombinedMap(id)
	if err != nil {
		return nil, nil, err
	}
	return opened.floor, opened.leftOut, nil
}

func (m *Manager) openCombinedMap(id string) (*openedMap, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	stored, err := m.loadCombinedMap(id)
	if err != nil {
		return nil, err
	}
	walks, mainFloor, err := m.walksOf(stored.Walks)
	if err != nil {
		return nil, err
	}

	opened := &openedMap{stored: stored, walks: walks}
	plan := sharedPlan(walks, mainFloor)
	var fit []Walk
	for _, walk := range walks {
		if reason := samePlan(plan, walk.Floor.FloorPlan); reason != nil {
			opened.leftOut = append(opened.leftOut, LeftOutWalk{Walk: walk, Reason: reason})
			continue
		}
		fit = append(fit, walk)
	}
	opened.floor, err = Combine(fit, mainFloor)
	if err != nil {
		return nil, err
	}
	return opened, nil
}

// sharedPlan is the plan that most of the walks are on: when one floor's plan is
// replaced, that walk leaves the map and not all the others, even if it is the
// main one. Among equals the main walk's plan counts.
func sharedPlan(walks []Walk, mainFloor string) *FloorPlan {
	var shared *FloorPlan
	most := 0
	for _, walk := range walks {
		on := 0
		for _, other := range walks {
			if samePlan(walk.Floor.FloorPlan, other.Floor.FloorPlan) == nil {
				on++
			}
		}
		if on > most || (on == most && walk.Floor.ID == mainFloor) {
			shared, most = walk.Floor.FloorPlan, on
		}
	}
	return shared
}

// WalksOnPlan returns the walks that hold readings on the same plan image as
// the given floor, that floor's own first and then the newest first. One with
// another scale is among them: it can be combined once its scale is corrected.
func (m *Manager) WalksOnPlan(surveyID, floorID string) ([]Walk, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	given, _, err := m.walksOf([]CombinedWalk{{SurveyID: surveyID, FloorID: floorID}})
	if err != nil {
		return nil, err
	}
	plan := given[0].Floor.FloorPlan
	if plan == nil {
		return nil, ErrNoFloorPlan
	}
	var walks []Walk
	for _, survey := range m.surveys {
		for _, floor := range survey.snapshot().Floors {
			if errors.Is(samePlan(plan, floor.FloorPlan), ErrDifferentPlans) || len(measuredPoints(floor.Samples)) == 0 {
				continue
			}
			walks = append(walks, Walk{SurveyID: survey.ID, Name: survey.Name, Floor: floor})
		}
	}
	slices.SortFunc(walks, func(a, b Walk) int {
		if own := cmp.Compare(boolToInt(b.Floor.ID == floorID), boolToInt(a.Floor.ID == floorID)); own != 0 {
			return own
		}
		return cmp.Or(b.Floor.CreatedAt.Compare(a.Floor.CreatedAt), cmp.Compare(a.Floor.ID, b.Floor.ID))
	})
	return walks, nil
}

// walksOf finds the floors that chosen names, and which of them is the main
// one's. The caller holds m.mu.
func (m *Manager) walksOf(chosen []CombinedWalk) (walks []Walk, mainFloor string, err error) {
	for _, choice := range chosen {
		survey, ok := m.surveys[choice.SurveyID]
		if !ok {
			return nil, "", fmt.Errorf("%w: %s", ErrSurveyNotFound, choice.SurveyID)
		}
		floor := survey.snapshot().GetFloorByID(choice.FloorID)
		if floor == nil {
			return nil, "", fmt.Errorf("%w: %s", ErrFloorNotFound, choice.FloorID)
		}
		walks = append(walks, Walk{SurveyID: survey.ID, Name: survey.Name, Floor: floor})
		if choice.Main {
			mainFloor = floor.ID
		}
	}
	return walks, mainFloor, nil
}

// saveCombinedMap checks a map and writes it. The caller holds m.mu.
func (m *Manager) saveCombinedMap(c *CombinedMap) (*CombinedMap, error) {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return nil, ErrCombinedMapNameEmpty
	}
	var chosen []CombinedWalk
	for _, walk := range c.Walks {
		if !slices.ContainsFunc(chosen, func(o CombinedWalk) bool { return o.FloorID == walk.FloorID }) {
			chosen = append(chosen, walk)
		}
	}
	c.Walks = chosen
	if len(c.Walks) < minCombinedWalks {
		return nil, ErrNothingToCombine
	}
	walks, mainFloor, err := m.walksOf(c.Walks)
	if err != nil {
		return nil, err
	}
	for _, walk := range walks {
		if len(measuredPoints(walk.Floor.Samples)) == 0 {
			return nil, &EmptyWalkError{Name: walk.Name}
		}
	}
	if _, err = Combine(walks, mainFloor); err != nil {
		return nil, err
	}

	ctx := context.Background()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin combined map write: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO combined_maps (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name = excluded.name, updated_at = excluded.updated_at`,
		c.ID, c.Name, c.CreatedAt.UTC().Format(rfc3339Nano), c.UpdatedAt.UTC().Format(rfc3339Nano)); err != nil {
		return nil, fmt.Errorf("write combined map: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM combined_map_walks WHERE map_id = ?`, c.ID); err != nil {
		return nil, fmt.Errorf("clear combined map walks: %w", err)
	}
	for i, walk := range c.Walks {
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO combined_map_walks (map_id, floor_id, survey_id, position, is_main) VALUES (?, ?, ?, ?, ?)`,
			c.ID, walk.FloorID, walk.SurveyID, i, boolToInt(walk.Main)); err != nil {
			return nil, fmt.Errorf("write combined map walk: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit combined map write: %w", err)
	}
	return c, nil
}

func (m *Manager) loadCombinedMap(id string) (*CombinedMap, error) {
	maps, err := m.loadCombinedMaps(id)
	if err != nil {
		return nil, err
	}
	if id == "" || len(maps) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrCombinedMapNotFound, id)
	}
	return maps[0], nil
}

// loadCombinedMaps reads the map with the given ID, or all of them if it is
// empty. The caller holds m.mu.
func (m *Manager) loadCombinedMaps(id string) ([]*CombinedMap, error) {
	rows, err := m.db.QueryContext(context.Background(), `
		SELECT c.id, c.name, c.created_at, c.updated_at, w.survey_id, w.floor_id, w.is_main
		FROM combined_maps c LEFT JOIN combined_map_walks w ON w.map_id = c.id
		WHERE ?1 = '' OR c.id = ?1
		ORDER BY c.name, c.id, w.position`, id)
	if err != nil {
		return nil, fmt.Errorf("list combined maps: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var maps []*CombinedMap
	for rows.Next() {
		var c CombinedMap
		var created, updated string
		var surveyID, floorID sql.NullString
		var isMain sql.NullBool
		if err = rows.Scan(&c.ID, &c.Name, &created, &updated, &surveyID, &floorID, &isMain); err != nil {
			return nil, fmt.Errorf("scan combined map: %w", err)
		}
		if len(maps) == 0 || maps[len(maps)-1].ID != c.ID {
			c.CreatedAt, _ = time.Parse(rfc3339Nano, created)
			c.UpdatedAt, _ = time.Parse(rfc3339Nano, updated)
			maps = append(maps, &c)
		}
		if floorID.Valid {
			last := maps[len(maps)-1]
			last.Walks = append(last.Walks, CombinedWalk{
				SurveyID: surveyID.String, FloorID: floorID.String, Main: isMain.Bool,
			})
		}
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate combined maps: %w", err)
	}
	return maps, nil
}
