// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// scriptedMeter stands in for iperf3.
type scriptedMeter struct {
	sample   survey.ThroughputSample
	err      error
	server   string
	iface    string
	duration int
	calls    int
}

func (m *scriptedMeter) Measure(
	_ context.Context,
	iface, server string,
	duration int,
) (survey.ThroughputSample, error) {
	m.calls++
	m.iface, m.server, m.duration = iface, server, duration
	return m.sample, m.err
}

// throughputSurvey returns a manager with a radio and a meter, and a survey
// already walking with a target to measure against.
func throughputSurvey(t *testing.T, meter survey.ThroughputMeter) (*survey.Manager, string) {
	t.Helper()

	mgr := mustManager(t, t.TempDir(), &countingScanner{}, nil, meter, nil)
	s, err := mgr.CreateSurvey("throughput", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.SetThroughputTarget(s.ID, "10.44.10.9", new(5)); err != nil {
		t.Fatalf("SetThroughputTarget: %v", err)
	}
	if err := mgr.StartSurvey(s.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	return mgr, s.ID
}

func TestMeasureThroughputStoresTheReadingAtThePoint(t *testing.T) {
	t.Parallel()

	meter := &scriptedMeter{sample: survey.ThroughputSample{DownloadMbps: 221, UploadMbps: 88}}
	mgr, id := throughputSurvey(t, meter)

	got, err := mgr.MeasureThroughput(context.Background(), id, 120, 240)
	if err != nil {
		t.Fatalf("MeasureThroughput: %v", err)
	}
	if got.DownloadMbps != 221 || got.UploadMbps != 88 {
		t.Errorf("sample = %+v, want the meter's reading", got)
	}
	if meter.server != "10.44.10.9" {
		t.Errorf("measured against %q, want the survey's target", meter.server)
	}
	// The survey's own adapter, not whatever the host would route over. On a
	// machine with ethernet as well, an unbound test measures the wire and the
	// throughput layer reports a Wi-Fi number that was never Wi-Fi.
	if meter.iface != "en0" {
		t.Errorf("measured over %q, want the survey's interface en0", meter.iface)
	}
	// The AP the link runs over is what makes a throughput reading comparable
	// with the passive points around it; without it the layer is a set of
	// numbers with no radio behind them.
	if got.BSSID == "" || got.RSSI == 0 {
		t.Errorf("reading carries no association: %+v", got)
	}

	s, err := mgr.GetSurvey(id)
	if err != nil {
		t.Fatalf("GetSurvey: %v", err)
	}
	points := s.GetAllSamples()
	if len(points) != 1 {
		t.Fatalf("%d points stored, want 1", len(points))
	}
	if points[0].X != 120 || points[0].Y != 240 {
		t.Errorf("point at (%d,%d), want (120,240)", points[0].X, points[0].Y)
	}
	if points[0].Interpolated {
		t.Error("a throughput reading is taken standing still; it is not interpolated")
	}
	if _, ok := points[0].SampleData.(*survey.ThroughputSample); !ok {
		t.Errorf("stored %T, want a throughput sample", points[0].SampleData)
	}
}

func TestMeasureThroughputWithoutATarget(t *testing.T) {
	t.Parallel()

	mgr, id := startedSurvey(t, &countingScanner{})
	// A throughput test is against something. Without a server there is no
	// measurement to make, and the operator has to be told which of the two
	// missing things it is.
	if _, err := mgr.MeasureThroughput(context.Background(), id, 1, 1); !errors.Is(err, survey.ErrNoThroughputTarget) {
		t.Fatalf("without a target = %v, want ErrNoThroughputTarget", err)
	}
}

func TestMeasureThroughputWithoutAMeter(t *testing.T) {
	t.Parallel()

	mgr := mustManager(t, t.TempDir(), &countingScanner{}, nil, nil, nil)
	s, _ := mgr.CreateSurvey("no meter", "", "en0", survey.TypePassive)
	_ = mgr.SetThroughputTarget(s.ID, "10.44.10.9", new(5))
	_ = mgr.StartSurvey(s.ID)

	if _, err := mgr.MeasureThroughput(context.Background(), s.ID, 1, 1); !errors.Is(err, survey.ErrNoThroughputMeter) {
		t.Fatalf("without a meter = %v, want ErrNoThroughputMeter", err)
	}
}

func TestAFailedMeasurementStoresAnAttemptedPoint(t *testing.T) {
	t.Parallel()

	meter := &scriptedMeter{err: errors.New("the server is busy running a test")}
	mgr, id := throughputSurvey(t, meter)

	if _, err := mgr.MeasureThroughput(context.Background(), id, 1, 1); err == nil {
		t.Fatal("want the meter's error")
	}
	// The operator stood here and the survey tried. A map that drops the
	// attempt cannot tell a place nobody measured from a place where the
	// measurement failed, and those are different facts about a floor
	// (ADR-0009). What it must not do is invent a number for it.
	s, _ := mgr.GetSurvey(id)
	points := s.GetAllSamples()
	if len(points) != 1 {
		t.Fatalf("%d points stored for a failed measurement, want 1", len(points))
	}
	if points[0].Failed == nil {
		t.Fatal("the point does not record that a measurement was attempted here")
	}
	if !strings.Contains(points[0].Failed.Reason, "busy running a test") {
		t.Errorf("Reason = %q, want the meter's reason", points[0].Failed.Reason)
	}
	if points[0].Failed.Kind != "throughput" {
		t.Errorf("Kind = %q, want the measurement that was tried", points[0].Failed.Kind)
	}
	if points[0].SampleData != nil {
		t.Errorf("attempted point carries %T, want no reading at all", points[0].SampleData)
	}
}

func TestAnAttemptedPointFeedsNoLayer(t *testing.T) {
	t.Parallel()

	meter := &scriptedMeter{err: errors.New("connection refused")}
	mgr, id := throughputSurvey(t, meter)
	if _, err := mgr.MeasureThroughput(context.Background(), id, 40, 40); err == nil {
		t.Fatal("want the meter's error")
	}
	// One real reading so the layers have something to draw; the attempt must
	// not join it.
	meter.err = nil
	meter.sample = survey.ThroughputSample{DownloadMbps: 180}
	if _, err := mgr.MeasureThroughput(context.Background(), id, 300, 300); err != nil {
		t.Fatalf("MeasureThroughput: %v", err)
	}

	s, _ := mgr.GetSurvey(id)
	for _, metric := range []string{
		string(survey.HeatmapDownload), string(survey.HeatmapRSSI), string(survey.HeatmapSNR),
	} {
		values := survey.ExtractSamplesFromSurvey(s, metric)
		for _, v := range values {
			if v.Point.X == 40 && v.Point.Y == 40 {
				t.Errorf("%s layer drew a value at the attempted point: %+v", metric, v)
			}
		}
	}
}

func TestAnAttemptedPointSurvivesAReload(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	meter := &scriptedMeter{err: errors.New("no route to host")}
	mgr := mustManager(t, dir, &countingScanner{}, nil, meter, nil)
	s, err := mgr.CreateSurvey("attempted", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.SetThroughputTarget(s.ID, "10.44.10.9", new(5)); err != nil {
		t.Fatalf("SetThroughputTarget: %v", err)
	}
	if err := mgr.StartSurvey(s.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	if _, err := mgr.MeasureThroughput(context.Background(), s.ID, 77, 88); err == nil {
		t.Fatal("want the meter's error")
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
		t.Fatalf("GetSurvey: %v", err)
	}
	points := after.GetAllSamples()
	if len(points) != 1 {
		t.Fatalf("%d points after reload, want 1", len(points))
	}
	if points[0].X != 77 || points[0].Y != 88 {
		t.Errorf("attempt at (%d,%d), want (77,88)", points[0].X, points[0].Y)
	}
	if points[0].Failed == nil || !strings.Contains(points[0].Failed.Reason, "no route to host") {
		t.Errorf("Failed = %+v after reload, want the reason it was stored with", points[0].Failed)
	}
	if points[0].Failed != nil && points[0].Failed.Kind != "throughput" {
		t.Errorf("Kind = %q after reload, want throughput", points[0].Failed.Kind)
	}
	if points[0].SampleData != nil {
		t.Errorf("reloaded attempt carries %T, want no reading", points[0].SampleData)
	}
}

func TestThroughputTargetSurvivesAReload(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	mgr := mustManager(t, dir, &countingScanner{}, nil, nil, nil)
	s, _ := mgr.CreateSurvey("target", "", "en0", survey.TypePassive)
	if err := mgr.SetThroughputTarget(s.ID, "10.44.10.9", new(12)); err != nil {
		t.Fatalf("SetThroughputTarget: %v", err)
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
		t.Fatalf("GetSurvey: %v", err)
	}
	if after.IperfServer != "10.44.10.9" || after.TestDuration != 12 {
		t.Errorf("target after reload = %q/%ds, want 10.44.10.9/12s",
			after.IperfServer, after.TestDuration)
	}
}

var _ = wifi.ScannedNetwork{}

// TestThroughputReadingsSurviveAReload is the same defect migration 00002 fixed
// for active samples: the point's kind was recorded and its payload was not, so
// every throughput measurement came back from the store empty. A real
// three-point active survey on this Mac reloaded with three points holding
// nothing — the rates, and the AP they ran over, were gone.
func TestThroughputReadingsSurviveAReload(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	meter := &scriptedMeter{sample: survey.ThroughputSample{DownloadMbps: 272.1, UploadMbps: 288.2}}
	mgr := mustManager(t, dir, &countingScanner{}, nil, meter, nil)
	s, err := mgr.CreateSurvey("reloaded", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.SetThroughputTarget(s.ID, "10.44.30.30", new(4)); err != nil {
		t.Fatalf("SetThroughputTarget: %v", err)
	}
	if err := mgr.StartSurvey(s.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	if _, err := mgr.MeasureThroughput(context.Background(), s.ID, 700, 400); err != nil {
		t.Fatalf("MeasureThroughput: %v", err)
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
		t.Fatalf("GetSurvey: %v", err)
	}

	points := after.GetAllSamples()
	if len(points) != 1 {
		t.Fatalf("%d points after reload, want 1", len(points))
	}
	stored, ok := points[0].SampleData.(*survey.ThroughputSample)
	if !ok {
		t.Fatalf("point holds %T after reload, want a throughput sample", points[0].SampleData)
	}
	if stored.DownloadMbps != 272.1 || stored.UploadMbps != 288.2 {
		t.Errorf("rates after reload = %v/%v, want 272.1/288.2",
			stored.DownloadMbps, stored.UploadMbps)
	}
	// The association is what makes the reading comparable with the passive
	// points around it, so it has to survive too.
	if stored.BSSID != "aa:bb:cc:00:00:01" {
		t.Errorf("association after reload = %q, want the AP the link ran over", stored.BSSID)
	}
}

// TestAMeasurementIsKeptEvenWhenItsAPCannotBeNamed covers the deliberate
// asymmetry between the rate and its label.
//
// The rate is the measurement; the AP it ran over is how it is compared with
// the passive points around it. A host that cannot report an association —
// Windows always, a laptop between roams sometimes — still measured a real
// rate, and refusing to store it because the tag is missing would lose the
// measurement over its label.
func TestAMeasurementIsKeptEvenWhenItsAPCannotBeNamed(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		scanner survey.Scanner
	}{
		{"the radio failed", &failingScanner{err: errors.New("capture: no Wi-Fi interface")}},
		{"the host is not associated", &unassociatedScanner{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			meter := &scriptedMeter{sample: survey.ThroughputSample{DownloadMbps: 180}}
			mgr := mustManager(t, t.TempDir(), tc.scanner, nil, meter, nil)
			s, err := mgr.CreateSurvey("untagged", "", "en0", survey.TypePassive)
			if err != nil {
				t.Fatalf("CreateSurvey: %v", err)
			}
			if err := mgr.SetThroughputTarget(s.ID, "10.44.30.30", new(4)); err != nil {
				t.Fatalf("SetThroughputTarget: %v", err)
			}
			if err := mgr.StartSurvey(s.ID); err != nil {
				t.Fatalf("StartSurvey: %v", err)
			}

			got, err := mgr.MeasureThroughput(context.Background(), s.ID, 40, 40)
			if err != nil {
				t.Fatalf("MeasureThroughput: %v", err)
			}
			if got.DownloadMbps != 180 {
				t.Errorf("rate = %v, want the 180 that was measured", got.DownloadMbps)
			}
			if got.BSSID != "" {
				t.Errorf("an AP was named where none could be: %q", got.BSSID)
			}
		})
	}
}

// unassociatedScanner sees an airspace it is not joined to, which is the
// ordinary state of a survey laptop walking someone else's building.
type unassociatedScanner struct{}

func (unassociatedScanner) Scan(context.Context) (wifi.Sweep, error) {
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{SSID: "guest", BSSID: "aa:bb:cc:00:00:09", Signal: -66, Channel: 11, Frequency: 2462},
	}}, nil
}

// A duration is how long the handler goroutine runs iperf3 for, twice. An
// unbounded one is a caller holding the server for as long as it likes, so the
// bound belongs at the point the value is accepted, not where it is used.
func TestSetThroughputTargetRejectsAnOutOfRangeDuration(t *testing.T) {
	t.Parallel()

	mgr := mustManager(t, t.TempDir(), &countingScanner{}, nil, &scriptedMeter{}, nil)
	s, err := mgr.CreateSurvey("throughput", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}

	for _, durationSec := range []int{999999, 61, -1} {
		if err := mgr.SetThroughputTarget(s.ID, "host", new(durationSec)); !errors.Is(
			err, survey.ErrInvalidTestDuration,
		) {
			t.Errorf("SetThroughputTarget(%d s) = %v, want ErrInvalidTestDuration", durationSec, err)
		}
	}

	got, err := mgr.GetSurvey(s.ID)
	if err != nil {
		t.Fatalf("GetSurvey: %v", err)
	}
	if got.TestDuration != 0 {
		t.Errorf("stored duration %d s, want the survey left untouched", got.TestDuration)
	}
	if got.IperfServer != "" {
		t.Errorf("stored server %q, want the survey left untouched", got.IperfServer)
	}
}

// Zero is the one value outside the range that is not an error: it is what the
// UI sends, and it means "whatever the default is".
func TestMeasureThroughputRunsTheDefaultDurationWhenNoneIsSet(t *testing.T) {
	t.Parallel()

	meter := &scriptedMeter{sample: survey.ThroughputSample{DownloadMbps: 100}}
	mgr := mustManager(t, t.TempDir(), &countingScanner{}, nil, meter, nil)
	s, err := mgr.CreateSurvey("throughput", "", "en0", survey.TypePassive)
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err := mgr.SetThroughputTarget(s.ID, "10.44.10.9", new(0)); err != nil {
		t.Fatalf("SetThroughputTarget: %v", err)
	}
	if err := mgr.StartSurvey(s.ID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}

	if _, err := mgr.MeasureThroughput(context.Background(), s.ID, 1, 1); err != nil {
		t.Fatalf("MeasureThroughput: %v", err)
	}
	// The single default, defined once in survey.go.
	if meter.duration != 5 {
		t.Errorf("ran iperf3 for %d s, want the 5 s default", meter.duration)
	}
}

// Naming another server says nothing about how long to measure.
func TestSetThroughputTargetKeepsTheDurationItIsNotGiven(t *testing.T) {
	mgr, id := throughputSurvey(t, &scriptedMeter{})
	if err := mgr.SetThroughputTarget(id, "10.44.10.9", new(12)); err != nil {
		t.Fatal(err)
	}
	if err := mgr.SetThroughputTarget(id, "10.44.30.30", nil); err != nil {
		t.Fatal(err)
	}
	got, err := mgr.GetSurvey(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.IperfServer != "10.44.30.30" || got.TestDuration != 12 {
		t.Errorf("target = %q for %d s, want the new server and the 12 s it had", got.IperfServer, got.TestDuration)
	}
}
