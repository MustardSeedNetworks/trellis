// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package capture

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/dot11"
	"github.com/MustardSeedNetworks/roots/pkg/wlanapi"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// nativeWifiScanner reads the host adapter through the Native Wifi API, using
// roots' wlanapi client.
//
// Windows 11 gates WLAN scanning on Location Services, the same way macOS does
// and for the same reason — a visible BSS list locates the machine. Elevation
// does not substitute: measured on Windows 11 26200, a process running as
// nt authority\system with administrator rights still gets ERROR_ACCESS_DENIED
// from WlanScan while the location consent is denied, and netsh says so in as
// many words. Enable it under Privacy & security > Location.
//
// So this is a per-user consent in an interactive session, not a privilege —
// which is why linking capture into the user-session daemon (ADR-0006) is right
// on Windows for the same reason it is on macOS.
type nativeWifiScanner struct {
	// name is the selected interface's GUID, or empty for the first
	// interface the WLAN service reports.
	name string
}

// scanTimeout bounds the scan. Microsoft documents it as finishing within four
// seconds; past this the radio is not coming back and reporting that beats
// blocking a survey.
const scanTimeout = 20 * time.Second

// New returns the capture backend on the interface whose GUID is name, or on
// the first one the WLAN service reports when name is empty, failing if the
// host has no such interface.
func New(name string) (Scanner, error) {
	client, err := wlanapi.Open()
	if err != nil {
		return nil, wlanError(err)
	}
	defer client.Close()

	if _, err := wlanInterface(client, name); err != nil {
		return nil, err
	}
	return nativeWifiScanner{name: name}, nil
}

// Adapters lists the interfaces the WLAN service reports, named by GUID: the
// description is what an operator recognises, but it is not unique, and two
// identical USB adapters would otherwise be one name.
func Adapters() ([]Adapter, error) {
	client, err := wlanapi.Open()
	if err != nil {
		return nil, wlanError(err)
	}
	defer client.Close()

	found, err := client.Interfaces()
	if err != nil {
		return nil, wlanError(err)
	}
	return adaptersFrom(found), nil
}

func adaptersFrom(found []wlanapi.Interface) []Adapter {
	adapters := make([]Adapter, 0, len(found))
	for i, iface := range found {
		adapters = append(adapters, Adapter{
			Name:         iface.GUID.String(),
			Label:        iface.Description,
			AutoDetected: i == 0,
			Modes:        []Mode{ModeScan},
		})
	}
	return adapters
}

// Authorize has nothing to ask for. Windows does gate scanning, on the Location
// Services consent described above, but that consent is granted in Settings by
// the signed-in user and no API asks for it on their behalf — so readiness is
// only knowable from a real [Scanner.Scan], which is where the caller learns it
// (#152).
func Authorize() error { return nil }

// Scan implements [Scanner].
//
// The interface is resolved on every scan rather than cached at construction,
// so a USB adapter plugged in after trellisd started is picked up without a
// restart — which is how survey adapters are actually used.
func (s nativeWifiScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	bounded, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()

	client, err := wlanapi.Open()
	if err != nil {
		return wifi.Sweep{}, wlanError(err)
	}
	defer client.Close()

	iface, err := wlanInterface(client, s.name)
	if err != nil {
		return wifi.Sweep{}, err
	}

	started := time.Now()
	if err := client.Scan(bounded, iface.GUID); err != nil {
		return wifi.Sweep{}, scanError(ctx, err)
	}
	table, err := client.ScanResults(iface.GUID)
	if err != nil {
		return wifi.Sweep{}, wlanError(err)
	}
	networks := networksHeard(table, started, time.Now())

	// Native Wifi reports the association by itself, not on the BSS list
	// (#294). It gives that signal only as a 0-100 quality, not dBm, so a
	// joined BSS the sweep missed is left unmarked rather than appended with a
	// signal nobody measured. Not being associated is a survey laptop's
	// ordinary state, so no answer means "none" rather than failing a scan
	// that already succeeded.
	if joined, err := client.Connection(iface.GUID); err == nil {
		markAssociated(networks, joined.BSSID.String())
	}
	return wifi.Sweep{Networks: networks, Receiver: receiverOf(iface)}, nil
}

// wlanInterface returns the interface named name, or the first one the WLAN
// service reports when name is empty.
func wlanInterface(client *wlanapi.Client, name string) (wlanapi.Interface, error) {
	found, err := client.Interfaces()
	if err != nil {
		return wlanapi.Interface{}, wlanError(err)
	}
	return pickInterface(found, name)
}

func pickInterface(found []wlanapi.Interface, name string) (wlanapi.Interface, error) {
	i := slices.IndexFunc(found, func(iface wlanapi.Interface) bool {
		return name == "" || iface.GUID.String() == name
	})
	switch {
	case i >= 0:
		return found[i], nil
	case name != "":
		return wlanapi.Interface{}, fmt.Errorf("%w: %s is not a Wi-Fi interface", ErrNoInterface, name)
	default:
		return wlanapi.Interface{}, ErrNoInterface
	}
}

// wlanError names why Windows produced no fresh sweep.
//
// A scan the radio gave up is a failure rather than a sweep of what Windows
// still lists: that was heard earlier, perhaps somewhere else. Windows does not
// answer at all while nobody has decided about the location permission, which
// is as much a refusal to an operator as a denied one.
func wlanError(err error) error {
	for _, known := range []struct{ from, to error }{
		{wlanapi.ErrLocationDenied, ErrPermission},
		{wlanapi.ErrNoAnswer, ErrPermission},
		{wlanapi.ErrServiceOff, ErrServiceOff},
		{wlanapi.ErrNoInterface, ErrNoInterface},
		{wlanapi.ErrScanFailed, ErrScanAborted},
	} {
		if errors.Is(err, known.from) {
			return fmt.Errorf("%w: %w", known.to, err)
		}
	}
	return fmt.Errorf("capture: %w", err)
}

// scanError is wlanError for a scan, which can also run out of scanTimeout. Only
// the caller's own ctx makes that a request that was cancelled.
func scanError(ctx context.Context, err error) error {
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		return fmt.Errorf("%w: the scan did not finish within %v", ErrScanAborted, scanTimeout)
	}
	return wlanError(err)
}

// networksHeard is what a scan that began at started heard, from Windows' table
// read at now.
//
// Windows keeps an access point for a while after it was last heard. One heard
// only before the scan is no reading of this place, so it is left out. Some
// drivers give no usable time; such an entry stays, as if it was heard now.
func networksHeard(table []wlanapi.BSS, started, now time.Time) []wifi.ScannedNetwork {
	networks := make([]wifi.ScannedNetwork, 0, len(table))
	for _, bss := range table {
		seen := now
		if bss.HasSeenAgo {
			seen = now.Add(-bss.SeenAgo)
		}
		// 0 dBm is a signal the driver did not fill in, and would place a
		// fictional strong AP at the survey point.
		if seen.Before(started) || bss.RSSI == 0 {
			continue
		}
		networks = append(networks, networkFromBSS(bss, seen.UTC()))
	}
	return networks
}

// networkFromBSS maps one BSS from Windows' scan table onto Trellis's scan
// model.
func networkFromBSS(bss wlanapi.BSS, seen time.Time) wifi.ScannedNetwork {
	band, channel := dot11.BandAndChannel(bss.FreqMHz)
	advertised := dot11.ParseBSS(bss.IEs, bss.Capability, bss.FreqMHz)

	// Windows gives the SSID beside the IEs too. The IE is the one that
	// distinguishes a hidden network from an empty name, so it wins; the other
	// is the fallback for a driver that omits the element.
	ssid := advertised.SSID
	if ssid == "" {
		ssid = string(bss.SSID)
	}

	return wifi.ScannedNetwork{
		SSID:         ssid,
		BSSID:        bss.BSSID.String(),
		Signal:       bss.RSSI,
		Channel:      channel,
		Frequency:    bss.FreqMHz,
		Security:     securityLabel(advertised.Protection),
		ChannelWidth: advertised.ChannelWidthMHz,
		// Native Wifi reports no noise measurement, so NoiseFloor and SNR
		// stay absent; see snrFor.
		HTMode:   htModeForWidth(advertised.ChannelWidthMHz),
		IsDFS:    band == dot11.Band5GHz && isDFSChannel(channel),
		LastSeen: seen,

		// Associated is set by Scan.
		ChannelUtilization: channelUtilization(advertised),
	}
}
