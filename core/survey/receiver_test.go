// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// swappedScanner is a host whose adapter is changed between two sweeps.
type swappedScanner struct{ receivers []wifi.Receiver }

func (s *swappedScanner) Scan(context.Context) (wifi.Sweep, error) {
	receiver := s.receivers[0]
	s.receivers = s.receivers[1:]
	networks := airspace()
	networks[0].Associated = true
	return wifi.Sweep{Networks: networks, Receiver: receiver}, nil
}

type fixedMeter struct{}

func (fixedMeter) Measure(context.Context, string, string, int) (survey.ThroughputSample, error) {
	return survey.ThroughputSample{DownloadMbps: 100}, nil
}

func TestAReadingKeepsTheReceiverItWasTakenWith(t *testing.T) {
	t.Parallel()
	first := wifi.Receiver{
		Name: "wlan0", Model: "Intel Corporation Wi-Fi 7 BE200", Mode: "scan", Driver: "iwlwifi",
		DriverVersion: "7.0.1", Firmware: "98", HardwareAddr: "00:11:22:33:44:55",
	}
	updated := first
	updated.Firmware = "99"
	other := wifi.Receiver{Name: "wlan0", Model: "USB 7392:a611", Mode: "monitor"}

	dir := t.TempDir()
	mgr := mustManager(t, dir, &swappedScanner{receivers: []wifi.Receiver{first, first, updated, {}, other}}, nil, fixedMeter{}, nil)
	walk, err := mgr.CreateSurvey("Walk", "", "wlan0", survey.TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err := mgr.SetThroughputTarget(walk.ID, "192.0.2.1", nil); err != nil {
		t.Fatal(err)
	}
	if err := mgr.StartSurvey(walk.ID); err != nil {
		t.Fatal(err)
	}
	for x := range 4 {
		if _, err := mgr.CapturePoint(t.Context(), walk.ID, x, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mgr.MeasureThroughput(t.Context(), walk.ID, 4, 0); err != nil {
		t.Fatal(err)
	}
	if err := mgr.AddSample(walk.ID, 5, 0, &survey.PassiveSample{}); err != nil {
		t.Fatal(err)
	}
	// Rewrites the whole survey, with every point in it.
	if err := mgr.SetThroughputTarget(walk.ID, "192.0.2.2", nil); err != nil {
		t.Fatal(err)
	}

	reopened := mustManager(t, dir, nil, nil, nil, nil)
	if err := reopened.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := reopened.GetSurvey(walk.ID)
	if err != nil {
		t.Fatal(err)
	}
	samples := reloaded.GetActiveFloor().Samples
	want := []*wifi.Receiver{&first, &first, &updated, nil, &other, nil}
	if len(samples) != len(want) {
		t.Fatalf("%d points, want %d", len(samples), len(want))
	}
	for i, sample := range samples {
		switch {
		case want[i] == nil && sample.Receiver != nil:
			t.Errorf("point %d has the receiver %+v, though none was recorded", i, *sample.Receiver)
		case want[i] != nil && (sample.Receiver == nil || *sample.Receiver != *want[i]):
			t.Errorf("point %d has the receiver %+v, want %+v", i, sample.Receiver, *want[i])
		}
	}

	encoded, err := json.Marshal(reloaded)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), first.HardwareAddr) {
		t.Error("the survey's JSON hands out the adapter's hardware address")
	}
}

func TestDeletingASurveyDeletesItsReceivers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mgr := mustManager(t, dir, &swappedScanner{receivers: []wifi.Receiver{{HardwareAddr: "00:11:22:33:44:55"}}}, nil, nil, nil)
	walk, err := mgr.CreateSurvey("Walk", "", "", survey.TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err := mgr.StartSurvey(walk.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.CapturePoint(t.Context(), walk.ID, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := mgr.DeleteSurvey(walk.ID); err != nil {
		t.Fatal(err)
	}
	if err := mgr.Close(); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "surveys.db")+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	var left int
	if err := conn.QueryRowContext(t.Context(), "SELECT count(*) FROM receivers").Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d receivers are left of a deleted survey", left)
	}
}
