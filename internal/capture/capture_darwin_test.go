// SPDX-License-Identifier: BUSL-1.1

//go:build darwin && cgo

package capture

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/corewlan"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func TestNetworkFrom(t *testing.T) {
	t.Parallel()

	seen := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   corewlan.Network
		want ScannedNetworkFields
	}{
		{
			name: "5GHz 802.11ax",
			in: corewlan.Network{
				SSID: "TrellisBeacon01", BSSID: "24:5a:4c:00:00:c9",
				RSSI: -54, Noise: -87, Channel: 149, ChannelWidth: 40,
				Band: corewlan.Band5GHz, Security: "wpa3Transition",
			},
			want: ScannedNetworkFields{
				SSID: "TrellisBeacon01", BSSID: "24:5a:4c:00:00:c9", Signal: -54,
				Channel: 149, Frequency: 5745, Security: "WPA3", ChannelWidth: 40,
				NoiseFloor: -87, SNR: 33, HTMode: "HT40", IsDFS: false,
			},
		},
		{
			name: "DFS channel flagged only in 5GHz",
			in: corewlan.Network{
				SSID: "Radar", BSSID: "aa:bb:cc:dd:ee:03", RSSI: -70, Noise: -95,
				Channel: 52, ChannelWidth: 20, Band: corewlan.Band5GHz, Security: "none",
			},
			want: ScannedNetworkFields{
				SSID: "Radar", BSSID: "aa:bb:cc:dd:ee:03", Signal: -70, Channel: 52,
				Frequency: 5260, Security: "Open", ChannelWidth: 20, NoiseFloor: -95,
				SNR: 25, HTMode: "HT20", IsDFS: true,
			},
		},
		{
			// The driver omits a noise measurement on some adapters. Noise and
			// SNR then stay absent: an assumed floor reads as a measured one.
			name: "unreported noise leaves noise and SNR absent",
			in: corewlan.Network{
				SSID: "NoNoise", BSSID: "aa:bb:cc:dd:ee:02", RSSI: -50,
				Channel: 36, ChannelWidth: 80, Band: corewlan.Band5GHz,
				Security: "wpa2Personal",
			},
			want: ScannedNetworkFields{
				SSID: "NoNoise", BSSID: "aa:bb:cc:dd:ee:02", Signal: -50, Channel: 36,
				Frequency: 5180, Security: "WPA2", ChannelWidth: 80, HTMode: "VHT80",
			},
		},
		{
			// A 6 GHz radio reusing a low channel number must not be reported
			// as 2.4 GHz, and DFS does not apply outside 5 GHz.
			name: "6GHz low channel is not 2.4GHz and never DFS",
			in: corewlan.Network{
				BSSID: "aa:bb:cc:dd:ee:01", RSSI: -60, Noise: -90, Channel: 53,
				ChannelWidth: 160, Band: corewlan.Band6GHz, Security: "wpa3Personal",
			},
			want: ScannedNetworkFields{
				BSSID: "aa:bb:cc:dd:ee:01", Signal: -60, Channel: 53, Frequency: 6215,
				Security: "WPA3", ChannelWidth: 160, NoiseFloor: -90, SNR: 30,
				HTMode: "HE160", IsDFS: false,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := networkFrom(tc.in, seen)
			if !tc.want.matches(got) {
				t.Errorf("networkFrom()\n got = %+v\nwant = %+v", got, tc.want)
			}
			if !got.LastSeen.Equal(seen) {
				t.Errorf("LastSeen = %v, want %v", got.LastSeen, seen)
			}
		})
	}
}

func TestSecurityName(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"none":             "Open",
		"wep":              "WEP",
		"wpaPersonal":      "WPA",
		"wpa2Personal":     "WPA2",
		"wpa3Personal":     "WPA3",
		"wpa3Transition":   "WPA3",
		"wpa3Enterprise":   "WPA3",
		"enterprise":       "Enterprise",
		"somethingWeNever": "",
	}

	for in, want := range tests {
		if got := securityName(in); got != want {
			t.Errorf("securityName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAnAnswerWithoutAScanIsRemembered(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		takes time.Duration
		err   error
		want  bool
	}{
		"from memory":  {takes: 50 * time.Millisecond, want: true},
		"a short scan": {takes: 1200 * time.Millisecond},
		"a scan":       {takes: 3600 * time.Millisecond},
		"a failure":    {err: corewlan.ErrNoInterface},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				_, remembered, err := timedScan(func() ([]corewlan.Network, error) {
					time.Sleep(tc.takes)
					return nil, tc.err
				})
				if remembered != tc.want || !errors.Is(err, tc.err) {
					t.Errorf("timedScan = %v, %v; want %v, %v", remembered, err, tc.want, tc.err)
				}
			})
		})
	}
}

func TestTheJoinedLevelIsNotTakenFromMemory(t *testing.T) {
	t.Parallel()
	now := wifi.ScannedNetwork{BSSID: "24:5a:4c:00:00:c9", Signal: -71}
	for remembered, want := range map[bool]int{true: -71, false: -48} {
		heard := []wifi.ScannedNetwork{{BSSID: "24:5A:4C:00:00:C9", Signal: -48}, {BSSID: "24:5a:4c:00:00:ca", Signal: -60}}
		got := joinedNow(heard, &now, remembered)
		i := slices.IndexFunc(got, func(n wifi.ScannedNetwork) bool { return n.Associated })
		if len(got) != 2 || i < 0 || got[i].Signal != want {
			t.Errorf("remembered %v: %+v, want the joined one at %d dBm", remembered, got, want)
		}
	}
}
