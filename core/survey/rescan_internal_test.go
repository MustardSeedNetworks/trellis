// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// scanSeries answers each scan with the next of answers.
type scanSeries struct {
	answers []wifi.Sweep
	errs    map[int]error
	calls   int
	during  func()
}

func (s *scanSeries) Scan(context.Context) (wifi.Sweep, error) {
	s.calls++
	if s.during != nil {
		s.during()
	}
	return s.answers[s.calls-1], s.errs[s.calls-1]
}

func sweepOf(adapter string, levels map[string]int) wifi.Sweep {
	sweep := wifi.Sweep{Receiver: wifi.Receiver{Name: adapter}}
	for _, bssid := range []string{wantedAP, sameBandAP, otherBandAP} {
		if level := levels[bssid]; level != 0 {
			sweep.Networks = append(sweep.Networks, wifi.ScannedNetwork{BSSID: bssid, Signal: level, Channel: 6, Frequency: 2437})
		}
	}
	return sweep
}

func TestAPointIsScannedAgainForAMissedAccessPoint(t *testing.T) {
	t.Parallel()
	both := sweepOf("wlan0", map[string]int{wantedAP: -50, sameBandAP: -60})
	missed := sweepOf("wlan0", map[string]int{sameBandAP: -61})
	missedToo := sweepOf("wlan0", map[string]int{sameBandAP: -63, otherBandAP: -80})
	for name, tc := range map[string]struct {
		first, second wifi.Sweep
		again         []wifi.Sweep
		fails         bool
		scans         int
		want          map[string]int
	}{
		"nothing is missing":            {first: both, second: both, want: map[string]int{wantedAP: -50, sameBandAP: -60}},
		"the next scan hears it":        {first: both, second: missed, again: []wifi.Sweep{both}, scans: 1, want: map[string]int{wantedAP: -50, sameBandAP: -61}},
		"no scan hears it":              {first: both, second: missed, again: []wifi.Sweep{missedToo, missed}, scans: 2, want: map[string]int{sameBandAP: -61, otherBandAP: -80}},
		"the radio repeats its answer":  {first: both, second: missed, again: []wifi.Sweep{missed, both}, scans: 2, want: map[string]int{wantedAP: -50, sameBandAP: -61}},
		"the radio repeats it twice":    {first: both, second: missed, again: []wifi.Sweep{missed, missed}, scans: 2, want: map[string]int{sameBandAP: -61}},
		"the next scan fails":           {first: both, second: missed, again: []wifi.Sweep{{}}, fails: true, scans: 1, want: map[string]int{sameBandAP: -61}},
		"it was weak at the last point": {first: sweepOf("wlan0", map[string]int{wantedAP: -71, sameBandAP: -60}), second: missed, want: map[string]int{sameBandAP: -61}},
		"another adapter heard it":      {first: sweepOf("wlan1", map[string]int{wantedAP: -50}), second: missed, want: map[string]int{sameBandAP: -61}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			scans := &scanSeries{answers: append([]wifi.Sweep{tc.first, tc.second}, tc.again...), errs: map[int]error{}}
			if tc.fails {
				scans.errs[2] = errors.New("the radio is busy")
			}
			m, err := NewManager(t.TempDir(), scans, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = m.Close() })
			m.testCaptureGap = time.Millisecond
			svy, err := m.CreateSurvey("s", "", "", TypePassive)
			if err != nil {
				t.Fatal(err)
			}
			if err = m.StartSurvey(svy.ID); err != nil {
				t.Fatal(err)
			}
			scans.during = func() {
				if got := m.RescanningAt(svy.ID); got != (scans.calls > 2) {
					t.Errorf("scan %d: scanning again is %v", scans.calls, got)
				}
			}
			for x := range 2 {
				if _, err = m.CapturePoint(t.Context(), svy.ID, x*100, 0); err != nil {
					t.Fatal(err)
				}
			}
			if scans.calls != 2+tc.scans || m.RescanningAt(svy.ID) {
				t.Errorf("%d scans, still scanning %v; want %d", scans.calls, m.RescanningAt(svy.ID), 2+tc.scans)
			}
			svy, err = m.GetSurvey(svy.ID)
			if err != nil {
				t.Fatal(err)
			}
			points := svy.GetActiveFloor().Samples
			got := map[string]int{}
			for _, network := range getPassiveSampleFromPoint(points[1]).Networks {
				got[network.BSSID] = network.Signal
			}
			if len(points) != 2 || len(got) != len(tc.want) {
				t.Fatalf("%d points, the second with %v; want 2 and %v", len(points), got, tc.want)
			}
			for bssid, level := range tc.want {
				if got[bssid] != level {
					t.Errorf("%s at %d dBm, want %d", bssid, got[bssid], level)
				}
			}
		})
	}
}

func TestAPointCancelledDuringTheSecondScanIsNotStored(t *testing.T) {
	t.Parallel()
	missed := sweepOf("wlan0", map[string]int{sameBandAP: -61})
	for name, gap := range map[string]time.Duration{"while it waits": time.Hour, "while it scans": time.Nanosecond} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			// The radio repeats its answer, so the wait comes before the fourth scan.
			scans := &scanSeries{answers: []wifi.Sweep{sweepOf("wlan0", map[string]int{wantedAP: -50}), missed, missed, missed}}
			last := 3
			if gap < time.Second {
				last = 4
			}
			scans.during = func() {
				if scans.calls == last {
					cancel()
				}
			}
			m, err := NewManager(t.TempDir(), scans, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = m.Close() })
			m.testCaptureGap = gap
			svy, err := m.CreateSurvey("s", "", "", TypePassive)
			if err != nil {
				t.Fatal(err)
			}
			if err = m.StartSurvey(svy.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = m.CapturePoint(ctx, svy.ID, 0, 0); err != nil {
				t.Fatal(err)
			}
			if _, err = m.CapturePoint(ctx, svy.ID, 100, 0); !errors.Is(err, context.Canceled) {
				t.Errorf("CapturePoint = %v, want context.Canceled", err)
			}
			svy, err = m.GetSurvey(svy.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(svy.GetActiveFloor().Samples); got != 1 || scans.calls != last || m.RescanningAt(svy.ID) {
				t.Errorf("%d points after %d scans, still scanning %v; want 1 after %d", got, scans.calls, m.RescanningAt(svy.ID), last)
			}
		})
	}
}
