// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/nl80211"
)

// TestNetworkFromBSS covers the mapping that turns one kernel BSS into
// Trellis's scan model. It is the Linux capture code that can be tested without
// a radio, and it is where a survey's every value comes from.
func TestNetworkFromBSS(t *testing.T) {
	t.Parallel()

	bssid := net.HardwareAddr{0x24, 0x5a, 0x4c, 0x00, 0x00, 0xc8}
	seen := time.Date(2026, 9, 4, 12, 0, 0, 0, time.UTC)

	t.Run("reads a BSS the kernel reported", func(t *testing.T) {
		t.Parallel()

		got, ok := networkFromBSS(nl80211.BSS{
			BSSID:        bssid,
			FreqMHz:      5180,
			SignalMBm:    -50 * mBmPerDBm,
			HasSignalMBm: true,
			Capability:   capabilityPrivacy,
			IEs: append(append(
				ie(elemSSID, 'l', 'a', 'b'),
				ie(elemBSSLoad, 0x04, 0x00, 128, 0x00, 0x00)...),
				rsnIE(akmSAE, akmPSK)...),
		}, seen)
		if !ok {
			t.Fatal("networkFromBSS skipped a complete BSS")
		}
		if got.BSSID != bssid.String() {
			t.Errorf("bssid = %q, want %q", got.BSSID, bssid.String())
		}
		if got.SSID != "lab" {
			t.Errorf("ssid = %q, want lab", got.SSID)
		}
		if got.Signal != -50 {
			t.Errorf("signal = %d dBm, want -50", got.Signal)
		}
		if got.Channel != 36 || got.Frequency != 5180 {
			t.Errorf("channel/frequency = %d/%d, want 36/5180", got.Channel, got.Frequency)
		}
		if got.Security != "WPA3" {
			t.Errorf("security = %q, want WPA3", got.Security)
		}
		if got.ChannelWidth != width20MHz || got.HTMode != "HT20" {
			t.Errorf("width/mode = %d/%q, want 20/HT20", got.ChannelWidth, got.HTMode)
		}
		// nl80211 reports no noise with a scan, so there is no floor to derive
		// SNR from and both stay absent rather than assumed (#600).
		if got.NoiseFloor != 0 || got.SNR != 0 {
			t.Errorf("noise/snr = %d dBm/%d dB, want both absent (0)", got.NoiseFloor, got.SNR)
		}
		if got.ChannelUtilization == nil || *got.ChannelUtilization != 50 {
			t.Errorf("utilization = %v, want 50%%", got.ChannelUtilization)
		}
		if got.Associated {
			t.Error("a BSS the kernel did not flag reported as associated")
		}
		if !got.LastSeen.Equal(seen) {
			t.Errorf("last seen = %v, want %v", got.LastSeen, seen)
		}
	})

	t.Run("marks the BSS this host is joined to", func(t *testing.T) {
		t.Parallel()

		// The kernel flags it on the dump itself, which is why Linux needs no
		// second call to learn its own association.
		got, ok := networkFromBSS(nl80211.BSS{
			BSSID: bssid, FreqMHz: 2437, SignalMBm: -40 * mBmPerDBm, HasSignalMBm: true, Associated: true,
		}, seen)
		if !ok {
			t.Fatal("networkFromBSS skipped the joined BSS")
		}
		if !got.Associated {
			t.Error("the joined BSS was not marked associated")
		}
		if got.Channel != 6 {
			t.Errorf("channel = %d, want 6", got.Channel)
		}
	})

	t.Run("an AP that sends no BSS Load element reports no utilization", func(t *testing.T) {
		t.Parallel()

		// Absent is not an idle channel, and the two must stay distinguishable
		// all the way to the wire.
		got, _ := networkFromBSS(nl80211.BSS{
			BSSID: bssid, FreqMHz: 5180, SignalMBm: -60 * mBmPerDBm, HasSignalMBm: true,
			IEs: ie(elemSSID, 'l', 'a', 'b'),
		}, seen)
		if got.ChannelUtilization != nil {
			t.Errorf("utilization = %d%% from an AP that advertised none", *got.ChannelUtilization)
		}
	})

	t.Run("a BSS with no BSSID is skipped", func(t *testing.T) {
		t.Parallel()

		if _, ok := networkFromBSS(nl80211.BSS{FreqMHz: 5180, SignalMBm: -60 * mBmPerDBm, HasSignalMBm: true}, seen); ok {
			t.Error("a BSS with nothing to identify it was accepted")
		}
	})

	t.Run("a BSS with no dBm signal is skipped", func(t *testing.T) {
		t.Parallel()

		// A driver reporting only its 0-100 figure gives nothing a heatmap can
		// use, and 0 dBm would read as a very strong AP.
		if _, ok := networkFromBSS(nl80211.BSS{
			BSSID: bssid, FreqMHz: 5180, SignalUnspec: 80, HasSignalUnspec: true,
		}, seen); ok {
			t.Error("a BSS without a dBm reading was accepted")
		}
	})

	t.Run("a DFS channel is marked", func(t *testing.T) {
		t.Parallel()

		got, _ := networkFromBSS(nl80211.BSS{
			BSSID: bssid, FreqMHz: 5500, SignalMBm: -70 * mBmPerDBm, HasSignalMBm: true, // channel 100
		}, seen)
		if !got.IsDFS {
			t.Errorf("channel %d not marked DFS", got.Channel)
		}
	})
}

// TestScanError pins how a failed trigger reaches the API: a refusal for lack
// of CAP_NET_ADMIN is the operator-fixable ErrPermission, and an aborted scan
// is its own failure rather than a success read from the kernel's stale table.
func TestScanError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want error
		not  error
	}{
		{"no privilege", fmt.Errorf("nl80211: trigger scan: %w", os.ErrPermission), ErrPermission, ErrScanAborted},
		{"aborted", nl80211.ErrScanAborted, ErrScanAborted, ErrPermission},
		{"anything else", errors.New("device busy"), nil, ErrScanAborted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := scanError("wlp2s0", tt.err)
			if !errors.Is(got, tt.err) {
				t.Errorf("scanError lost the cause %v: %v", tt.err, got)
			}
			if tt.want != nil && !errors.Is(got, tt.want) {
				t.Errorf("scanError = %v, want it to match %v", got, tt.want)
			}
			if errors.Is(got, tt.not) {
				t.Errorf("scanError = %v, must not match %v", got, tt.not)
			}
		})
	}
}

// The kernel's list also has what earlier scans found, at other places.
func TestAScanLeavesOutWhatItDidNotHear(t *testing.T) {
	t.Parallel()
	const scan = 2 * time.Second
	for name, tc := range map[string]struct {
		bss  nl80211.BSS
		want bool
	}{
		"heard in this scan":   {nl80211.BSS{SeenAgo: time.Second, HasSeenAgo: true}, false},
		"heard before it":      {nl80211.BSS{SeenAgo: 9 * time.Second, HasSeenAgo: true}, true},
		"the joined one":       {nl80211.BSS{SeenAgo: 9 * time.Second, HasSeenAgo: true, Associated: true}, false},
		"the age is not known": {nl80211.BSS{}, false},
	} {
		if got := heardBefore(tc.bss, scan); got != tc.want {
			t.Errorf("%s: heardBefore() = %v, want %v", name, got, tc.want)
		}
	}
}
