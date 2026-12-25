package survey_test

// report_ap_table_test.go pins the per-floor access point table (T-C23): the
// PRD's MVP report is "coverage maps + AP table + summary", and the report had
// no AP table. The assertions read the rows out of the PDF Generate produced.

import (
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/pdftest"
)

func passivePoint(x int, nets ...*wifi.ScannedNetwork) *survey.SamplePoint {
	return &survey.SamplePoint{
		X: x, Y: x, Timestamp: time.Now(),
		SampleData: &survey.PassiveSample{Networks: nets},
	}
}

func TestReportListsEveryAccessPointHeardOnTheFloor(t *testing.T) {
	const (
		corp24 = "aa:bb:cc:00:00:01"
		corp5  = "aa:bb:cc:00:00:02"
		hidden = "aa:bb:cc:00:00:03"
	)
	a := func(signal int) *wifi.ScannedNetwork {
		return &wifi.ScannedNetwork{
			BSSID: corp24, SSID: "Corp", Signal: signal, Channel: 6, Frequency: 2437, ChannelWidth: 20,
		}
	}
	b := func(signal int) *wifi.ScannedNetwork {
		return &wifi.ScannedNetwork{
			BSSID: corp5, SSID: "Corp", Signal: signal, Channel: 36, Frequency: 5180, ChannelWidth: 80,
		}
	}
	c := &wifi.ScannedNetwork{BSSID: hidden, Signal: -81, Channel: 1, Frequency: 5955}

	floor := &survey.Floor{
		ID: "floor-1", Name: "Ground", Level: 0,
		Samples: []*survey.SamplePoint{
			passivePoint(10, a(-50), b(-72)),
			// The same BSSID twice in one scan is one point heard, at its best.
			passivePoint(20, a(-60), b(-58), b(-80)),
			passivePoint(30, a(-70), c),
			passivePoint(40, a(-65)),
		},
	}
	s := &survey.Survey{
		ID: "s", Name: "AP table", Status: survey.StatusCompleted,
		CreatedAt: time.Now(), Floors: []*survey.Floor{floor},
	}

	pdf, err := survey.NewReportGenerator(s, survey.DefaultReportOptions()).Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	text := strings.Join(pdftest.Text(t, pdf), "\n")

	// One row per BSSID, most-heard first:
	// BSSID, SSID, band, channel, width, samples, best, median.
	rows := [][]string{
		{corp24, "Corp", "2.4 GHz", "6", "20", "4", "-50", "-63"},
		{corp5, "Corp", "5 GHz", "36", "80", "2", "-58", "-65"},
		{hidden, "-", "6 GHz", "1", "-", "1", "-81", "-81"},
	}
	header := strings.Join([]string{
		"BSSID", "SSID", "Band", "Channel", "Width", "Samples", "Best RSSI", "Median RSSI",
	}, "\n") + "\n"
	want := header
	for _, row := range rows {
		want += strings.Join(row, "\n") + "\n"
	}
	if !strings.Contains(text, want) {
		t.Errorf("report has no AP table matching\n%s\nprinted text:\n%s", want, text)
	}
}

// The channel list counts access points, not how often each was heard, keeps
// the bands apart, and prints the same report the same way every time.
func TestReportCountsTheAccessPointsOfAChannel(t *testing.T) {
	t.Parallel()
	ap := func(bssid string, channel, frequency int) *wifi.ScannedNetwork {
		return &wifi.ScannedNetwork{BSSID: bssid, Signal: -50, Channel: channel, Frequency: frequency}
	}
	nets := []*wifi.ScannedNetwork{
		ap("aa:bb:cc:00:00:01", 1, 2412), ap("aa:bb:cc:00:00:02", 1, 5955), ap("aa:bb:cc:00:00:03", 6, 2437),
		ap("aa:bb:cc:00:00:04", 36, 5180), ap("aa:bb:cc:00:00:05", 36, 5180), ap("aa:bb:cc:00:00:06", 40, 5200),
		ap("aa:bb:cc:00:00:07", 44, 5220),
	}
	floor := &survey.Floor{ID: "f", Name: "Ground", Samples: []*survey.SamplePoint{
		passivePoint(10, nets...), passivePoint(20, nets...), passivePoint(30, nets[0]),
	}}
	s := &survey.Survey{ID: "s", Name: "Channels", CreatedAt: time.Now(), Floors: []*survey.Floor{floor}}
	want := strings.Join([]string{
		"Wi-Fi Channels Detected",
		"Channel 36 (5 GHz): 2 access points",
		"Channel 1 (2.4 GHz): 1 access point",
		"Channel 6 (2.4 GHz): 1 access point",
		"Channel 40 (5 GHz): 1 access point",
		"Channel 44 (5 GHz): 1 access point",
		"Access Points Heard",
	}, "\n")
	for range 10 {
		pdf, err := survey.NewReportGenerator(s, survey.DefaultReportOptions()).Generate()
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		if text := strings.NewReplacer(`\(`, "(", `\)`, ")").Replace(reportText(t, pdf)); !strings.Contains(text, want) {
			t.Fatalf("the report has no channel list\n%s\nprinted text:\n%s", want, text)
		}
	}
}
