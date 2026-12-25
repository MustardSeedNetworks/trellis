// SPDX-License-Identifier: BUSL-1.1

//go:build e2e

package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// captureHost returns scripted radios for the Playwright suite.
//
// The suite drives trellisd as it ships, but the runners that execute it have
// no Wi-Fi adapter, and the Mac that runs it locally withholds every identifier
// from a process outside the entitled bundle. A walk cannot be exercised end to
// end against either, so this build tag substitutes the one component the
// machine cannot supply and leaves everything downstream of it — the survey
// store, the adapter approvals, the handlers, the heatmap — as the real thing.
// It is a compile-time choice rather than a runtime switch so the shipping
// binary carries no knob that only a test would ever set.
func captureHost() captureadapter.Host {
	return &scriptedRadios{scanner: &scriptedScanner{}}
}

// scriptedRadios is a host with five adapters, each readable in both modes
// whatever the OS running the suite: wlan0 is found automatically and the rest
// need approval. Approvals persist in the daemon both browsers share, so each
// browser project has two of its own: one per attempt, a first run and its
// retry, so a retry never meets an adapter its first attempt approved.
//
// Every adapter answers with the one scriptedScanner: its shared counter is
// what keeps parallel walks storing points, and a fresh one per choice would
// restart the cycle under a walk in progress.
type scriptedRadios struct {
	scanner *scriptedScanner
}

func (*scriptedRadios) Adapters() ([]capture.Adapter, error) {
	modes := []capture.Mode{capture.ModeScan, capture.ModeMonitor}
	return []capture.Adapter{
		{Name: "wlan0", Label: "wlan0", AutoDetected: true, Modes: modes},
		{Name: "wlan1", Label: "wlan1", Modes: modes},
		{Name: "wlan2", Label: "wlan2", Modes: modes},
		{Name: "wlan3", Label: "wlan3", Modes: modes},
		{Name: "wlan4", Label: "wlan4", Modes: modes},
	}, nil
}

func (*scriptedRadios) RequireCapabilities(capture.Mode) error { return nil }

func (r *scriptedRadios) Open(string, capture.Mode) (survey.Scanner, error) {
	return r.scanner, nil
}

// newThroughputMeter returns a scripted iperf3 for the Playwright suite.
//
// Same reasoning as the scripted radio: the runners have no iperf3 server to
// measure against, and a real test would take ten seconds per point in each of
// two browsers. This substitutes the one component the machine cannot supply
// and leaves the survey store, the handlers and the heatmap as the real thing.
func newThroughputMeter() survey.ThroughputMeter {
	return scriptedMeter{}
}

// scriptedMeter answers with a fixed pair of rates. They are deliberately
// different from each other: a spec asserting on one would pass against a
// component that reported the same number for both.
type scriptedMeter struct{}

// unreachableTarget is the server a spec names when it wants the measurement
// to fail. A real host that refuses the connection would do the same thing;
// naming one keeps the failure inside the meter, which is the only component
// the runner cannot supply, rather than faking it further up.
const unreachableTarget = "unreachable.invalid"

func (scriptedMeter) Measure(
	ctx context.Context,
	_, server string,
	_ int,
) (survey.ThroughputSample, error) {
	if err := ctx.Err(); err != nil {
		return survey.ThroughputSample{}, err
	}
	if server == unreachableTarget {
		return survey.ThroughputSample{}, fmt.Errorf("dial %s: connection refused", server)
	}
	return survey.ThroughputSample{DownloadMbps: 221.4, UploadMbps: 88.2}, nil
}

// scriptedScanner answers every scan with the same three BSSs, one of which
// weakens on each call and then recovers, cycling through four levels. A
// perfectly flat field is a degenerate heatmap with an empty colour range; a
// field with some variation is the picture an operator would expect from three
// points on a floor.
//
// The fade cycles rather than accumulates because the counter is shared by
// every survey the daemon serves. Two browser projects walking in parallel
// drove an earlier version past the store's -110 dBm floor by the twelfth scan,
// and every capture after that was refused.
type scriptedScanner struct {
	scans atomic.Int64
}

// fadePerScanDBm is how much the walked-away-from AP loses per capture, and
// fadeSteps how many captures it fades for before the cycle restarts. The
// weakest level, -66 dBm, stays above the default -75 dBm dead-zone floor so a
// walk reads as covered until the threshold is raised.
//
// labNoiseFloorDBm puts that AP's margin inside the SNR analysis range at every
// step: 39, 33, 27, 21 dB, under the 40 dB ceiling and over the 20 dB default.
// A walk's three captures land on whichever steps the shared counter gives
// them, so a spec raising the threshold to its ceiling has to find a gap at
// every point whatever the phase. At -95 dBm the peak was 47 dB, and a walk
// that drew only the top two steps read as covered at 40 (trellis#915).
const (
	fadePerScanDBm   = 6
	fadeSteps        = 4
	labNoiseFloorDBm = -87
	// hiddenSteps is a second cycle, on the unnamed BSS, of a length coprime
	// with fadeSteps. A continuous walk stores a sweep only when it differs
	// from the walk's previous one, and every walk shares this counter: with
	// four walks scanning in turn, each one drew the same fade step on every
	// scan and stopped storing points. Together the two cycles repeat only
	// every twelve scans.
	hiddenSteps = 3
	// Busy enough to be a real reading, quiet enough that the live view's
	// verdict is decided by the SNR the fade drives rather than by congestion.
	scriptedUtilizationPercent = 18
)

func (s *scriptedScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	scan := s.scans.Add(1) - 1
	fade := int(scan%fadeSteps) * fadePerScanDBm
	hiddenFade := int(scan % hiddenSteps)
	seen := time.Now().UTC()
	// One BSS is associated and advertises a BSS Load element: the live view
	// reads the connection and the channel it sits on, and a scripted airspace
	// where nothing is joined could only ever exercise its unassociated branch.
	utilization := scriptedUtilizationPercent
	return wifi.Sweep{Networks: []wifi.ScannedNetwork{
		{SSID: "Trellis Lab", BSSID: "02:00:00:00:00:01", Signal: -48 - fade,
			Channel: 36, Frequency: 5180, Security: "WPA3", ChannelWidth: 80,
			NoiseFloor: labNoiseFloorDBm, SNR: -48 - fade - labNoiseFloorDBm, HTMode: "VHT80", LastSeen: seen,
			Associated: true, ChannelUtilization: &utilization},
		{SSID: "Trellis Lab", BSSID: "02:00:00:00:00:02", Signal: -62,
			Channel: 6, Frequency: 2437, Security: "WPA2", ChannelWidth: 20,
			NoiseFloor: -95, SNR: 33, HTMode: "HT20", LastSeen: seen},
		// Heard without a noise figure, as every nl80211 scan and Native Wifi
		// BSS is: no floor and no SNR (#600). It is never the strongest, so
		// the survey's SNR layer is still decided by the measured APs above.
		{SSID: "", BSSID: "02:00:00:00:00:03", Signal: -79 - hiddenFade,
			Channel: 100, Frequency: 5500, Security: "WPA2", ChannelWidth: 40,
			HTMode: "HT40", IsDFS: true, LastSeen: seen},
	}, Receiver: wifi.Receiver{Name: "lab0", Model: "Scripted radio", Mode: string(capture.ModeScan)}}, nil
}
