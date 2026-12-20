// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"errors"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/nl80211"
)

func TestWirelessInterfaceByName(t *testing.T) {
	const ifTypeMonitor nl80211.IfType = 6
	kernel := []nl80211.Interface{
		{Index: 3, Name: "wlan0", Type: nl80211.IfTypeStation, Wiphy: 0},
		{Index: 5, Name: "trlmon0", Type: ifTypeMonitor, Wiphy: 0},
		{Index: 4, Name: "wlan1", Type: nl80211.IfTypeStation, Wiphy: 1},
		// A driver that omits the type is still a station: refusing it would
		// report "no Wi-Fi interface" on a host that plainly has one.
		{Index: 6, Name: "wlan2", Type: nl80211.IfTypeUnspecified, Wiphy: 2},
	}
	tests := []struct {
		name      string
		want      string
		wantWiphy uint32
		wantErr   error
	}{
		{"", "wlan0", 0, nil},
		{"wlan1", "wlan1", 1, nil},
		{"wlan2", "wlan2", 2, nil},
		{"trlmon0", "", 0, ErrNoInterface},
		{"eth0", "", 0, ErrNoInterface},
	}
	for _, tt := range tests {
		t.Run("name="+tt.name, func(t *testing.T) {
			found := onlyStations(append([]nl80211.Interface(nil), kernel...))
			got, err := pickStation(found, tt.name)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("pickStation(%q) error = %v, want %v", tt.name, err, tt.wantErr)
			}
			if got.Name != tt.want || got.Wiphy != tt.wantWiphy {
				t.Errorf("pickStation(%q) = %s on phy %d, want %s on phy %d",
					tt.name, got.Name, got.Wiphy, tt.want, tt.wantWiphy)
			}
		})
	}
}

func TestPickStationWithNone(t *testing.T) {
	if _, err := pickStation(nil, ""); !errors.Is(err, ErrNoInterface) {
		t.Fatalf("pickStation(nil) error = %v, want ErrNoInterface", err)
	}
}

// A process holding every capability, as the service does, is not refused;
// one without them is told which are missing. Which of the two this test runs as is the
// host's, so it asserts whichever answer matches the real effective set.
func TestRequireCapabilitiesMatchesTheEffectiveSet(t *testing.T) {
	effective, err := effectiveCapabilities()
	if err != nil {
		t.Fatalf("effectiveCapabilities: %v", err)
	}
	for _, mode := range []Mode{ModeScan, ModeMonitor} {
		holds := true
		for _, c := range capabilitiesFor(mode) {
			holds = holds && effective&(1<<c.bit) != 0
		}
		err := RequireCapabilities(mode)
		capErr, isCapErr := errors.AsType[*CapabilityError](err)
		switch {
		case holds && err != nil:
			t.Errorf("RequireCapabilities(%s) = %v with every capability held", mode, err)
		case !holds && (!isCapErr || capErr.Mode != mode || len(capErr.Missing) == 0):
			t.Errorf("RequireCapabilities(%s) = %v, want a CapabilityError naming what is missing", mode, err)
		}
	}
}
