// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"errors"
	"testing"
	"time"

	"github.com/pressly/goose/v3"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func provenText(p *wifi.ProvenBands) string {
	if p == nil {
		return "not recorded"
	}
	return `"` + string(*p) + `"`
}

func startedWalk(t *testing.T, scanner Scanner) (*Manager, string) {
	t.Helper()
	m, err := NewManager(t.TempDir(), scanner, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	m.testCaptureGap = time.Millisecond
	walk, err := m.CreateSurvey("Walk", "", "", TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.StartSurvey(walk.ID); err != nil {
		t.Fatal(err)
	}
	return m, walk.ID
}

func storedPoints(t *testing.T, m *Manager, id string) []*SamplePoint {
	t.Helper()
	reopened := &Manager{db: m.db, surveys: map[string]*Survey{}}
	if err := reopened.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	walk, err := reopened.GetSurvey(id)
	if err != nil {
		t.Fatal(err)
	}
	return walk.GetActiveFloor().Samples
}

func TestAPointKeepsWhatItsScansProve(t *testing.T) {
	t.Parallel()
	unknown := wifi.ProvenBands("2.4 GHz,60 GHz")
	proofs := []*wifi.ProvenBands{nil, wifi.ProvenOn(), wifi.ProvenOn("2.4 GHz", "5 GHz"), &unknown}
	scans := &scanSeries{}
	for _, proven := range proofs {
		scans.answers = append(scans.answers, wifi.Sweep{Proven: proven})
	}
	m, id := startedWalk(t, scans)
	for range proofs {
		// All at one place: a later reading brings its own proof and adds
		// nothing to an earlier one.
		if _, err := m.CapturePoint(t.Context(), id, 5, 5); err != nil {
			t.Fatal(err)
		}
	}
	// What D-TRL-72 stores: the operator's word, with the bands beside it.
	if err := m.AddFailedSample(id, 9, 9, string(TypePassive), "no frames"); err != nil {
		t.Fatal(err)
	}
	m.surveys[id].GetActiveFloor().Samples[len(proofs)].Proven = wifi.ProvenOn("2.4 GHz")
	// Rewrites the whole survey, with every point in it.
	if err := m.SetThroughputTarget(id, "192.0.2.2", nil); err != nil {
		t.Fatal(err)
	}

	points := storedPoints(t, m, id)
	if len(points) != len(proofs)+1 {
		t.Fatalf("%d points, want %d", len(points), len(proofs)+1)
	}
	for i, want := range proofs {
		if got := provenText(points[i].Proven); got != provenText(want) || points[i].Failed != nil {
			t.Errorf("point %d proves %s, failed %v; want %s", i, got, points[i].Failed, provenText(want))
		}
	}
	byHand := points[len(proofs)]
	if byHand.Failed == nil || byHand.Failed.Reason != "no frames" || !byHand.Proven.On("2.4 GHz") {
		t.Errorf("the point entered by hand came back as %+v, proven %s", byHand.Failed, provenText(byHand.Proven))
	}
}

func TestTheScansOfOnePointProveTogether(t *testing.T) {
	t.Parallel()
	const heardAt, missedAt = -50, 0
	answer := func(level int, proven *wifi.ProvenBands) wifi.Sweep {
		sweep := sweepOf("wlan0", map[string]int{wantedAP: level, sameBandAP: -60})
		sweep.Proven = proven
		return sweep
	}
	for name, tc := range map[string]struct {
		first *wifi.ProvenBands
		again wifi.Sweep
		fails bool
		want  *wifi.ProvenBands
	}{
		"each proves a band":         {first: wifi.ProvenOn("2.4 GHz"), again: answer(heardAt, wifi.ProvenOn("5 GHz")), want: wifi.ProvenOn("2.4 GHz", "5 GHz")},
		"the first was not our own":  {first: wifi.ProvenOn(), again: answer(heardAt, wifi.ProvenOn("5 GHz")), want: wifi.ProvenOn("5 GHz")},
		"the second fails":           {first: wifi.ProvenOn("5 GHz"), again: answer(heardAt, wifi.ProvenOn("2.4 GHz")), fails: true, want: wifi.ProvenOn("5 GHz")},
		"nobody says anything of it": {again: answer(heardAt, nil)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			scans := &scanSeries{
				answers: []wifi.Sweep{answer(heardAt, nil), answer(missedAt, tc.first), tc.again},
				errs:    map[int]error{},
			}
			if tc.fails {
				scans.errs[2] = errors.New("the radio is busy")
			}
			m, id := startedWalk(t, scans)
			for x := range 2 {
				if _, err := m.CapturePoint(t.Context(), id, x*100, 0); err != nil {
					t.Fatal(err)
				}
			}
			if got := provenText(storedPoints(t, m, id)[1].Proven); scans.calls != 3 || got != provenText(tc.want) {
				t.Errorf("%d scans prove %s, want 3 and %s", scans.calls, got, provenText(tc.want))
			}
		})
	}
}

func TestAWalkKeepsWhatItsScansProve(t *testing.T) {
	t.Parallel()
	sweep := sweepOf("wlan0", map[string]int{wantedAP: -50})
	sweep.Proven = wifi.ProvenOn("5 GHz")
	m, id := startedWalk(t, &scanSeries{answers: []wifi.Sweep{sweep}})
	if err := m.captureIfFresh(t.Context(), id, &continuousCapture{}, Position{X: 1, Y: 2}); err != nil {
		t.Fatal(err)
	}
	if points := storedPoints(t, m, id); len(points) != 1 || !points[0].Proven.On("5 GHz") || points[0].Proven.On("2.4 GHz") {
		t.Errorf("the walk stored %d points, the first proving %s", len(points), provenText(points[0].Proven))
	}
}

// A point from before this schema says nothing about silence, and does not say
// that nothing was proven either.
func TestAnEarlierPointProvesNothing(t *testing.T) {
	t.Parallel()
	const beforeProof = 9
	m, id := startedWalk(t, &scanSeries{answers: []wifi.Sweep{{Proven: wifi.ProvenOn("5 GHz")}}})
	if _, err := m.CapturePoint(t.Context(), id, 0, 0); err != nil {
		t.Fatal(err)
	}
	embedded, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, m.db, embedded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.DownTo(t.Context(), beforeProof); err != nil {
		t.Fatalf("go back: %v", err)
	}
	if _, err = provider.Up(t.Context()); err != nil {
		t.Fatalf("go forward again: %v", err)
	}
	if points := storedPoints(t, m, id); len(points) != 1 || points[0].Proven != nil {
		t.Errorf("%d points, the first proving %s; want 1, not recorded", len(points), provenText(points[0].Proven))
	}
}
