// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"errors"
	"math"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

const (
	wantedAP    = "02:00:00:00:00:01"
	sameBandAP  = "02:00:00:00:00:02"
	otherBandAP = "02:00:00:00:00:03"
)

// scanAt is one scan at (x, 50): wantedAP at signal, unless that is 0, sameBandAP on
// the same band and otherBandAP on another one.
func scanAt(x, signal int, same, other bool, snr int) *SamplePoint {
	ps := &PassiveSample{}
	add := func(bssid string, signal, channel, frequency int) {
		ps.Networks = append(ps.Networks, &wifi.ScannedNetwork{
			BSSID: bssid, Signal: signal, SNR: snr, Channel: channel, Frequency: frequency,
		})
	}
	if signal != 0 {
		add(wantedAP, signal, 36, 5180)
	}
	if same {
		add(sameBandAP, -40, 44, 5220)
	}
	if other {
		add(otherBandAP, -40, 6, 2437)
	}
	ps.CalculateAggregations()
	return &SamplePoint{X: x, Y: 50, SampleData: ps}
}

func TestAPlaceTheAccessPointIsNotHeardAt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		middle  []*SamplePoint
		metric  HeatmapType
		unheard bool
		score   float64
		points  int
	}{
		"others on its band were heard": {
			middle: []*SamplePoint{scanAt(150, 0, true, false, 30)}, metric: HeatmapRSSI,
			unheard: true, score: 200.0 / 3, points: 3,
		},
		"the margin above the noise": {
			middle: []*SamplePoint{scanAt(150, 0, true, false, 30)}, metric: HeatmapSNR,
			unheard: true, score: 200.0 / 3, points: 3,
		},
		"a scan without noise says nothing about the margin": {
			middle: []*SamplePoint{scanAt(150, 0, true, false, 0)}, metric: HeatmapSNR,
			score: 100, points: 2,
		},
		"nothing was heard on its band": {
			middle: []*SamplePoint{scanAt(150, 0, false, true, 30)}, metric: HeatmapRSSI,
			score: 100, points: 2,
		},
		"nothing was heard at all": {
			middle: []*SamplePoint{scanAt(150, 0, false, false, 0)}, metric: HeatmapRSSI,
			score: 100, points: 2,
		},
		"another scan at the place heard it": {
			middle: []*SamplePoint{
				scanAt(150, 0, true, false, 30), scanAt(150, -50, true, false, 30), scanAt(150, 0, true, false, 30),
			},
			metric: HeatmapRSSI, score: 100, points: 3,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			floor := &Floor{FloorPlan: &FloorPlan{Width: 300, Height: 100}}
			floor.Samples = append(floor.Samples, scanAt(50, -50, true, true, 30))
			floor.Samples = append(floor.Samples, tc.middle...)
			floor.Samples = append(floor.Samples, scanAt(250, -50, true, true, 30))
			view, err := floor.ForBSSID(wantedAP)
			if err != nil {
				t.Fatal(err)
			}

			drawn, err := GenerateFloorHeatmap(view, HeatmapConfig{Type: tc.metric, CellSize: 10})
			if err != nil {
				t.Fatal(err)
			}
			for col, value := range drawn.Grid[5] {
				if want := tc.unheard && col >= 10 && col < 20; math.IsInf(value, -1) != want || math.IsNaN(value) {
					t.Errorf("column %d is %v, want it unheard: %v", col, value, want)
				}
			}
			if (drawn.Unheard != nil) != tc.unheard || drawn.SampleCount != tc.points {
				t.Errorf("unheard colour %v from %d points, want %v from %d", drawn.Unheard, drawn.SampleCount, tc.unheard, tc.points)
			}
			if math.IsInf(drawn.Stats.Min, 0) || math.Abs(drawn.Stats.Min-drawn.Stats.Max) > 1e-9 {
				t.Errorf("the levels span %v to %v, want the readings alone", drawn.Stats.Min, drawn.Stats.Max)
			}

			judged, err := DetectFloorDeadZones("s", view, tc.metric, DefaultThresholdFor(tc.metric), nil)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(judged.CoverageScore-tc.score) > 0.01 || (len(judged.DeadZones) == 1) != tc.unheard {
				t.Errorf("score %v with zones %+v, want %v", judged.CoverageScore, judged.DeadZones, tc.score)
			}
			if tc.unheard {
				zone := judged.DeadZones[0]
				if zone.Severity != SeveritySevere || zone.UnheardCount != 1 || zone.Min != 0 || zone.Avg != 0 {
					t.Errorf("zone %+v, want a severe one without a level", zone)
				}
			}
			if len(getPassiveSampleFromPoint(floor.Samples[0]).Networks) != 3 {
				t.Error("the floor's own readings changed")
			}
		})
	}
}

func TestAnAccessPointThatNobodyHeard(t *testing.T) {
	t.Parallel()
	floor := &Floor{Samples: []*SamplePoint{scanAt(50, 0, true, true, 30)}}
	if _, err := floor.ForBSSID(wantedAP); !errors.Is(err, ErrBSSIDNotHeard) {
		t.Errorf("ForBSSID() = %v, want ErrBSSIDNotHeard", err)
	}
}
