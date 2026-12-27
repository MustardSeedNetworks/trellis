// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// countingScanner answers every scan with a distinguishable airspace, so a test
// can tell which sweep a stored point came from rather than only counting them.
type countingScanner struct {
	scans atomic.Int32
}

func (s *countingScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	n := s.scans.Add(1)
	// Associated, like a survey laptop joined to the network it is walking:
	// that is what lets an active measurement name the AP its link ran over.
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{
			SSID: "lab", BSSID: "aa:bb:cc:00:00:01", Signal: -40 - int(n),
			Channel: 36, Frequency: 5180, Associated: true,
		},
	}}, nil
}

// waitForSamples blocks until the survey holds at least want points, so a test
// asserts on the loop's output rather than on a sleep long enough to hope for it.
func waitForSamples(t *testing.T, mgr *survey.Manager, id string, want int) []*survey.SamplePoint {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for {
		s, err := mgr.GetSurvey(id)
		if err != nil {
			t.Fatalf("GetSurvey: %v", err)
		}
		if points := s.GetAllSamples(); len(points) >= want {
			return points
		}
		if time.Now().After(deadline) {
			s, _ := mgr.GetSurvey(id)
			t.Fatalf("only %d samples after 5s, want %d", len(s.GetAllSamples()), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// walkingSurvey is startedSurvey with the loop's cadence shortened. The
// shipping gap leaves the radio reachable between sweeps; a test asserting on
// the loop's output should not have to sleep out a real one.
func walkingSurvey(t *testing.T, scanner survey.Scanner) (*survey.Manager, string) {
	t.Helper()
	mgr, id := startedSurvey(t, scanner)
	mgr.SetCaptureGap(10 * time.Millisecond)
	return mgr, id
}

func TestContinuousCaptureRecordsRepeatedlyAtOnePosition(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	if err := mgr.StartContinuousCapture(id, 120, 240); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })

	points := waitForSamples(t, mgr, id, 3)
	for _, p := range points {
		if p.X != 120 || p.Y != 240 {
			t.Fatalf("point at (%d,%d), want the capture position (120,240)", p.X, p.Y)
		}
	}
	// Each point is its own sweep. A loop that stored one scan repeatedly would
	// produce the same count and a heatmap with nothing in it.
	first := points[0].SampleData.(*survey.PassiveSample).Networks[0].Signal
	second := points[1].SampleData.(*survey.PassiveSample).Networks[0].Signal
	if first == second {
		t.Errorf("consecutive points both read %d dBm; the loop is not rescanning", first)
	}
	// Timestamps must advance too — the interpolation T-B3 adds reads them.
	if !points[1].Timestamp.After(points[0].Timestamp) {
		t.Errorf("timestamps %s then %s do not advance", points[0].Timestamp, points[1].Timestamp)
	}
}

func TestContinuousCaptureFollowsTheOperator(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	if err := mgr.StartContinuousCapture(id, 10, 10); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })
	waitForSamples(t, mgr, id, 1)

	// Starting again is how the operator says "I am here now". A second loop
	// would double the radio's load and interleave two positions.
	if err := mgr.StartContinuousCapture(id, 700, 400); err != nil {
		t.Fatalf("relocate: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		points := waitForSamples(t, mgr, id, 2)
		last := points[len(points)-1]
		if last.X == 700 && last.Y == 400 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("last point still at (%d,%d) after moving to (700,400)", last.X, last.Y)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestContinuousCaptureStopsWhenTheSurveyDoes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		end  func(*survey.Manager, string) error
	}{
		{"paused", (*survey.Manager).PauseSurvey},
		{"completed", (*survey.Manager).CompleteSurvey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mgr, id := walkingSurvey(t, &countingScanner{})
			if err := mgr.StartContinuousCapture(id, 50, 50); err != nil {
				t.Fatalf("StartContinuousCapture: %v", err)
			}
			waitForSamples(t, mgr, id, 1)

			if err := tc.end(mgr, id); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}

			// A loop that outlived the survey would keep the radio busy for a
			// walk nobody is on, and AddSample would reject every sample it
			// took — quietly, in a goroutine nothing reads.
			s, err := mgr.GetSurvey(id)
			if err != nil {
				t.Fatalf("GetSurvey: %v", err)
			}
			settled := len(s.GetAllSamples())
			time.Sleep(200 * time.Millisecond)
			s, _ = mgr.GetSurvey(id)
			if got := len(s.GetAllSamples()); got != settled {
				t.Errorf("samples grew from %d to %d after %s", settled, got, tc.name)
			}
			if mgr.CapturingAt(id) != nil {
				t.Errorf("capture still reported as running after %s", tc.name)
			}
		})
	}
}

func TestContinuousCaptureRefusedWhenTheSurveyIsNotWalking(t *testing.T) {
	t.Parallel()

	mgr := mustManager(t, t.TempDir(), &countingScanner{}, nil, nil, nil)
	s, err := mgr.CreateSurvey("idle", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}

	// Created but never started. Sampling into it would produce points on a
	// survey the operator has not begun.
	if err := mgr.StartContinuousCapture(s.ID, 1, 1); err == nil {
		t.Fatal("StartContinuousCapture on an unstarted survey: want an error, got nil")
	}
	if err := mgr.StartContinuousCapture("no-such-survey", 1, 1); !errors.Is(err, survey.ErrSurveyNotFound) {
		t.Fatalf("unknown survey = %v, want ErrSurveyNotFound", err)
	}
}

func TestContinuousCaptureNeedsARadio(t *testing.T) {
	t.Parallel()

	mgr, id := startedSurvey(t, nil)
	if err := mgr.StartContinuousCapture(id, 1, 1); !errors.Is(err, survey.ErrNoScanner) {
		t.Fatalf("without a scanner = %v, want ErrNoScanner", err)
	}
}

func TestCloseStopsEveryCapture(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	if err := mgr.StartContinuousCapture(id, 5, 5); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	waitForSamples(t, mgr, id, 1)

	// Close is what daemon shutdown calls. A loop still running past it holds
	// the radio and writes into a closed database.
	if err := mgr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if mgr.CapturingAt(id) != nil {
		t.Error("capture still running after Close")
	}
}

// TestContinuousCaptureCanBeRestartedAfterItStopsItself pins the registration a
// self-exit has to undo. A loop that ended because the survey stopped accepting
// samples used to stay in the manager's map: CapturingAt then reported a
// position for a dead goroutine, and the next start moved that corpse instead of
// beginning a walk.
func TestContinuousCaptureCanBeRestartedAfterItStopsItself(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	if err := mgr.StartContinuousCapture(id, 10, 10); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	waitForSamples(t, mgr, id, 1)

	if err := mgr.PauseSurvey(id); err != nil {
		t.Fatalf("PauseSurvey: %v", err)
	}
	if err := mgr.StartSurvey(id); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}

	s, _ := mgr.GetSurvey(id)
	before := len(s.GetAllSamples())
	if err := mgr.StartContinuousCapture(id, 20, 20); err != nil {
		t.Fatalf("restart: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })
	waitForSamples(t, mgr, id, before+1)
}

// TestContinuousCaptureStopsOnAnUnrecoverableRadio covers the failure that does
// not heal: a laptop outside its entitled bundle, or a host with no adapter.
// Warning about it once a second forever is not a walk, and a walk that stops
// with no reason on screen is worse than one that says why.
func TestContinuousCaptureStopsOnAnUnrecoverableRadio(t *testing.T) {
	t.Parallel()

	scanner := &failingScanner{err: errors.New("capture: no Wi-Fi interface")}
	mgr, id := walkingSurvey(t, scanner)
	mgr.SetReasons(func(kind survey.Type, err error) survey.Reason {
		return survey.Reason{Code: string(kind) + ": " + err.Error()}
	})
	if err := mgr.StartContinuousCapture(id, 1, 1); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })

	deadline := time.Now().Add(5 * time.Second)
	for {
		status := mgr.CapturingAt(id)
		if status != nil && !status.Running {
			if status.LastError.Code == "" {
				t.Fatal("capture stopped with no reason recorded")
			}
			if !strings.HasPrefix(status.LastError.Code, "passive: ") || !strings.Contains(status.LastError.Code, "no Wi-Fi interface") {
				t.Errorf("LastError = %q, want the scan's failure as SetReasons names it", status.LastError.Code)
			}
			// Bounded, not infinite: the point of stopping is to stop.
			if got := scanner.calls.Load(); got > 5 {
				t.Errorf("radio was asked %d times before giving up", got)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("capture still running after 5s and %d failed sweeps", scanner.calls.Load())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestContinuousCaptureSurvivesOneBadSweep is the other half: a sweep that fails
// once is an adapter that was busy, and ending a building walk on it would lose
// everything after the first hiccup.
func TestContinuousCaptureSurvivesOneBadSweep(t *testing.T) {
	t.Parallel()

	scanner := &failingScanner{err: errors.New("scan busy"), failFirst: 2}
	mgr, id := walkingSurvey(t, scanner)
	if err := mgr.StartContinuousCapture(id, 1, 1); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })

	waitForSamples(t, mgr, id, 2)
	if status := mgr.CapturingAt(id); status == nil || !status.Running {
		t.Fatalf("capture = %+v, want it still running after a transient failure", status)
	}
}

// TestContinuousCaptureWaitsOutAnAdapterThatComesBack is a USB adapter pulled
// and replugged mid-walk (D-TRL-34). Once a walk has measured, the radio has
// proved it works here, so its failing is an interruption the walk reports and
// waits out rather than a reason to end the survey: three sweeps is six
// seconds, far shorter than a replug.
func TestContinuousCaptureWaitsOutAnAdapterThatComesBack(t *testing.T) {
	t.Parallel()

	scanner := &droppingScanner{measureFirst: 2}
	mgr, id := walkingSurvey(t, scanner)
	if err := mgr.StartContinuousCapture(id, 1, 1); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })

	deadline := time.Now().Add(5 * time.Second)
	// Two measured sweeps, then more failures than the three that end a walk
	// which never measured. The adapter stays away until the test plugs it
	// back in, so the status read here cannot race its return.
	for scanner.calls.Load() < 7 {
		if time.Now().After(deadline) {
			t.Fatalf("only %d sweeps after 5s", scanner.calls.Load())
		}
		time.Sleep(5 * time.Millisecond)
	}
	status := mgr.CapturingAt(id)
	if status == nil || !status.Running {
		t.Fatalf("capture = %+v, want it still running while the adapter is away", status)
	}
	if !strings.Contains(status.Interruption.Code, "no Wi-Fi interface") {
		t.Errorf("Interruption = %q, want the radio's own message", status.Interruption.Code)
	}

	scanner.back.Store(true)
	// The loop stores a sweep's sample before it clears the interruption, so
	// wait for the status, not the sample count.
	deadline = time.Now().Add(5 * time.Second)
	for {
		status = mgr.CapturingAt(id)
		if status == nil || !status.Running {
			t.Fatalf("capture = %+v, want it running after the adapter came back", status)
		}
		if status.Interruption.Code == "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("capture = %+v after 5s, want the interruption cleared", status)
		}
		time.Sleep(5 * time.Millisecond)
	}
	waitForSamples(t, mgr, id, 3)
}

// droppingScanner measures measureFirst sweeps, then fails with the error
// the capture backend gives for a missing adapter until back is set.
type droppingScanner struct {
	measureFirst int32
	calls        atomic.Int32
	back         atomic.Bool
}

func (s *droppingScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	n := s.calls.Add(1)
	if n > s.measureFirst && !s.back.Load() {
		return wifi.Sweep{}, errors.New("capture: no Wi-Fi interface")
	}
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{SSID: "lab", BSSID: "aa:bb:cc:00:00:01", Signal: -40 - int(n), Channel: 36, Frequency: 5180},
	}}, nil
}

// TestAWalkThatCannotStoreSaysSo: the radio works and the database refuses. The walk
// goes on, does not blame the radio, and stores the refused sweep once it can, even
// if the radio only repeats it.
func TestAWalkThatCannotStoreSaysSo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	scanner := &repeatingScanner{}
	mgr := mustManager(t, dir, scanner, nil, nil, nil)
	mgr.SetCaptureGap(10 * time.Millisecond)
	s, err := mgr.CreateSurvey("live", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.StartSurvey(s.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	conn, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "surveys.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	exec := func(statement string) {
		t.Helper()
		if _, err := conn.ExecContext(t.Context(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	if err := mgr.StartContinuousCapture(s.ID, 1, 1); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(s.ID) })
	waitForSamples(t, mgr, s.ID, 1)
	exec(`CREATE TRIGGER refuse BEFORE INSERT ON survey_points BEGIN SELECT RAISE(ABORT, 'refused'); END`)
	scanner.sweep.Store(1)

	deadline := time.Now().Add(5 * time.Second)
	for seen := 0; seen < 10; time.Sleep(5 * time.Millisecond) {
		status := mgr.CapturingAt(s.ID)
		switch {
		case time.Now().After(deadline):
			t.Fatalf("status %+v after 5s, want an interruption that lasts", status)
		case status.NotStored && status.Running && strings.Contains(status.Interruption.Code, "refused"):
			seen++
		case seen > 0:
			t.Fatalf("status %+v, want the walk to go on saying that it cannot store", status)
		}
	}
	exec(`DROP TRIGGER refuse`)
	waitForSamples(t, mgr, s.ID, 2)
	for status := mgr.CapturingAt(s.ID); status.NotStored; status = mgr.CapturingAt(s.ID) {
		if time.Now().After(deadline) {
			t.Fatalf("status %+v, want the interruption over", status)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// repeatingScanner answers with the same airspace until sweep changes, as a system
// does that scans less often than it is asked.
type repeatingScanner struct{ sweep atomic.Int32 }

func (s *repeatingScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{SSID: "lab", BSSID: "aa:bb:cc:00:00:01", Signal: -40 - int(s.sweep.Load()), Channel: 36, Frequency: 5180},
	}}, ctx.Err()
}

// failingScanner fails its first failFirst sweeps, or every sweep when
// failFirst is zero.
type failingScanner struct {
	err       error
	failFirst int32
	calls     atomic.Int32
}

func (s *failingScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	n := s.calls.Add(1)
	if s.failFirst == 0 || n <= s.failFirst {
		return wifi.Sweep{}, s.err
	}
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{SSID: "lab", BSSID: "aa:bb:cc:00:00:01", Signal: -40 - int(n), Channel: 36, Frequency: 5180},
	}}, nil
}

// TestContinuousCaptureStoresOnlyFreshSweeps is the defect a real two-minute
// walk on a Mac exposed: 94 stored points holding two distinct readings, 52 of
// them consecutively identical.
//
// CoreWLAN sweeps the air about every fourteen seconds and answers anything
// asked in between from its cache, in a tenth of a second. A loop that stores
// whatever it is handed therefore manufactures confidence — a heatmap
// interpolated over ninety points that were nine measurements.
func TestContinuousCaptureStoresOnlyFreshSweeps(t *testing.T) {
	t.Parallel()

	scanner := &cachingScanner{}
	mgr, id := walkingSurvey(t, scanner)
	if err := mgr.StartContinuousCapture(id, 30, 30); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })

	points := waitForSamples(t, mgr, id, 3)
	seen := make(map[int]int, len(points))
	for _, p := range points {
		seen[p.SampleData.(*PassiveSampleAlias).Networks[0].Signal]++
	}
	for signal, count := range seen {
		if count > 1 {
			t.Errorf("%d dBm stored %d times; the cache was recorded as measurements",
				signal, count)
		}
	}
	// The loop must still poll faster than the radio refreshes, or it would
	// miss sweeps rather than merely repeat them.
	if polls := int(scanner.polls.Load()); polls <= len(points) {
		t.Errorf("%d polls produced %d points; the loop is not polling between sweeps",
			polls, len(points))
	}
}

// PassiveSampleAlias keeps the assertion above readable.
type PassiveSampleAlias = survey.PassiveSample

// cachingScanner answers from a cache the way CoreWLAN does: the same airspace
// for several calls, then a genuinely new one.
type cachingScanner struct {
	polls  atomic.Int32
	sweeps atomic.Int32
}

// callsPerSweep stands in for CoreWLAN's fourteen seconds at the loop's cadence.
const callsPerSweep = 4

func (s *cachingScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	if s.polls.Add(1)%callsPerSweep == 1 {
		s.sweeps.Add(1)
	}
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{
			SSID: "lab", BSSID: "aa:bb:cc:00:00:01",
			Signal:  -40 - int(s.sweeps.Load()),
			Channel: 36, Frequency: 5180,
		},
	}}, nil
}

// TestMovingTheWalkPlacesTheReadingsBetween is the walking survey's whole
// claim: readings taken while the operator moved belong along the way, not
// piled on the mark they set out from.
func TestMovingTheWalkPlacesTheReadingsBetween(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	if err := mgr.StartContinuousCapture(id, 0, 0); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	t.Cleanup(func() { mgr.StopContinuousCapture(id) })

	waitForSamples(t, mgr, id, 4)
	if err := mgr.StartContinuousCapture(id, 400, 200); err != nil {
		t.Fatalf("mark the next position: %v", err)
	}

	s, err := mgr.GetSurvey(id)
	if err != nil {
		t.Fatalf("GetSurvey: %v", err)
	}
	points := s.GetAllSamples()

	var placed []*survey.SamplePoint
	for _, p := range points {
		if p.Interpolated {
			placed = append(placed, p)
		}
	}
	if len(placed) < 2 {
		t.Fatalf("%d readings placed along the segment, want at least 2", len(placed))
	}

	// The walk advances: the readings are spread across the segment, not piled
	// on one end of it. This is what fails if the manager hands placement the
	// same position twice — a segment from the new mark to itself places every
	// reading on top of the new mark, and every other check below still passes.
	//
	// Where along the segment any single reading lands is deliberately NOT
	// asserted here. It is a function of how long that sweep took relative to
	// the whole segment, which is the scheduler's business: this test's segment
	// is about 40 ms, so an assertion that the first reading sits within 2 px of
	// 400 is really an assertion that the first sweep started within 0.2 ms of
	// the mark. That is what it used to assert, and a 2 ms first sweep is enough
	// to break it — which is how it failed in the merge queue and ejected an
	// unrelated PR (#460). The arithmetic it was reaching for, including a
	// reading taken at the mark landing on the mark, is pinned deterministically
	// in TestPlaceAlongSegment, where fabricated timestamps make it a property
	// rather than a race.
	if first, last := placed[0], placed[len(placed)-1]; last.X <= first.X {
		t.Errorf("first placed reading at x=%d, last at x=%d: the walk did not advance",
			first.X, last.X)
	}

	for i, p := range placed {
		// On the line from (0,0) to (400,200), y is half of x. Each axis rounds
		// to its own pixel, so a point can sit half a pixel off the ideal line
		// without being off the walk.
		if drift := p.X - 2*p.Y; drift > 1 || drift < -1 {
			t.Errorf("placed point %d at (%d,%d) is %d px off the walked segment", i, p.X, p.Y, drift)
		}
		if p.X < 0 || p.X > 400 {
			t.Errorf("placed point %d at x=%d, outside the segment", i, p.X)
		}
		// Later readings are further along: a walk that placed them out of
		// order would draw the operator moving backwards.
		if i > 0 && p.X < placed[i-1].X {
			t.Errorf("point %d at x=%d comes before point %d at x=%d in space but after in time",
				i, p.X, i-1, placed[i-1].X)
		}
	}
}

// TestStoppingLeavesTheLastReadingsWhereTheyWereTaken pins the deliberate
// asymmetry: a stop is not a mark. The operator stopped where they were
// standing, so the readings since the last mark were taken there — placing them
// along a segment to nowhere would invent a walk that did not happen.
func TestStoppingLeavesTheLastReadingsWhereTheyWereTaken(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	if err := mgr.StartContinuousCapture(id, 90, 90); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	waitForSamples(t, mgr, id, 3)
	mgr.StopContinuousCapture(id)

	s, _ := mgr.GetSurvey(id)
	for i, p := range s.GetAllSamples() {
		if p.Interpolated {
			t.Errorf("point %d was placed along a segment that a stop did not create", i)
		}
		if p.X != 90 || p.Y != 90 {
			t.Errorf("point %d at (%d,%d), want the mark (90,90)", i, p.X, p.Y)
		}
	}
}

// TestPlacedReadingsSurviveAReload keeps the distinction where it has to live.
// A walk's positions are worked out once, in memory, at the moment the operator
// marks; a reload that lost the flag would turn every interpolated point into a
// pinned one and the survey would claim precision it never had.
func TestPlacedReadingsSurviveAReload(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	mgr := mustManager(t, dir, &countingScanner{}, nil, nil, nil)
	mgr.SetCaptureGap(10 * time.Millisecond)

	s, err := mgr.CreateSurvey("reloaded walk", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.StartSurvey(s.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	if err := mgr.StartContinuousCapture(s.ID, 0, 0); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	waitForSamples(t, mgr, s.ID, 3)
	if err := mgr.StartContinuousCapture(s.ID, 300, 150); err != nil {
		t.Fatalf("mark: %v", err)
	}
	mgr.StopContinuousCapture(s.ID)

	before, _ := mgr.GetSurvey(s.ID)
	want := placedPositions(before.GetAllSamples())
	if len(want) < 2 {
		t.Fatalf("only %d placed readings before the reload", len(want))
	}
	if err := mgr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := mustManager(t, dir, nil, nil, nil, nil)
	if err := reopened.LoadSurveys(); err != nil {
		t.Fatalf("LoadSurveys: %v", err)
	}
	after, err := reopened.GetSurvey(s.ID)
	if err != nil {
		t.Fatalf("GetSurvey after reload: %v", err)
	}
	if got := placedPositions(after.GetAllSamples()); !slices.Equal(got, want) {
		t.Errorf("placed readings after reload = %v, want %v", got, want)
	}
}

// placedPositions is where the interpolated readings sit, in order.
func placedPositions(points []*survey.SamplePoint) []survey.Position {
	var placed []survey.Position
	for _, p := range points {
		if p.Interpolated {
			placed = append(placed, survey.Position{X: p.X, Y: p.Y})
		}
	}
	return placed
}

// A walk holds the run hold for exactly its loop's life, once however often
// the operator moves, so an update never starts mid-walk and waits only as
// long as one runs.
func TestContinuousCaptureHoldsTheRunHoldForTheWalk(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	var held, released atomic.Int32
	mgr.SetRunHold(func() (func(), error) {
		held.Add(1)
		return func() { released.Add(1) }, nil
	})

	if err := mgr.StartContinuousCapture(id, 10, 10); err != nil {
		t.Fatalf("StartContinuousCapture: %v", err)
	}
	waitForSamples(t, mgr, id, 1)
	if err := mgr.StartContinuousCapture(id, 20, 20); err != nil {
		t.Fatalf("moving the walk: %v", err)
	}
	if held.Load() != 1 || released.Load() != 0 {
		t.Fatalf("while walking: held %d, released %d; want 1, 0", held.Load(), released.Load())
	}

	mgr.StopContinuousCapture(id)
	deadline := time.Now().Add(5 * time.Second)
	for released.Load() != 1 {
		if time.Now().After(deadline) {
			t.Fatal("the run hold was not released after the walk stopped")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// While an update holds the run lock a walk does not start, and says why.
func TestContinuousCaptureRefusedWhileTheRunHoldIsTaken(t *testing.T) {
	t.Parallel()

	mgr, id := walkingSurvey(t, &countingScanner{})
	updating := errors.New("an update is installing")
	mgr.SetRunHold(func() (func(), error) { return nil, updating })

	if err := mgr.StartContinuousCapture(id, 10, 10); !errors.Is(err, updating) {
		t.Fatalf("StartContinuousCapture = %v, want the hold's error", err)
	}
	if mgr.CapturingAt(id) != nil {
		t.Error("a refused walk was recorded as a capture")
	}
}
