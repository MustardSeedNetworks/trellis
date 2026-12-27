// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

var bothBands = wifi.ProvenOn("2.4 GHz", "5 GHz")

// takenWith gives a point its receiver and its proof.
func takenWith(sp *SamplePoint, proven *wifi.ProvenBands) *SamplePoint {
	sp.Receiver = &wifi.Receiver{Name: "wlan0"}
	sp.Proven = proven
	return sp
}

func nothingAt(x int, proven *wifi.ProvenBands) *SamplePoint {
	return takenWith(scanAt(x, 0, false, false, 0), proven)
}

// enteredByHand is a point where a person says that nothing was received.
func enteredByHand() *SamplePoint {
	sp := nothingAt(150, bothBands)
	sp.Failed = &Attempt{Kind: "passive", Reason: "no frames"}
	return sp
}

// unheardColumns are the columns of the middle row that are drawn as unheard.
func unheardColumns(grid [][]float64) int {
	count := 0
	for _, value := range grid[5] {
		if math.IsInf(value, -1) {
			count++
		}
	}
	return count
}

func TestAPlaceWhereNothingIsReceived(t *testing.T) {
	t.Parallel()
	byHand := enteredByHand()
	byHand.SampleData = nil
	unknown := wifi.ProvenBands("2.4 GHz,5 GHz,60 GHz")
	for name, tc := range map[string]struct {
		middle *SamplePoint
		metric HeatmapType
		snr    int
		dead   bool
	}{
		"proven on both bands":         {middle: nothingAt(150, bothBands), metric: HeatmapRSSI, dead: true},
		"not recorded":                 {middle: nothingAt(150, nil), metric: HeatmapRSSI},
		"nothing is proven":            {middle: nothingAt(150, wifi.ProvenOn()), metric: HeatmapRSSI},
		"a card for 2.4 GHz only":      {middle: nothingAt(150, wifi.ProvenOn("2.4 GHz")), metric: HeatmapRSSI},
		"proven on 5 GHz only":         {middle: nothingAt(150, wifi.ProvenOn("5 GHz")), metric: HeatmapRSSI},
		"a band this release has not":  {middle: nothingAt(150, &unknown), metric: HeatmapRSSI},
		"entered by hand":              {middle: byHand, metric: HeatmapRSSI},
		"by hand, with an empty scan":  {middle: enteredByHand(), metric: HeatmapRSSI},
		"the margin, noise measured":   {middle: nothingAt(150, bothBands), metric: HeatmapSNR, snr: 30, dead: true},
		"the margin, another adapter":  {middle: &SamplePoint{X: 150, Y: 50, SampleData: &PassiveSample{}, Receiver: &wifi.Receiver{Name: "wlan1"}, Proven: bothBands}, metric: HeatmapSNR, snr: 30},
		"the margin, adapter not told": {middle: &SamplePoint{X: 150, Y: 50, SampleData: &PassiveSample{}, Proven: bothBands}, metric: HeatmapSNR, snr: 30},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			floor := &Floor{FloorPlan: &FloorPlan{Width: 300, Height: 100}, Samples: []*SamplePoint{
				takenWith(scanAt(50, -50, false, false, tc.snr), bothBands),
				tc.middle,
				takenWith(scanAt(250, -50, false, false, tc.snr), bothBands),
			}}
			drawn, err := GenerateFloorHeatmap(floor, HeatmapConfig{Type: tc.metric, CellSize: 10})
			if err != nil {
				t.Fatal(err)
			}
			judged, err := DetectFloorDeadZones("s", floor, tc.metric, DefaultThresholdFor(tc.metric), nil)
			if err != nil {
				t.Fatal(err)
			}
			columns, score, zones := 0, 100.0, 0
			if tc.dead {
				columns, score, zones = 10, 200.0/3, 1
			}
			if got := unheardColumns(drawn.Grid); got != columns || (drawn.Unheard != nil) != tc.dead {
				t.Errorf("%d columns are drawn as unheard, want %d", got, columns)
			}
			if math.Abs(judged.CoverageScore-score) > 0.01 || len(judged.DeadZones) != zones {
				t.Errorf("score %v with %d dead zones, want %v with %d", judged.CoverageScore, len(judged.DeadZones), score, zones)
			}
			if tc.dead && judged.DeadZones[0].Severity != SeveritySevere {
				t.Errorf("the zone is %s, want severe", judged.DeadZones[0].Severity)
			}
			if tc.metric != HeatmapRSSI {
				return
			}
			if stats := calculateFloorStats(floor.Samples); math.Abs(stats.CoverageScore-score) > 0.01 ||
				stats.SilentSamples != zones || stats.DeadZones != zones || stats.AvgRSSI != -50 || stats.MinRSSI != -50 {
				t.Errorf("the report counts %+v, want a score of %v and %d silent", stats, score, zones)
			}
		})
	}
}

func TestAWalkThatHeardNothingAnywhere(t *testing.T) {
	t.Parallel()
	floor := &Floor{FloorPlan: &FloorPlan{Width: 300, Height: 100}, Samples: []*SamplePoint{
		nothingAt(50, bothBands), nothingAt(250, bothBands),
	}}
	drawn, err := GenerateFloorHeatmap(floor, HeatmapConfig{Type: HeatmapRSSI, CellSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if got := unheardColumns(drawn.Grid); got != 30 || drawn.Stats != (GridStats{}) {
		t.Errorf("%d columns are unheard with levels %+v, want all 30 and no level", got, drawn.Stats)
	}
	judged, err := DetectFloorDeadZones("s", floor, HeatmapRSSI, DefaultThreshold, nil)
	if err != nil {
		t.Fatal(err)
	}
	if judged.CoverageScore != 0 {
		t.Errorf("score %v, want 0", judged.CoverageScore)
	}
	if stats := calculateFloorStats(floor.Samples); stats.CoverageScore != 0 || stats.DeadPercent != 100 || stats.SignalSamples != 0 {
		t.Errorf("the report counts %+v, want everything dead", stats)
	}
	if _, err = GenerateFloorHeatmap(floor, HeatmapConfig{Type: HeatmapSNR}); !errors.Is(err, ErrMetricUnmeasured) {
		t.Errorf("a map of the margin gives %v, want not measured", err)
	}
	for _, point := range floor.Samples {
		point.Proven = nil
	}
	if _, err = GenerateFloorHeatmap(floor, HeatmapConfig{Type: HeatmapRSSI}); !errors.Is(err, ErrMetricUnmeasured) {
		t.Errorf("without proof the map gives %v, want not measured", err)
	}
}

func TestASilentPlaceHasNoAccessPoints(t *testing.T) {
	t.Parallel()
	points := []*SamplePoint{takenWith(scanAt(50, -50, true, false, 0), bothBands), nothingAt(150, bothBands), nothingAt(250, nil)}
	got := extractSamples(points, string(HeatmapDensity))
	if len(got) != 2 || got[0].Value != 2 || got[1].Value != 0 {
		t.Errorf("the numbers of access points are %+v, want 2 and 0", got)
	}
	if found := extractSamples(points, string(HeatmapInterference)); len(found) != 1 {
		t.Errorf("%d places have a channel in use, want 1", len(found))
	}
}

// wantedAP is on 5 GHz, and so is sameBandAP.
func TestOneAccessPointsMapGoesByTheProof(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		middle *SamplePoint
		dead   bool
	}{
		"nothing heard, its band proven":          {middle: nothingAt(150, wifi.ProvenOn("5 GHz")), dead: true},
		"nothing heard, only the other band":      {middle: nothingAt(150, wifi.ProvenOn("2.4 GHz"))},
		"others heard, its band proven":           {middle: takenWith(scanAt(150, 0, false, true, 0), wifi.ProvenOn("5 GHz")), dead: true},
		"others on its band, nothing is proven":   {middle: takenWith(scanAt(150, 0, true, true, 0), wifi.ProvenOn())},
		"others on its band, proof not recorded":  {middle: takenWith(scanAt(150, 0, true, true, 0), nil), dead: true},
		"others on the other band, not recorded":  {middle: takenWith(scanAt(150, 0, false, true, 0), nil)},
		"entered by hand":                         {middle: enteredByHand()},
		"it was heard where its band is unproven": {middle: takenWith(scanAt(150, -50, false, false, 0), wifi.ProvenOn())},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			floor := &Floor{FloorPlan: &FloorPlan{Width: 300, Height: 100}, Samples: []*SamplePoint{
				takenWith(scanAt(50, -50, true, true, 0), bothBands), tc.middle, takenWith(scanAt(250, -50, true, true, 0), bothBands),
			}}
			view, err := floor.ForBSSID(wantedAP)
			if err != nil {
				t.Fatal(err)
			}
			drawn, err := GenerateFloorHeatmap(view, HeatmapConfig{Type: HeatmapRSSI, CellSize: 10})
			if err != nil {
				t.Fatal(err)
			}
			judged, err := DetectFloorDeadZones("s", view, HeatmapRSSI, DefaultThreshold, nil)
			if err != nil {
				t.Fatal(err)
			}
			if (unheardColumns(drawn.Grid) == 10) != tc.dead || (judged.CoverageScore < 100) != tc.dead {
				t.Errorf("%d columns unheard, score %v; want it dead: %v", unheardColumns(drawn.Grid), judged.CoverageScore, tc.dead)
			}
		})
	}
}

func TestACombinedMapHasTheSilentPlaces(t *testing.T) {
	t.Parallel()
	plan := &FloorPlan{Width: 300, Height: 100, ImageData: "plan"}
	first := &Floor{ID: "a", FloorPlan: plan, Samples: []*SamplePoint{
		takenWith(scanAt(50, -50, false, false, 0), bothBands), nothingAt(150, bothBands), takenWith(scanAt(250, -50, false, false, 0), bothBands),
	}}
	second := &Floor{ID: "b", FloorPlan: plan, Samples: []*SamplePoint{nothingAt(20, bothBands), nothingAt(30, bothBands)}}
	for name, walks := range map[string][]Walk{
		"beside places with a signal": {{Name: "a", Floor: first}, {Name: "b", Floor: second}},
		"alone":                       {{Name: "b", Floor: second}},
	} {
		combined, err := Combine(walks, "")
		if err != nil {
			t.Fatal(err)
		}
		drawn, err := combined.Heatmap(HeatmapConfig{Type: HeatmapRSSI, CellSize: 10}, "")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		judged, err := combined.DetectDeadZones("m", HeatmapRSSI, DefaultThreshold, "")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if drawn.Unheard == nil || judged.CoverageScore == 100 || len(judged.DeadZones) == 0 {
			t.Errorf("%s: unheard %v, score %v, zones %+v; want dead places", name, drawn.Unheard, judged.CoverageScore, judged.DeadZones)
		}
	}
}

func TestAWalkStoresEveryProvenEmptySweep(t *testing.T) {
	t.Parallel()
	proven, unproven := wifi.Sweep{Proven: bothBands}, wifi.Sweep{Proven: wifi.ProvenOn()}
	heard := sweepOf("wlan0", map[string]int{wantedAP: -50})
	heard.Proven = bothBands
	scans := &scanSeries{answers: []wifi.Sweep{proven, proven, heard, heard, {}, unproven}}
	m, id := startedWalk(t, scans)
	capture := &continuousCapture{}
	for x, want := range []int{1, 2, 3, 3, 4, 4} {
		if err := m.captureIfFresh(t.Context(), id, capture, Position{X: x}); err != nil {
			t.Fatal(err)
		}
		if points := storedPoints(t, m, id); len(points) != want {
			t.Errorf("%d points after sweep %d, want %d", len(points), x+1, want)
		}
	}
}

func TestTheReportSaysWhereNothingIsReceived(t *testing.T) {
	t.Parallel()
	heard := func(x int) *SamplePoint { return takenWith(scanAt(x, -50, false, false, 0), bothBands) }
	const (
		row, average, key = "Points Where No Network Is Received", "Average Signal", "No network received"
		nothing           = "No network received Coverage Map: no network is received at any of the 2 measured points"
		notCounted        = "nothing proves that the adapter listened"
		notJudged         = "Coverage could not be judged"
	)
	for name, tc := range map[string]struct {
		points      []*SamplePoint
		has, hasNot []string
	}{
		"heard everywhere": {points: []*SamplePoint{heard(50), heard(250)}, has: []string{average}, hasNot: []string{row, key, notCounted}},
		"silent at one":    {points: []*SamplePoint{heard(50), nothingAt(250, bothBands)}, has: []string{average, row, key, "50%"}, hasNot: []string{notCounted}},
		"silent everywhere": {
			points: []*SamplePoint{nothingAt(50, bothBands), nothingAt(250, bothBands)},
			has:    []string{row, key, nothing}, hasNot: []string{average, " 0 dBm", notCounted, notJudged},
		},
		"one is not proven": {points: []*SamplePoint{heard(50), nothingAt(250, nil)}, has: []string{average, notCounted}, hasNot: []string{row, key}},
		"none is proven":    {points: []*SamplePoint{nothingAt(50, nil), nothingAt(250, nil)}, has: []string{notJudged, notCounted}, hasNot: []string{average, row, " 0 dBm"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := &Survey{ID: "s", Name: "s", Floors: []*Floor{{
				ID: "f", Name: "f", FloorPlan: &FloorPlan{Width: 300, Height: 100}, Samples: tc.points,
			}}}
			options := DefaultReportOptions()
			options.Language, options.IncludeRawData = "en", true
			pdf, err := NewReportGenerator(s, options).Generate()
			if err != nil {
				t.Fatal(err)
			}
			text := strings.Join(strings.Fields(printed(t, pdf)), " ")
			for _, want := range tc.has {
				if !strings.Contains(text, want) {
					t.Errorf("the report lacks %q", want)
				}
			}
			for _, not := range tc.hasNot {
				if strings.Contains(text, not) {
					t.Errorf("the report has %q", not)
				}
			}
			if t.Failed() {
				t.Log(text)
			}
		})
	}
}
