// SPDX-License-Identifier: BUSL-1.1

//go:build darwin && cgo

package capture

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/corewlan"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// coreWLANScanner reads the host adapter through Apple's CoreWLAN framework.
//
// macOS redacts SSID and BSSID from any process without Location Services
// authorization, which is granted per user, in a login session, to a signed
// application bundle carrying the location entitlement. A survey binary that is
// not bundled and entitled will scan successfully and see nothing identifiable,
// so that condition is reported as [ErrPermission] rather than as an empty
// airspace.
type coreWLANScanner struct{}

// New returns the host's capture backend. CoreWLAN scans with the default
// Wi-Fi interface only, so name may be empty or that interface's.
func New(name string) (Scanner, error) {
	if name == "" {
		return coreWLANScanner{}, nil
	}
	adapters, err := Adapters()
	if err != nil {
		return nil, err
	}
	for _, a := range adapters {
		if a.Name != name {
			continue
		}
		if a.Unsupported != "" {
			return nil, fmt.Errorf("%w: %s: %s", ErrUnsupported, name, a.Unsupported)
		}
		return coreWLANScanner{}, nil
	}
	return nil, fmt.Errorf("%w: %s is not a Wi-Fi interface", ErrNoInterface, name)
}

// notDefaultReason is why a second Wi-Fi adapter on a Mac is listed but cannot
// be chosen.
const notDefaultReason = "macOS scans with the default Wi-Fi adapter only"

// Adapters lists the host's Wi-Fi interfaces. CoreWLAN's scan runs on the
// default interface and offers no way to name another, so every other adapter
// is listed as unable to scan rather than scanned with the default behind its
// name.
//
// The default is taken to be the first name CoreWLAN lists: roots'
// corewlan exposes the names and a scan of the default, not the default's
// name. A Mac has one built-in adapter, so the two only differ with a second
// adapter whose driver registers with CoreWLAN.
func Adapters() ([]Adapter, error) {
	names, err := corewlan.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("capture: list Wi-Fi interfaces: %w", err)
	}
	adapters := make([]Adapter, 0, len(names))
	for i, name := range names {
		a := Adapter{Name: name, Label: name, AutoDetected: i == 0, Modes: []Mode{ModeScan}}
		if i > 0 {
			a.Modes, a.Unsupported = nil, notDefaultReason
		}
		adapters = append(adapters, a)
	}
	return adapters, nil
}

// Scan implements [Scanner].
func (coreWLANScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	// Checked here and not again: CoreWLAN's scan is a blocking cgo call with
	// no cancellation of its own, so this is the last point at which a
	// cancelled context can still mean anything.
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}

	// The first look at the permission in a process can take two seconds. Scan does
	// it too, where it would count as time spent scanning.
	corewlan.AuthorizationStatus()
	observed, remembered, err := timedScan(corewlan.Scan)
	if err != nil {
		switch {
		case errors.Is(err, corewlan.ErrLocationDenied):
			return wifi.Sweep{}, ErrPermission
		case errors.Is(err, corewlan.ErrNoInterface):
			return wifi.Sweep{}, ErrNoInterface
		default:
			return wifi.Sweep{}, fmt.Errorf("capture: scan: %w", err)
		}
	}

	seen := time.Now().UTC()
	networks := make([]wifi.ScannedNetwork, 0, len(observed))
	for _, n := range observed {
		networks = append(networks, networkFrom(n, seen))
	}
	// Deduped before anything counts them: CoreWLAN answers with observations
	// rather than with BSSs, and this office's radio reports some of them more
	// than once. nl80211 and Native Wifi both hand back a BSS list keyed by
	// BSSID, so neither needs this.
	return wifi.Sweep{
		Networks:   joinedNow(dedupeBSSes(networks), currentNetwork(seen), remembered),
		Receiver:   receiverOf(),
		Remembered: remembered,
	}, nil
}

// rememberedWithin tells a scan from an answer that CoreWLAN gives from memory,
// which it does not mark. In 50 scans on a Mac a scan took 3.6 to 3.9 s, twice 1.2
// and 2.8 s, and a remembered answer never more than 0.05 s.
const rememberedWithin = 500 * time.Millisecond

func timedScan(scan func() ([]corewlan.Network, error)) (found []corewlan.Network, remembered bool, err error) {
	started := time.Now()
	found, err = scan()
	return found, err == nil && time.Since(started) < rememberedWithin, err
}

// joinedNow is [withAssociation]. The level of the joined access point is read
// apart from the scan, so it replaces a remembered one.
func joinedNow(networks []wifi.ScannedNetwork, current *wifi.ScannedNetwork, remembered bool) []wifi.ScannedNetwork {
	if remembered && current != nil {
		networks = slices.DeleteFunc(networks, func(n wifi.ScannedNetwork) bool {
			return strings.EqualFold(n.BSSID, current.BSSID)
		})
	}
	return withAssociation(networks, current)
}

// currentNetwork reports the BSS this host is joined to, or nil.
//
// Not being associated is the ordinary state of a survey laptop walking a
// floor, and a radio that cannot answer is no reason to fail a scan that
// already succeeded, so every failure here means "no association" rather than
// an error. CoreWLAN is the only one of the three platforms that has to be
// asked separately on the scan path: nl80211 flags the joined BSS on the scan
// dump itself. Windows asks too, through WlanQueryInterface.
func currentNetwork(seen time.Time) *wifi.ScannedNetwork {
	current, err := corewlan.Current()
	if err != nil || current == nil {
		return nil
	}
	network := networkFrom(*current, seen)
	return &network
}

// networkFrom maps a CoreWLAN observation onto Trellis's scan model.
func networkFrom(n corewlan.Network, seen time.Time) wifi.ScannedNetwork {
	width := n.ChannelWidth
	if width == 0 {
		width = width20MHz
	}

	return wifi.ScannedNetwork{
		SSID:         n.SSID,
		BSSID:        n.BSSID,
		Signal:       n.RSSI,
		Channel:      n.Channel,
		Frequency:    channelToFrequency(n.Channel, int(n.Band)),
		Security:     securityName(n.Security),
		ChannelWidth: width,
		NoiseFloor:   n.Noise,
		SNR:          snrFor(n.RSSI, n.Noise),
		HTMode:       htModeForWidth(width),
		IsDFS:        n.Band == corewlan.Band5GHz && isDFSChannel(n.Channel),
		LastSeen:     seen,
	}
}

// securityName maps CoreWLAN's scheme names onto the vocabulary core/wifi
// records ("WPA3", "Open", ...).
func securityName(security string) string {
	switch security {
	case "none":
		return "Open"
	case "wep":
		return "WEP"
	case "wpaPersonal", "wpaPersonalMixed", "wpaEnterprise":
		return "WPA"
	case "wpa2Personal", "wpa2Enterprise":
		return "WPA2"
	case "wpa3Personal", "wpa3Transition", "wpa3Enterprise":
		return "WPA3"
	case "enterprise":
		return "Enterprise"
	default:
		return ""
	}
}

// authorizationWait bounds the startup permission request. Requesting is also
// what registers the bundle with locationd, which is what makes it appear in
// System Settings at all — a process that never asks is never listed, and an
// operator then has nothing to switch on.
const authorizationWait = 5 * time.Second

// Authorize asks macOS for Location Services authorization, which is what
// decides whether a scan can see network names at all, and waits briefly for an
// answer.
//
// It returns [ErrPermission] wrapping the status macOS reported. Scanning still
// works in that state; it just names nothing, which is why this is worth
// reporting at startup rather than at the first survey point.
func Authorize() error {
	if status := corewlan.RequestAuthorization(authorizationWait); status != corewlan.AuthAuthorized {
		return fmt.Errorf("%w (location services %s)", ErrPermission, status)
	}
	return nil
}
