// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func remembered(sweep wifi.Sweep) wifi.Sweep {
	sweep.Remembered = true
	return sweep
}

// walkingWith is a survey in progress whose scans answer with answers. It runs in a
// synctest bubble, so the caller closes the manager.
func walkingWith(t *testing.T, answers ...wifi.Sweep) (*Manager, *scanSeries, string) {
	t.Helper()
	scans := &scanSeries{answers: answers}
	m, err := NewManager(t.TempDir(), scans, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	svy, err := m.CreateSurvey("s", "", "", TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.StartSurvey(svy.ID); err != nil {
		t.Fatal(err)
	}
	return m, scans, svy.ID
}

func TestAPointWaitsForAScanOfItsOwn(t *testing.T) {
	t.Parallel()
	here := sweepOf("en0", map[string]int{sameBandAP: -61})
	before := remembered(sweepOf("en0", map[string]int{wantedAP: -50}))
	for name, tc := range map[string]struct {
		answers []wifi.Sweep
		waits   time.Duration
		refused bool
	}{
		"a scan at once":                  {answers: []wifi.Sweep{here}},
		"one answer from memory":          {answers: []wifi.Sweep{before, here}, waits: rememberedGap},
		"a scan on the last try":          {answers: []wifi.Sweep{before, before, before, here}, waits: 3 * rememberedGap},
		"nothing but answers from memory": {answers: []wifi.Sweep{before, before, before, before}, waits: 3 * rememberedGap, refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				m, scans, id := walkingWith(t, tc.answers...)
				defer func() { _ = m.Close() }()
				scans.during = func() {
					if got := m.WaitingForScanAt(id); got != (scans.calls > 1) {
						t.Errorf("scan %d: waiting is %v", scans.calls, got)
					}
				}
				started := time.Now()
				_, err := m.CapturePoint(t.Context(), id, 0, 0)
				if errors.Is(err, ErrRememberedScan) != tc.refused || (err != nil) != tc.refused {
					t.Fatalf("CapturePoint = %v, want it refused: %v", err, tc.refused)
				}
				if waited := time.Since(started); waited != tc.waits || scans.calls != len(tc.answers) || m.WaitingForScanAt(id) {
					t.Errorf("%v and %d scans, still waiting %v; want %v and %d", waited, scans.calls, m.WaitingForScanAt(id), tc.waits, len(tc.answers))
				}
				points := storedPoints(t, m, id)
				if tc.refused {
					if len(points) != 0 {
						t.Errorf("%d points are stored, want none", len(points))
					}
					return
				}
				if len(points) != 1 {
					t.Fatalf("%d points are stored, want 1", len(points))
				}
				if networks := getPassiveSampleFromPoint(points[0]).Networks; len(networks) != 1 || networks[0].BSSID != sameBandAP {
					t.Errorf("the point has %v, want only what was heard there", networks)
				}
			})
		})
	}
}

func TestAPointCancelledWhileItWaitsForAScanIsNotStored(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		m, scans, id := walkingWith(t, remembered(sweepOf("en0", map[string]int{wantedAP: -50})))
		defer func() { _ = m.Close() }()
		ctx, cancel := context.WithTimeout(t.Context(), rememberedGap/2)
		defer cancel()
		if _, err := m.CapturePoint(ctx, id, 0, 0); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("CapturePoint = %v, want context.DeadlineExceeded", err)
		}
		if n := len(storedPoints(t, m, id)); n != 0 || scans.calls != 1 || m.WaitingForScanAt(id) {
			t.Errorf("%d points after %d scans, still waiting %v; want none after 1", n, scans.calls, m.WaitingForScanAt(id))
		}
	})
}

// The scans for a missed access point must be of this place too: the memory of the
// last place has that access point, and would draw it here.
func TestAMissedAccessPointIsNotTakenFromMemory(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		last := sweepOf("en0", map[string]int{wantedAP: -50})
		here := sweepOf("en0", map[string]int{sameBandAP: -61})
		hereToo := sweepOf("en0", map[string]int{sameBandAP: -62, otherBandAP: -80})
		m, scans, id := walkingWith(t, last, here, remembered(last), hereToo, remembered(last), remembered(last), remembered(last), remembered(last))
		defer func() { _ = m.Close() }()
		for x := range 2 {
			if _, err := m.CapturePoint(t.Context(), id, x*100, 0); err != nil {
				t.Fatal(err)
			}
		}
		points := storedPoints(t, m, id)
		if len(points) != 2 || scans.calls != 8 {
			t.Fatalf("%d points after %d scans, want 2 after 8", len(points), scans.calls)
		}
		networks := getPassiveSampleFromPoint(points[1]).Networks
		if len(networks) != 2 || networks[0].BSSID != sameBandAP || networks[1].BSSID != otherBandAP {
			t.Errorf("the second point has %v, want the two heard there", networks)
		}
	})
}

func TestTheScansForAMissedAccessPointEndInTime(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		last := sweepOf("en0", map[string]int{wantedAP: -50})
		here := sweepOf("en0", map[string]int{sameBandAP: -61})
		m, scans, id := walkingWith(t, last, here, remembered(last), remembered(last), remembered(last), here)
		defer func() { _ = m.Close() }()
		if _, err := m.CapturePoint(t.Context(), id, 0, 0); err != nil {
			t.Fatal(err)
		}
		scans.during = func() { time.Sleep(rescanLimit / 3) }
		if _, err := m.CapturePoint(t.Context(), id, 100, 0); err != nil {
			t.Fatal(err)
		}
		// The limit runs out during the third answer from memory.
		points := storedPoints(t, m, id)
		if len(points) != 2 || scans.calls != 5 || m.RescanningAt(id) {
			t.Fatalf("%d points after %d scans, still scanning %v; want 2 after 5", len(points), scans.calls, m.RescanningAt(id))
		}
		if networks := getPassiveSampleFromPoint(points[1]).Networks; len(networks) != 1 || networks[0].BSSID != sameBandAP {
			t.Errorf("the point has %v, want what was heard there", networks)
		}
	})
}

func TestAWalkStoresNoRememberedAnswer(t *testing.T) {
	t.Parallel()
	last := remembered(sweepOf("en0", map[string]int{wantedAP: -50}))
	m, _, id := walkingWith(t, last, sweepOf("en0", map[string]int{sameBandAP: -61}), last)
	defer func() { _ = m.Close() }()
	capture := &continuousCapture{}
	for range 3 {
		if err := m.captureIfFresh(t.Context(), id, capture, Position{X: 10, Y: 10}); err != nil {
			t.Fatal(err)
		}
	}
	points := storedPoints(t, m, id)
	if len(points) != 1 || getPassiveSampleFromPoint(points[0]).Networks[0].BSSID != sameBandAP {
		t.Errorf("the walk stored %d points, want only the real scan", len(points))
	}
}
