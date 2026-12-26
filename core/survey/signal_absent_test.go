package survey_test

import (
	"errors"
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
