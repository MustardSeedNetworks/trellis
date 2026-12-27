// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/supervise"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// captureGap is how long the loop waits between asking the radio.
//
// It is not the rate points are stored at. Each platform decides that for
// itself, and they differ by an order of magnitude: nl80211 triggers a real
// sweep on every call, three to four seconds each, while CoreWLAN sweeps about
// every fourteen seconds and answers anything asked in between from its cache
// in a tenth of a second. Measured on this Mac, 2026-09-04.
//
// So the loop polls, and stores only what is new (see freshSweep). The gap is
// short enough to notice a refresh promptly and long enough to leave the one
// radio reachable — a live view polling it, or a stop-and-go CapturePoint,
// waits at most one sweep behind this.
const captureGap = 2 * time.Second

// ErrWalkFault means the program could not go on with a walk or store a reading of
// it. The radio did its part.
var ErrWalkFault = errors.New("survey: the walk met an internal fault")

// ErrNotWalking means the survey is not in the state that accepts samples, so
// there is nothing for a capture loop to write into.
var ErrNotWalking = errors.New("survey: not in progress")

// Position is where the operator says they are, in the floor plan's pixel
// space — the same space imported samples use.
type Position struct {
	X, Y int
}

// CaptureStatus is what a client needs to draw a walk it did not start: a
// reload mid-survey, or a second window on the same daemon.
//
// A stopped capture stays reportable until the next start, and carries the
// reason it stopped. A walk whose pins simply cease, with nothing on screen
// saying why, is the worst of the three possible outcomes — worse than an error
// banner and worse than a walk that kept trying.
type CaptureStatus struct {
	Position
	Running bool
	// LastError is why the walk ended by itself. None while it is running or when
	// it was stopped deliberately.
	LastError Reason
	// Interruption is why a running walk's sweeps are failing: an adapter
	// unplugged, a radio reset, a full disk. None once they succeed again.
	Interruption Reason
	// NotStored is set when what fails in an interruption is storing the readings,
	// not the radio.
	NotStored bool
}

// captureFailureLimit is how many consecutive failed sweeps end a walk that
// has not yet measured anything.
//
// Some failures heal — an adapter that was busy for one sweep — and ending a
// building walk on the first of those would lose everything after it. Others
// never do: a macOS binary outside its entitled bundle, a host with no adapter,
// a Linux process without CAP_NET_ADMIN. core/survey cannot tell them apart
// without importing the capture package it is deliberately independent of, so
// it counts instead. Three sweeps is long enough that a transient is not
// mistaken for a dead radio and short enough that a dead one is not warned
// about once a second until somebody reads the log.
//
// A walk that has measured is different: the radio has proved it works on this
// host, so its failing later is an adapter pulled, a radio reset or a driver
// reloading. That walk reports the interruption and waits it out (D-TRL-34).
const captureFailureLimit = 3

// captureRestartLimit is how many times a panicking capture loop is restarted
// before the walk is given up on.
//
// A panic is a bug, not a radio that was busy, so this is not captureFailureLimit
// by another name: the point is that one faulting sweep does not end a building
// walk or take the daemon with it, while a loop that cannot get through a sweep
// at all stops and says so instead of restarting forever.
const captureRestartLimit = 3

// continuousCapture is one survey's running capture loop.
//
// The loop runs under its own supervisor rather than a bare goroutine: it is
// the longest-lived goroutine in the product, and a panic beneath Scan used to
// take the daemon down mid-walk (D-TRL-6).
type continuousCapture struct {
	group *supervise.Group

	mu        sync.Mutex
	pos       Position
	markedAt  time.Time
	running   bool
	lastError Reason
	// measured is set by the first sweep that succeeds; interruption is
	// why the sweeps of a measured walk are failing.
	measured     bool
	interruption Reason
	notStored    bool
	// lastSweep identifies the airspace the previous stored point was taken
	// from, so a cached repeat of it is not stored as a second measurement.
	lastSweep string
}

func (c *continuousCapture) position() Position {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pos
}

// mark records the operator's new position and returns the segment they just
// walked: where they were, when they said so, and now.
func (c *continuousCapture) mark(p Position, now time.Time) (from Position, markedAt time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	from, markedAt = c.pos, c.markedAt
	c.pos, c.markedAt = p, now
	return from, markedAt
}

func (c *continuousCapture) status() CaptureStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return CaptureStatus{
		Position: c.pos, Running: c.running, LastError: c.lastError,
		Interruption: c.interruption, NotStored: c.notStored,
	}
}

// swept records a sweep that succeeded and reports whether it ended an
// interruption.
func (c *continuousCapture) swept() (resumed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	resumed = c.interruption.Code != ""
	c.measured, c.interruption, c.notStored = true, Reason{}, false
	return resumed
}

// interrupted records a failed sweep on a walk that has measured, reporting
// whether it has and whether the reason is another one than before.
func (c *continuousCapture) interrupted(reason Reason, notStored bool) (waiting, changed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.measured {
		return false, false
	}
	changed = c.interruption.Code != reason.Code
	c.interruption, c.notStored = reason, notStored
	return true, changed
}

// freshSweep reports whether these networks are a new measurement rather than
// the radio repeating what it last said, and remembers them if they are.
//
// A real two-minute walk on a Mac stored ninety-four points holding two
// distinct readings, fifty-two of them consecutively identical, because
// CoreWLAN answers from its cache between sweeps. Interpolating a heatmap over
// ninety points that were nine measurements is not a more detailed survey; it
// is the same survey claiming more than it measured.
//
// The comparison is the whole airspace, not the strongest BSS: two sweeps that
// agree on the nearest AP and differ on everything else are genuinely different
// observations of the room.
func (c *continuousCapture) freshSweep(networks []wifi.ScannedNetwork) bool {
	sweep := airspace(networks)

	c.mu.Lock()
	defer c.mu.Unlock()
	if sweep == c.lastSweep {
		return false
	}
	c.lastSweep = sweep
	return true
}

// forgetSweep makes a sweep that was not stored count as new when the radio repeats it.
func (c *continuousCapture) forgetSweep() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastSweep = ""
}

// airspace is what a sweep heard, for telling whether two are the same.
func airspace(networks []wifi.ScannedNetwork) string {
	var b strings.Builder
	for i := range networks {
		fmt.Fprintf(&b, "%s@%d;", networks[i].BSSID, networks[i].Signal)
	}
	return b.String()
}

// stopped records why the loop ended, so CapturingAt can answer it.
func (c *continuousCapture) stopped(reason Reason) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.running = false
	c.lastError = reason
}

// StartContinuousCapture samples repeatedly at (x, y) until it is stopped.
//
// Calling it again on a running survey moves the capture rather than starting a
// second loop: it is the operator saying "I am here now", which is the whole
// interaction in a walking survey. Two loops would double the radio's load and
// interleave two positions into one walk.
//
// The loop is the continuous half of the two survey modes. CapturePoint remains
// the stop-and-go half — stand still, take one reading, move — and the two share
// the radio through the same door, so neither has to know about the other.
func (m *Manager) StartContinuousCapture(surveyID string, x, y int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, exists := m.surveys[surveyID]
	if !exists {
		return fmt.Errorf("%w: %s", ErrSurveyNotFound, surveyID)
	}
	if s.Status != StatusInProgress {
		return fmt.Errorf("%w: %s is %s", ErrNotWalking, surveyID, s.Status)
	}
	if m.scanner == nil {
		return ErrNoScanner
	}

	// A capture that stopped itself is left in the map so its reason survives
	// for a client to read; starting again replaces it rather than marking it.
	if existing, ok := m.captures[surveyID]; ok && existing.status().Running {
		now := time.Now()
		from, markedAt := existing.mark(Position{X: x, Y: y}, now)
		// The readings taken since the last mark were taken on the way here.
		// Placed under the same lock that guards the sample slices, so a reader
		// sees the segment before or after, never mid-rewrite.
		s.placeWalkedSegment(from, Position{X: x, Y: y}, markedAt, now)
		s.UpdatedAt = now
		return m.persistSurvey(s)
	}

	release := func() {}
	if m.runHold != nil {
		var err error
		if release, err = m.runHold(); err != nil {
			return fmt.Errorf("start the walk on %s: %w", surveyID, err)
		}
	}
	capture := &continuousCapture{
		group:    supervise.New(nil),
		pos:      Position{X: x, Y: y},
		markedAt: time.Now(),
		running:  true,
	}
	if m.captures == nil {
		m.captures = make(map[string]*continuousCapture)
	}
	m.captures[surveyID] = capture

	capture.group.Add("capture-"+surveyID, supervise.RestartN(captureRestartLimit),
		func(ctx context.Context) error {
			m.captureLoop(ctx, surveyID, capture)
			return nil
		})
	capture.group.Start(context.Background())
	go m.watchCapture(surveyID, capture, release)
	return nil
}

// watchCapture waits for a capture loop to end, however it ends, and then
// drops the walk's run hold.
//
// It also marks a capture stopped when the supervisor ran out of restarts, so
// the walk reads the same as one the radio killed. Without that the loop is
// gone and the survey still reports Running: pins stop appearing and nothing
// on screen says why, which this package already names as the worst of the
// outcomes.
func (m *Manager) watchCapture(surveyID string, capture *continuousCapture, release func()) {
	err := capture.group.Wait()
	release()
	if err == nil {
		return
	}
	slog.Error("continuous capture stopped: the capture loop kept panicking",
		"survey", surveyID, "restarts", captureRestartLimit, "error", err)
	m.captureEnded(capture, m.reason(TypePassive, fmt.Errorf("%w: %w", ErrWalkFault, err)))
}

// StopContinuousCapture ends a survey's capture loop and waits for it to
// return.
//
// Waiting matters: the caller's next act is usually to complete the survey or
// close the store, and a sweep still in flight would write into it afterwards.
// Stopping a survey that is not capturing is not an error — pause, complete and
// delete all call this without knowing.
func (m *Manager) StopContinuousCapture(surveyID string) {
	m.mu.Lock()
	capture, ok := m.captures[surveyID]
	if ok {
		delete(m.captures, surveyID)
	}
	m.mu.Unlock()

	if !ok {
		return
	}
	// Background rather than a deadline: the caller's next act is usually to
	// complete the survey or close the store, and a sweep still in flight would
	// write into it afterwards.
	if err := capture.group.Stop(context.Background()); err != nil {
		slog.Warn("stopping continuous capture", "survey", surveyID, "error", err)
	}
}

// CapturingAt reports a survey's capture loop — where it is sampling, whether
// it is still running, and why it stopped if it is not. nil means the survey has
// never had one. A client that reloads mid-walk needs this to know the walk is
// still running without having started it.
func (m *Manager) CapturingAt(surveyID string) *CaptureStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	capture, ok := m.captures[surveyID]
	if !ok {
		return nil
	}
	status := capture.status()
	return &status
}

// stopEveryCapture ends every running loop. Close and each terminal state
// change go through it.
func (m *Manager) stopEveryCapture() {
	m.mu.RLock()
	ids := make([]string, 0, len(m.captures))
	for id := range m.captures {
		ids = append(ids, id)
	}
	m.mu.RUnlock()

	for _, id := range ids {
		m.StopContinuousCapture(id)
	}
}

// captureLoop scans, stores, waits, repeats.
//
// A scan failure does not end the walk. An operator carrying a laptop through a
// building hits transient radio failures — an adapter that was busy, a driver
// that returned nothing for one sweep — and ending the survey on the first of
// them would lose the rest of the walk over a recoverable condition. A rejected
// *sample* is different: it means the survey stopped accepting them, and there
// is nothing left for the loop to do.
func (m *Manager) captureLoop(ctx context.Context, surveyID string, capture *continuousCapture) {
	failures := 0
	for {
		at := capture.position()
		err := m.captureIfFresh(ctx, surveyID, capture, at)
		switch {
		case err == nil:
			failures = 0
			if capture.swept() {
				slog.Info("continuous capture resumed", "survey", surveyID)
			}

		case ctx.Err() != nil:
			// Stopped deliberately. StopContinuousCapture has already taken the
			// entry out of the map and owns what happens next.
			return

		case errors.Is(err, ErrSurveyNotFound), errors.Is(err, ErrNotWalking):
			m.captureEnded(capture, Reason{})
			return

		default:
			if waiting, changed := capture.interrupted(m.reason(TypePassive, err), errors.Is(err, ErrWalkFault)); waiting {
				if changed {
					slog.Warn("continuous capture interrupted: it tries again",
						"survey", surveyID, "error", err)
				}
				break
			}
			failures++
			if failures >= captureFailureLimit {
				slog.Error("continuous capture stopped: it kept failing",
					"survey", surveyID, "sweeps", failures, "error", err)
				m.captureEnded(capture, m.reason(TypePassive, err))
				return
			}
			slog.Warn("continuous capture: sweep failed, walk continues",
				"survey", surveyID, "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(m.captureGap()):
		}
	}
}

// captureIfFresh takes one reading and stores it only if the radio has moved on
// since the last one.
//
// A repeated cache entry is not a failure — the walk is fine, there is simply
// nothing new to record — so it returns nil and the loop carries on. That is
// also why this does not go through CapturePoint: the decision has to happen
// between the scan and the store, and CapturePoint does both.
func (m *Manager) captureIfFresh(
	ctx context.Context,
	surveyID string,
	capture *continuousCapture,
	at Position,
) error {
	sweep, err := m.Scan(ctx)
	if err != nil {
		return fmt.Errorf("sweep for %s: %w", surveyID, err)
	}
	if sweep.Remembered {
		return nil
	}
	// Two proven empty sweeps look alike and are two measurements: the operator
	// may have walked on between them, and nothing says so before the next mark.
	if !capture.freshSweep(sweep.Networks) && (len(sweep.Networks) > 0 || !sweep.Proven.OnAny()) {
		return nil
	}

	if _, err = m.addSweep(surveyID, at.X, at.Y, &sweep); err != nil {
		capture.forgetSweep()
		return fmt.Errorf("%w: %w", ErrWalkFault, err)
	}
	return nil
}

// captureEnded records why a loop stopped itself.
//
// The entry stays in the map, marked not running and carrying the reason, so a
// client can read it. Deleting it instead would make a walk whose pins stop
// appearing say nothing at all about why.
//
// Under the manager lock so a start cannot read Running while it is being
// cleared. A start that wins the race by microseconds moves a loop that is
// already exiting; the next CapturingAt then reports it stopped, with the
// reason, which is the same answer the operator would have got a moment later.
func (m *Manager) captureEnded(capture *continuousCapture, reason Reason) {
	m.mu.Lock()
	defer m.mu.Unlock()
	capture.stopped(reason)
}

// captureGap is the loop's cadence, overridable only by the package's own tests
// so they do not have to sleep out a real one.
func (m *Manager) captureGap() time.Duration {
	if m.testCaptureGap > 0 {
		return m.testCaptureGap
	}
	return captureGap
}
