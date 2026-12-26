package survey_test

import (
	"errors"
	"math"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func throughputPoint(x, signal int) *survey.SamplePoint {
	return &survey.SamplePoint{X: x, Y: x, SampleData: &survey.ThroughputSample{RSSI: signal, DownloadMbps: 90}}
}

// A throughput test cannot always name the network it ran over (Windows never
// says), and is then stored without a signal. That is no reading of 0 dBm,
// which would be the best coverage there is.
func TestAThroughputTestWithoutASignalIsNoCoverage(t *testing.T) {
	t.Parallel()
	floor := &survey.Floor{ID: "f", FloorPlan: &survey.FloorPlan{Width: 100, Height: 100}}
	for x := 10; x <= 60; x += 10 {
		floor.Samples = append(floor.Samples, throughputPoint(x, 0))
	}
	s := &survey.Survey{ID: "s", Floors: []*survey.Floor{floor}}

	if _, err := survey.GenerateFloorHeatmap(floor, survey.HeatmapConfig{Type: survey.HeatmapRSSI}); !errors.Is(err, survey.ErrMetricUnmeasured) {
		t.Errorf("the signal map: got %v, want %v", err, survey.ErrMetricUnmeasured)
	}
	if _, err := survey.DetectDeadZones(s, survey.HeatmapRSSI, survey.DefaultThreshold, nil); !errors.Is(err, survey.ErrMetricUnmeasured) {
		t.Errorf("the dead zones: got %v, want %v", err, survey.ErrMetricUnmeasured)
	}
	if _, err := survey.GenerateFloorHeatmap(floor, survey.HeatmapConfig{Type: survey.HeatmapDownload}); err != nil {
		t.Errorf("the throughput map: %v", err)
	}
	if stats := survey.ExportCalculateSurveyStats(floor.Samples); stats != (survey.SurveyStats{TotalSamples: 6}) {
		t.Errorf("statistics of no signal at all: %+v", stats)
	}
}

// The average is that of the signals, whoever measured them, and not of the
// points.
func TestStatisticsAreOfThePointsThatMeasuredASignal(t *testing.T) {
	t.Parallel()
	stats := survey.ExportCalculateSurveyStats([]*survey.SamplePoint{
		passivePoint(10, &wifi.ScannedNetwork{Signal: -60}),
		throughputPoint(20, -80),
		throughputPoint(30, 0),
		throughputPoint(40, 0),
	})
	want := survey.SurveyStats{
		TotalSamples: 4, SignalSamples: 2, AvgRSSI: -70, MinRSSI: -80, MaxRSSI: -60,
		CoverageScore: 50, WeakAreas: 1, GoodPercent: 50, PoorPercent: 50,
	}
	if stats != want {
		t.Errorf("got  %+v\nwant %+v", stats, want)
	}
}

// A scan can list a network without its signal. It is not the strongest one
// there, and the others at that point still count.
func TestANetworkWithoutASignalHidesNoOther(t *testing.T) {
	t.Parallel()
	mixed := func() []*wifi.ScannedNetwork {
		return []*wifi.ScannedNetwork{
			{BSSID: "aa:bb:cc:00:00:01", Signal: 0, SNR: 90, Channel: 1, Frequency: 2412},
			{BSSID: "aa:bb:cc:00:00:02", Signal: -70, SNR: 20, Channel: 6, Frequency: 2437},
			{BSSID: "aa:bb:cc:00:00:03", Signal: -60, SNR: 30, Channel: 36, Frequency: 5180},
		}
	}
	taken := &survey.PassiveSample{Networks: mixed()}
	taken.CalculateAggregations()
	for name, sample := range map[string]*survey.PassiveSample{"as listed": {Networks: mixed()}, "as stored": taken} {
		points := []*survey.SamplePoint{{X: 10, Y: 10, SampleData: sample}, {X: 90, Y: 90, SampleData: sample}}
		floor := &survey.Floor{ID: "f", FloorPlan: &survey.FloorPlan{Width: 100, Height: 100}, Samples: points}
		for metric, want := range map[survey.HeatmapType]float64{survey.HeatmapRSSI: -60, survey.HeatmapSNR: 30} {
			result, err := survey.GenerateFloorHeatmap(floor, survey.HeatmapConfig{Type: metric})
			if err != nil {
				t.Errorf("%s, %s: %v", name, metric, err)
				continue
			}
			if result.SampleCount != 2 || math.Abs(result.Stats.Min-want) > 0.01 || math.Abs(result.Stats.Max-want) > 0.01 {
				t.Errorf("%s, %s: %d points from %v to %v, want 2 at %v",
					name, metric, result.SampleCount, result.Stats.Min, result.Stats.Max, want)
			}
		}
		stats := survey.ExportCalculateSurveyStats(points)
		if stats.SignalSamples != 2 || stats.AvgRSSI != -60 || stats.MaxRSSI != -60 {
			t.Errorf("%s: statistics %+v, want 2 points at -60 dBm", name, stats)
		}
	}
	if taken.UniqueBSSIDs != 2 || taken.CoChannelAPs != 1 || taken.Networks[0].Signal != -60 {
		t.Errorf("the stored sample is %+v, the first network %+v", taken, taken.Networks[0])
	}
}
