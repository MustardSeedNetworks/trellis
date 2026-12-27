// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package capture

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/wlanapi"
	"golang.org/x/sys/windows"
)

// The scan table is as Windows gives it, for a scan that took two seconds.
func TestOnlyWhatTheScanHeardIsAReading(t *testing.T) {
	t.Parallel()
	now := time.Now()
	started := now.Add(-2 * time.Second)
	heard := func(last byte, rssi int, ago time.Duration, known bool) wlanapi.BSS {
		return wlanapi.BSS{
			SSID: []byte("Office"), BSSID: net.HardwareAddr{2, 0, 0, 0, 0, last}, RSSI: rssi, FreqMHz: 5180,
			IEs: []byte{0, 6, 'O', 'f', 'f', 'i', 'c', 'e'}, SeenAgo: ago, HasSeenAgo: known,
		}
	}
	networks := networksHeard([]wlanapi.BSS{
		heard(1, -50, time.Second, true),
		heard(2, -51, 2*time.Second, true), // at its very start
		heard(3, -52, 2*time.Second+time.Millisecond, true),
		heard(4, -53, time.Minute, true),
		heard(5, -54, 0, false), // a driver without a usable time
		heard(6, 0, time.Second, true),
	}, started, now)

	want := map[string]time.Time{
		"02:00:00:00:00:01": now.Add(-time.Second),
		"02:00:00:00:00:02": started,
		"02:00:00:00:00:05": now,
	}
	if len(networks) != len(want) {
		t.Errorf("%d networks, want %d: %+v", len(networks), len(want), networks)
	}
	for _, n := range networks {
		if seen, ok := want[n.BSSID]; !ok || !n.LastSeen.Equal(seen) || n.LastSeen.Location() != time.UTC {
			t.Errorf("%s was last seen %v, want %v", n.BSSID, n.LastSeen, seen)
		}
	}
}

func TestNetworkFromBSS(t *testing.T) {
	t.Parallel()
	seen := time.Now().UTC()
	bss := wlanapi.BSS{
		SSID: []byte("Office"), BSSID: net.HardwareAddr{2, 0, 0, 0, 0, 1}, RSSI: -61, FreqMHz: 5260,
		// BSS Load: 3 stations, half of the channel's time used.
		IEs: []byte{0, 6, 'O', 'f', 'f', 'i', 'c', 'e', 11, 5, 3, 0, 128, 0, 0},
	}
	n := networkFromBSS(bss, seen)
	if n.SSID != "Office" || n.BSSID != "02:00:00:00:00:01" || n.Signal != -61 || n.Frequency != 5260 ||
		n.Channel != 52 || !n.IsDFS || n.Security == "" || !n.LastSeen.Equal(seen) {
		t.Errorf("network = %+v", n)
	}
	if n.NoiseFloor != 0 || n.SNR != 0 || n.Associated {
		t.Errorf("it claims what Windows did not say: %+v", n)
	}
	if n.ChannelUtilization == nil {
		t.Error("the access point's channel utilisation is missing")
	}

	bss.IEs = nil
	if n = networkFromBSS(bss, seen); n.SSID != "Office" {
		t.Errorf("SSID = %q from a driver that leaves the elements out", n.SSID)
	}
}

// The first adapter is the one measured with until another is chosen (ADR-0014).
func TestWhichWindowsAdapterIsMeasured(t *testing.T) {
	t.Parallel()
	first := wlanapi.Interface{GUID: windows.GUID{Data1: 1}, Description: "Built-in"}
	second := wlanapi.Interface{GUID: windows.GUID{Data1: 2}, Description: "USB"}
	found := []wlanapi.Interface{first, second}

	adapters := adaptersFrom(found)
	if len(adapters) != 2 || !adapters[0].AutoDetected || adapters[1].AutoDetected ||
		adapters[1].Label != "USB" || adapters[1].Name != second.GUID.String() {
		t.Errorf("adapters = %+v", adapters)
	}
	for _, tt := range []struct {
		name  string
		found []wlanapi.Interface
		want  wlanapi.Interface
		err   error
	}{
		{"", found, first, nil},
		{second.GUID.String(), found, second, nil},
		{second.GUID.String(), found[:1], wlanapi.Interface{}, ErrNoInterface}, // unplugged
		{"", nil, wlanapi.Interface{}, ErrNoInterface},
	} {
		if got, err := pickInterface(tt.found, tt.name); got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("%q of %d = %v, %v; want %v, %v", tt.name, len(tt.found), got, err, tt.want, tt.err)
		}
	}
}

func TestWhatWindowsRefusedIsNamed(t *testing.T) {
	t.Parallel()
	for from, to := range map[error]error{
		wlanapi.ErrLocationDenied: ErrPermission,
		wlanapi.ErrNoAnswer:       ErrPermission, // nobody has decided about the permission
		wlanapi.ErrServiceOff:     ErrServiceOff,
		wlanapi.ErrNoInterface:    ErrNoInterface,
		wlanapi.ErrScanFailed:     ErrScanAborted,
		context.DeadlineExceeded:  context.DeadlineExceeded,
		windows.ERROR_GEN_FAILURE: windows.ERROR_GEN_FAILURE,
	} {
		if err := wlanError(from); !errors.Is(err, to) || !errors.Is(err, from) {
			t.Errorf("wlanError(%v) = %v, want %v with the cause", from, err, to)
		}
	}
}

func TestAScanThatTakesTooLongIsNotACancelledRequest(t *testing.T) {
	t.Parallel()
	err := scanError(t.Context(), context.DeadlineExceeded)
	if !errors.Is(err, ErrScanAborted) || errors.Is(err, context.DeadlineExceeded) ||
		!strings.Contains(err.Error(), "the scan did not finish within 20s") {
		t.Errorf("a scan over its time = %v, want ErrScanAborted with how long it had", err)
	}

	expired, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	if err = scanError(expired, expired.Err()); !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrScanAborted) {
		t.Errorf("a request over its time = %v, want its own error", err)
	}
	if err = scanError(t.Context(), wlanapi.ErrServiceOff); !errors.Is(err, ErrServiceOff) {
		t.Errorf("a stopped service during a scan = %v, want ErrServiceOff", err)
	}
}

// What this computer answers without a scan, whatever it has: a stopped
// service, no adapter, or a list of them.
func TestThisWindowsComputersAdapters(t *testing.T) {
	t.Parallel()
	adapters, err := Adapters()
	t.Logf("%d adapters, %v", len(adapters), err)
	if err != nil && !errors.Is(err, ErrServiceOff) {
		t.Errorf("Adapters = %v, want a list or that the service is off", err)
	}
	if len(adapters) > 0 {
		return
	}
	if _, err := New(""); !errors.Is(err, ErrServiceOff) && !errors.Is(err, ErrNoInterface) {
		t.Errorf("New = %v, want that the service is off or no adapter", err)
	}
}
