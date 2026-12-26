// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/dot11"
	"github.com/MustardSeedNetworks/roots/pkg/nl80211"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// nl80211Scanner reads the host adapter through nl80211 over generic netlink,
// using roots' nl80211 client.
//
// Pure Go: unlike the macOS backend this links no C, which is why R5's cgo
// boundary costs Linux nothing (ADR-0006).
//
// Triggering a scan requires CAP_NET_ADMIN. Reading the kernel's cached results
// does not, but this backend does not quietly fall back to them — a cache is
// stale by an unknown amount and empty on a host where nothing else scans, so a
// survey built from it would record measurements that were never taken at the
// point they are attributed to.
type nl80211Scanner struct {
	// name is the interface selected, or empty for the first station the
	// kernel reports.
	name string
}

// scanTimeout bounds the wait for the kernel's scan-complete notification. A
// full multi-band scan with DFS channels can take several seconds; past this
// the radio is not coming back and reporting that beats blocking a survey.
const scanTimeout = 20 * time.Second

// mBmPerDBm converts nl80211's signal unit. It reports milli-dBm so it can
// carry fractions in an integer.
const mBmPerDBm = 100

// New returns the OS-scan backend on the named interface, or on the first
// station interface when name is empty, failing if this kernel has no nl80211
// or the host has no such interface.
func New(name string) (Scanner, error) {
	client, err := dial()
	if err != nil {
		return nil, err
	}
	defer func() { _ = client.Close() }()

	if _, err := wirelessInterface(context.Background(), client, name); err != nil {
		return nil, err
	}
	return nl80211Scanner{name: name}, nil
}

// Authorize has nothing to ask for: Linux gates scanning on CAP_NET_ADMIN,
// which is granted to the process before it starts, not requested at runtime.
// A missing capability surfaces from [nl80211Scanner.Scan] as [ErrPermission].
func Authorize() error { return nil }

// Scan implements [Scanner].
//
// The interface is resolved on every scan rather than cached at construction,
// so a USB adapter plugged in after trellisd started is picked up without a
// restart — which is how survey adapters are actually used.
func (s nl80211Scanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()

	client, err := dial()
	if err != nil {
		return wifi.Sweep{}, err
	}
	defer func() { _ = client.Close() }()

	iface, err := wirelessInterface(ctx, client, s.name)
	if err != nil {
		return wifi.Sweep{}, err
	}

	started := time.Now()
	if err := client.TriggerScan(ctx, iface.Index); err != nil {
		return wifi.Sweep{}, scanError(iface.Name, err)
	}

	bsses, err := client.ScanResults(ctx, iface.Index)
	if err != nil {
		return wifi.Sweep{}, fmt.Errorf("capture: read scan results on %s: %w", iface.Name, err)
	}
	seen := time.Now().UTC()
	networks := make([]wifi.ScannedNetwork, 0, len(bsses))
	for _, bss := range bsses {
		if heardBefore(bss, time.Since(started)) {
			continue
		}
		if network, ok := networkFromBSS(bss, seen); ok {
			networks = append(networks, network)
		}
	}
	return wifi.Sweep{Networks: networks, Receiver: receiverOf(iface.Name, ModeScan)}, nil
}

// heardBefore reports whether the kernel keeps bss from before a scan that started
// elapsed ago: this scan did not hear it here. The joined one stays, since the
// radio hears it without a scan.
func heardBefore(bss nl80211.BSS, elapsed time.Duration) bool {
	return bss.HasSeenAgo && bss.SeenAgo > elapsed && !bss.Associated
}

// scanError names why a triggered scan produced no fresh sweep.
//
// An aborted scan is a failure rather than an empty success: the kernel's BSS
// table still holds whatever the radio saw before stopping, mixed with entries
// from earlier scans, and recording that as this point's reading is the stale
// cache this backend refuses to fall back to.
func scanError(ifName string, err error) error {
	switch {
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("%w: triggering a scan on %s needs CAP_NET_ADMIN: %w", ErrPermission, ifName, err)
	case errors.Is(err, nl80211.ErrScanAborted):
		return fmt.Errorf("%w on %s: %w", ErrScanAborted, ifName, err)
	default:
		return fmt.Errorf("capture: scan on %s: %w", ifName, err)
	}
}

// dial opens roots' nl80211 client. A kernel without nl80211 at all — one
// built without cfg80211, or a container without the wireless stack — has no
// Wi-Fi interface as far as a survey is concerned.
func dial() (*nl80211.Client, error) {
	client, err := nl80211.Dial()
	if errors.Is(err, nl80211.ErrNotAvailable) {
		return nil, fmt.Errorf("%w: %w", ErrNoInterface, err)
	}
	if err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}
	return client, nil
}

// stations lists the station-mode interfaces in the order the kernel reports
// them. The first is the one Trellis surveys with when no adapter is selected;
// a monitor or AP interface reports a radio that is not scanning for us.
func stations(ctx context.Context, client *nl80211.Client) ([]nl80211.Interface, error) {
	ifaces, err := client.Interfaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("capture: list wireless interfaces: %w", err)
	}
	return onlyStations(ifaces), nil
}

// onlyStations keeps the interfaces a survey can scan from, in order.
func onlyStations(ifaces []nl80211.Interface) []nl80211.Interface {
	found := ifaces[:0]
	for _, iface := range ifaces {
		if iface.Index != 0 && iface.Station() {
			found = append(found, iface)
		}
	}
	return found
}

// wirelessInterface returns the station interface named name, or the first one
// the kernel reports when name is empty.
func wirelessInterface(ctx context.Context, client *nl80211.Client, name string) (nl80211.Interface, error) {
	found, err := stations(ctx, client)
	if err != nil {
		return nl80211.Interface{}, err
	}
	return pickStation(found, name)
}

// pickStation selects name among the station interfaces, or the first when
// name is empty.
func pickStation(found []nl80211.Interface, name string) (nl80211.Interface, error) {
	for _, iface := range found {
		if name == "" || iface.Name == name {
			return iface, nil
		}
	}
	if name != "" {
		return nl80211.Interface{}, fmt.Errorf("%w: %s is not a Wi-Fi station interface", ErrNoInterface, name)
	}
	return nl80211.Interface{}, ErrNoInterface
}

// Adapters lists the host's Wi-Fi station interfaces. Each can be read in
// either mode; whether its driver really has a monitor mode is learned on the
// first sweep, since nl80211 only says so per PHY and brcmfmac, among others,
// advertises none.
func Adapters() ([]Adapter, error) {
	client, err := dial()
	if errors.Is(err, ErrNoInterface) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = client.Close() }()

	found, err := stations(context.Background(), client)
	if err != nil {
		return nil, err
	}
	adapters := make([]Adapter, 0, len(found))
	for i, iface := range found {
		adapters = append(adapters, Adapter{
			Name:         iface.Name,
			Label:        iface.Name,
			AutoDetected: i == 0,
			Modes:        []Mode{ModeScan, ModeMonitor},
		})
	}
	return adapters, nil
}

// networkFromBSS maps one BSS from the kernel's scan table onto Trellis's scan
// model. A BSS without a BSSID, or without a signal in dBm, is skipped:
// recording one at 0 dBm would place a fictional strong AP at the survey
// point, the same reason the monitor backend drops frames with no signal.
func networkFromBSS(bss nl80211.BSS, seen time.Time) (wifi.ScannedNetwork, bool) {
	if len(bss.BSSID) == 0 || !bss.HasSignalMBm {
		return wifi.ScannedNetwork{}, false
	}

	band, channel := dot11.BandAndChannel(bss.FreqMHz)
	advertised := dot11.ParseBSS(bss.IEs, bss.Capability, bss.FreqMHz)

	return wifi.ScannedNetwork{
		SSID:         advertised.SSID,
		BSSID:        bss.BSSID.String(),
		Signal:       int(bss.SignalMBm) / mBmPerDBm,
		Channel:      channel,
		Frequency:    bss.FreqMHz,
		Security:     securityLabel(advertised.Protection),
		ChannelWidth: advertised.ChannelWidthMHz,
		// nl80211 reports no noise measurement with scan results, so
		// NoiseFloor and SNR stay absent; see snrFor.
		HTMode:   htModeForWidth(advertised.ChannelWidthMHz),
		IsDFS:    band == dot11.Band5GHz && isDFSChannel(channel),
		LastSeen: seen,

		Associated:         bss.Associated,
		ChannelUtilization: channelUtilization(advertised),
	}, true
}
