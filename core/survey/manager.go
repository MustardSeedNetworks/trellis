package survey

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// Scanner performs a passive Wi-Fi scan, returning every network currently
// visible to the capture interface. internal/capture implements this against
// the OS Wi-Fi stack; it corresponds to Seed's *wifi.Scanner. The OS-specific
// code stays there — core only ever sees this interface.
type Scanner interface {
	Scan(ctx context.Context) (wifi.Sweep, error)
}

// ConnectionMonitor reports the survey interface's current Wi-Fi association,
// feeding active-survey samples (SSID/BSSID/RSSI). internal/capture implements
// this; it corresponds to Seed's *wifi.Manager.
type ConnectionMonitor interface {
	ConnectionInfo(ctx context.Context) (ssid, bssid string, rssiDBm int, err error)
}

// ThroughputMeter runs an iperf3-style throughput test and returns the
// download/upload/latency/jitter/loss measurement a throughput-survey sample
// needs. Trellis's diagnostics subsystem implements this; it corresponds to
// Seed's *iperf.Manager.
type ThroughputMeter interface {
	// iface is the survey's own adapter. It is passed rather than fixed at
	// construction because it belongs to the survey: on a host with ethernet as
	// well as Wi-Fi, a test that let the kernel route would go out the wire and
	// report a number with nothing to do with the radio.
	Measure(ctx context.Context, iface, server string, durationSec int) (ThroughputSample, error)
}

// Manager manages Wi-Fi site surveys.
type Manager struct {
	mu sync.RWMutex
	// scanMu serialises access to the one radio; see Manager.scan.
	scanMu          sync.Mutex
	surveys         map[string]*Survey // key is survey ID
	storagePath     string
	db              *sql.DB
	scanner         Scanner
	connMonitor     ConnectionMonitor
	throughputMeter ThroughputMeter
	anomalyDetector AnomalyDetector

	// captures holds the running continuous-capture loop for each survey that
	// has one, guarded by mu like the survey map itself.
	captures map[string]*continuousCapture
	// rescanning are the surveys with a point that is being scanned again,
	// guarded by mu.
	rescanning map[string]bool
	// waitingForScan are the surveys with a point that waits because the system
	// answered from memory, guarded by mu.
	waitingForScan map[string]bool
	// runHold, when set, is taken for each walk's whole life: an in-place
	// update waits while any is held, and a walk cannot start while an update
	// holds it. Guarded by mu.
	runHold func() (release func(), err error)
	// reasonOf, when set, names why a measurement of a kind failed, for a client
	// that words it itself. Guarded by mu.
	reasonOf func(kind Type, err error) string
	// testCaptureGap shortens the loop's cadence for the package's own tests.
	testCaptureGap time.Duration
}

// NewManager creates a new survey manager. Each capability is optional (nil
// disables it) so callers can wire up only what the survey type in use needs.
func NewManager(
	storagePath string,
	scanner Scanner,
	connMonitor ConnectionMonitor,
	throughputMeter ThroughputMeter,
	anomalyDetector AnomalyDetector,
) (*Manager, error) {
	if err := os.MkdirAll(storagePath, 0o750); err != nil {
		return nil, fmt.Errorf("create survey storage dir: %w", err)
	}
	db, err := openDB(filepath.Join(storagePath, DatabaseName))
	if err != nil {
		return nil, err
	}
	return &Manager{
		surveys:         make(map[string]*Survey),
		rescanning:      make(map[string]bool),
		waitingForScan:  make(map[string]bool),
		storagePath:     storagePath,
		db:              db,
		scanner:         scanner,
		connMonitor:     connMonitor,
		throughputMeter: throughputMeter,
		anomalyDetector: anomalyDetector,
	}, nil
}

// SetRunHold makes every walk hold hold for as long as its capture loop runs.
// The daemon passes the update run lock, so an update never replaces the
// binary mid-walk.
func (m *Manager) SetRunHold(hold func() (release func(), err error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runHold = hold
}

// Close releases the survey database.
func (m *Manager) Close() error {
	// Before the database: a capture loop mid-sweep will try to store its point
	// when the scan returns, and a closed store underneath it is a write to a
	// closed database rather than a walk that ended.
	m.stopEveryCapture()

	if m.db == nil {
		return nil
	}
	return m.db.Close()
}

// Ping reports whether the survey database still answers, for the daemon's
// readiness probe.
func (m *Manager) Ping(ctx context.Context) error {
	return m.db.PingContext(ctx)
}

// CreateSurvey creates a new survey with a default floor.
func (m *Manager) CreateSurvey(name, description, iface string, surveyType Type) (*Survey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.createSurvey(name, description, iface, surveyType, &Floor{Name: "Floor 1", Level: 1})
}

// CreateSurveyOfFloor creates a survey to walk a floor again: its floor has the
// name, level, plan and scale of the given one and no readings, so the two
// walks can be combined.
func (m *Manager) CreateSurveyOfFloor(
	name, description, iface string, surveyType Type, surveyID, floorID string,
) (*Survey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	given, _, err := m.walksOf([]CombinedWalk{{SurveyID: surveyID, FloorID: floorID}})
	if err != nil {
		return nil, err
	}
	floor := given[0].Floor
	if floor.FloorPlan == nil {
		return nil, ErrNoFloorPlan
	}
	plan := *floor.FloorPlan
	return m.createSurvey(name, description, iface, surveyType, &Floor{Name: floor.Name, Level: floor.Level, FloorPlan: &plan})
}

// createSurvey stores a new survey with one floor. The caller holds m.mu.
func (m *Manager) createSurvey(name, description, iface string, surveyType Type, first *Floor) (*Survey, error) {
	now := time.Now()
	first.ID = uuid.New().String()
	first.Samples = make([]*SamplePoint, 0)
	first.CreatedAt, first.UpdatedAt = now, now

	survey := &Survey{
		ID:            uuid.New().String(),
		Name:          name,
		Description:   description,
		SurveyType:    surveyType,
		Status:        StatusCreated,
		CreatedAt:     now,
		UpdatedAt:     now,
		Interface:     iface,
		Floors:        []*Floor{first},
		ActiveFloorID: first.ID,
	}

	m.surveys[survey.ID] = survey

	// Persist to disk
	if err := m.persistSurvey(survey); err != nil {
		return nil, fmt.Errorf("failed to save survey: %w", err)
	}

	return survey, nil
}

// GetSurvey retrieves a survey by ID.
func (m *Manager) GetSurvey(id string) (*Survey, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	survey, exists := m.surveys[id]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}

	return survey.snapshot(), nil
}

// ListSurveys returns all surveys.
func (m *Manager) ListSurveys() []*Survey {
	m.mu.RLock()
	defer m.mu.RUnlock()

	surveys := make([]*Survey, 0, len(m.surveys))
	for _, survey := range m.surveys {
		surveys = append(surveys, survey.snapshot())
	}
	// Newest first, in the same order on every call. Map order is random per
	// iteration: the Surveys table, which polls every two seconds during a
	// walk, reshuffled its rows on every poll, and Coverage and Reports, which
	// open on the first survey listed, opened on a different one each visit.
	slices.SortFunc(surveys, func(a, b *Survey) int {
		if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	return surveys
}

// DeleteSurvey deletes a survey.
func (m *Manager) DeleteSurvey(id string) error {
	// Outside the lock, and first: the loop's own sweeps take m.mu to store a
	// point, so stopping it while holding the lock would deadlock on the sweep
	// in flight. A start that slips in between the two is harmless — AddSample
	// refuses a survey that is no longer walking, and the loop ends itself on
	// that.
	m.StopContinuousCapture(id)

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.surveys[id]; !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}

	if err := m.deleteSurveyRow(id); err != nil {
		return err
	}

	delete(m.surveys, id)

	return nil
}

// StartSurvey starts a survey.
func (m *Manager) StartSurvey(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	survey, exists := m.surveys[id]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}

	if survey.Status == StatusInProgress {
		return fmt.Errorf("%w: %s", ErrAlreadyInProgress, id)
	}

	survey.Status = StatusInProgress
	survey.UpdatedAt = time.Now()

	return m.persistStatus(survey)
}

// PauseSurvey pauses a survey.
func (m *Manager) PauseSurvey(id string) error {
	// Outside the lock, and first: the loop's own sweeps take m.mu to store a
	// point, so stopping it while holding the lock would deadlock on the sweep
	// in flight. A start that slips in between the two is harmless — AddSample
	// refuses a survey that is no longer walking, and the loop ends itself on
	// that.
	m.StopContinuousCapture(id)

	m.mu.Lock()
	defer m.mu.Unlock()

	survey, exists := m.surveys[id]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}

	survey.Status = StatusPaused
	survey.UpdatedAt = time.Now()

	return m.persistStatus(survey)
}

// CompleteSurvey completes a survey.
func (m *Manager) CompleteSurvey(id string) error {
	// Outside the lock, and first: the loop's own sweeps take m.mu to store a
	// point, so stopping it while holding the lock would deadlock on the sweep
	// in flight. A start that slips in between the two is harmless — AddSample
	// refuses a survey that is no longer walking, and the loop ends itself on
	// that.
	m.StopContinuousCapture(id)

	m.mu.Lock()
	defer m.mu.Unlock()

	survey, exists := m.surveys[id]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}

	survey.Status = StatusCompleted
	survey.UpdatedAt = time.Now()

	return m.persistStatus(survey)
}

// ImportedDataUpdate carries the slices a caller wants to replace on a survey.
// Each field is optional; nil means "leave as-is". An empty (non-nil) slice
// clears the corresponding field, which is the right behaviour when an
// importer wants to fully replace the existing list.
//
// FloorID names the floor the placements sit on. It is required whenever a
// placement slice is set: a placement is a pixel on one floor's plan.
type ImportedDataUpdate struct {
	FloorID          string
	APLocations      []APLocation
	ClientLocations  []ClientLocation
	PassFailCriteria []PassFailCriterion
}

// UpdateImportedData replaces a survey's imported data (#727): the placements
// on one floor and the survey's pass/fail criteria.
func (m *Manager) UpdateImportedData(id string, update ImportedDataUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	survey, exists := m.surveys[id]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}

	now := time.Now()
	if update.APLocations != nil || update.ClientLocations != nil {
		floor := survey.GetFloorByID(update.FloorID)
		if floor == nil {
			return fmt.Errorf("%w: %q", ErrFloorNotFound, update.FloorID)
		}
		if update.APLocations != nil {
			floor.APLocations = update.APLocations
		}
		if update.ClientLocations != nil {
			floor.ClientLocations = update.ClientLocations
		}
		floor.UpdatedAt = now
	}
	if update.PassFailCriteria != nil {
		survey.PassFailCriteria = update.PassFailCriteria
	}
	survey.UpdatedAt = now

	return m.persistSurvey(survey)
}

// newSamplePoint stamps a measurement and puts its payload into the shape the
// readers expect. A passive scan arrives in whatever order the radio reported
// it, so aggregating here is what makes Networks[0] the AP serving this point
// for everything downstream.
func newSamplePoint(x, y int, sampleData any) *SamplePoint {
	if ps, ok := sampleData.(*PassiveSample); ok {
		ps.CalculateAggregations()
	}
	return &SamplePoint{
		X:          x,
		Y:          y,
		Timestamp:  time.Now(),
		SampleData: sampleData,
	}
}

// AddSample adds a measurement sample to the active floor of a survey, from a
// receiver nobody recorded.
func (m *Manager) AddSample(id string, x, y int, sampleData any) error {
	return m.addReading(id, x, y, sampleData, nil)
}

// addReading is AddSample with the receiver the measurement was taken with. A
// receiver the backend said nothing about is kept as not recorded: as a
// receiver of its own it would make two unknown adapters look like one.
func (m *Manager) addReading(id string, x, y int, sampleData any, receiver *wifi.Receiver) error {
	return m.addPoint(id, newSamplePoint(x, y, sampleData), receiver)
}

// addSweep stores what a pass over the airspace heard at (x, y), and what it
// proves, as one point.
func (m *Manager) addSweep(id string, x, y int, sweep *wifi.Sweep) (*PassiveSample, error) {
	sample := passiveSample(sweep.Networks)
	point := newSamplePoint(x, y, sample)
	point.Proven = sweep.Proven
	return sample, m.addPoint(id, point, &sweep.Receiver)
}

func (m *Manager) addPoint(id string, point *SamplePoint, receiver *wifi.Receiver) error {
	if receiver != nil && *receiver != (wifi.Receiver{}) {
		point.Receiver = receiver
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.appendSamples(id, []*SamplePoint{point})
}

// appendSamples stores points on the active floor of a survey being walked,
// in one transaction. The in-memory floor gains them only once the write
// commits, so a failed write leaves memory and the store agreeing.
//
// THE CALLER MUST HOLD m.mu, on the same terms as persistSurvey.
func (m *Manager) appendSamples(id string, samples []*SamplePoint) error {
	survey, exists := m.surveys[id]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, id)
	}
	if survey.Status != StatusInProgress {
		return fmt.Errorf("%w: %s is %s", ErrNotWalking, id, survey.Status)
	}
	floor := survey.GetActiveFloor()
	if floor == nil {
		return fmt.Errorf("%w: %s", ErrNoActiveFloor, id)
	}

	now := time.Now()
	if err := m.appendPoints(survey.ID, floor.ID, now, samples); err != nil {
		return err
	}
	floor.Samples = append(floor.Samples, samples...)
	floor.UpdatedAt = now
	survey.UpdatedAt = now
	return nil
}

// SetReasons sets how a measurement that failed is named: in a stored point, and in
// the status of a walk. Unset, both carry the error's own text.
func (m *Manager) SetReasons(reasonOf func(kind Type, err error) string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reasonOf = reasonOf
}

// reason names err, which ended or interrupted a measurement of kind.
func (m *Manager) reason(kind Type, err error) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.reasonOf == nil {
		return err.Error()
	}
	return m.reasonOf(kind, err)
}

// AddFailedSample records that a measurement was attempted at (x, y) and
// produced no reading.
//
// The point carries no SampleData, so every layer and every analysis leaves it
// out: extractSamples drops a point with no value of the metric it is asked
// for, which is what an attempt is for all of them. What it gives the operator
// is the distinction the map could not otherwise make — a gap because nobody
// walked there, or a gap because the measurement failed.
func (m *Manager) AddFailedSample(surveyID string, x, y int, kind, reason string) error {
	sample := newSamplePoint(x, y, nil)
	sample.Failed = &Attempt{Kind: kind, Reason: reason}

	m.mu.Lock()
	defer m.mu.Unlock()
	return m.appendSamples(surveyID, []*SamplePoint{sample})
}

// AddSampleToFloor adds a measurement sample to a specific floor.
func (m *Manager) AddSampleToFloor(surveyID, floorID string, x, y int, sampleData any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	survey, exists := m.surveys[surveyID]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, surveyID)
	}

	if survey.Status != StatusInProgress {
		return fmt.Errorf("%w: %s is %s", ErrNotWalking, surveyID, survey.Status)
	}

	floor := survey.GetFloorByID(floorID)
	if floor == nil {
		return fmt.Errorf("%w: %s", ErrFloorNotFound, floorID)
	}

	sample := newSamplePoint(x, y, sampleData)

	floor.Samples = append(floor.Samples, sample)
	floor.UpdatedAt = time.Now()
	survey.UpdatedAt = time.Now()

	return m.persistSurvey(survey)
}
