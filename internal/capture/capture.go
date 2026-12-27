// SPDX-License-Identifier: BUSL-1.1

// Package capture turns a host Wi-Fi adapter's observations into Trellis's
// scan model.
//
// It is the only place OS-specific radio code lives, and the only place cgo is
// linked (docs/07-RISKS R5). core/wifi stays data-only; the survey engine and
// reporter consume its types without ever reaching a driver.
package capture

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// Sentinel conditions a caller can act on.
var (
	// ErrUnsupported means this platform has no capture backend yet.
	ErrUnsupported = errors.New("capture: not supported on this platform")

	// ErrPermission means the OS withheld the data rather than failing. On
	// macOS a scan without Location Services authorization returns the right
	// number of networks with every identifier stripped, so this must be
	// reported instead of an empty survey point.
	ErrPermission = errors.New("capture: OS permission required to read network identifiers")

	// ErrNoInterface means the host reported no Wi-Fi adapter.
	ErrNoInterface = errors.New("capture: no Wi-Fi interface")

	// ErrServiceOff means Windows' Wi-Fi service is stopped, or this Windows
	// does not have it. Nothing is known of the adapters then.
	ErrServiceOff = errors.New("capture: the Windows service WLAN AutoConfig is not running")

	// ErrScanAborted means the OS abandoned a scan before it finished,
	// usually because the radio was needed for something else (a roam, or
	// another program's scan). Nothing is recorded for that sweep; the next
	// one may well succeed.
	ErrScanAborted = errors.New("capture: the radio abandoned the scan")
)

// ServiceOffRemedy is the next step for [ErrServiceOff].
const ServiceOffRemedy = "On the computer that runs Trellis, start the service in the Services app (services.msc), " +
	"then choose the adapter again in Trellis’s Settings. " +
	"On Windows Server 2022 and earlier, install the feature Wireless LAN Service first."

// Mode is how an adapter is read.
type Mode string

const (
	// ModeScan asks the OS for its own scan: the default, and the only mode
	// macOS and Windows offer.
	ModeScan Mode = "scan"
	// ModeMonitor listens in monitor mode, which attributes every reading to
	// a channel and a moment but takes the adapter off its network for the
	// sweep. Linux only.
	ModeMonitor Mode = "monitor"
)

// Adapter is one Wi-Fi adapter on the host.
type Adapter struct {
	// Name is what Trellis selects the adapter by: the interface name, or
	// the interface GUID on Windows.
	Name string
	// Label is what an operator recognises it by: the name, or the
	// adapter's description on Windows.
	Label string
	// AutoDetected marks the adapter Trellis surveys with when none is
	// selected.
	AutoDetected bool
	// Modes are the modes this platform can read the adapter in; empty
	// when it cannot read it at all.
	Modes []Mode
	// Unsupported says why Modes is empty, for the log.
	Unsupported string
}

// Open returns the backend reading the named adapter in mode; an empty name is
// the auto-detected adapter, resolved on every scan.
func Open(name string, mode Mode) (Scanner, error) {
	switch mode {
	case ModeScan:
		return New(name)
	case ModeMonitor:
		return NewMonitor(name)
	default:
		return nil, fmt.Errorf("capture: unknown mode %q", mode)
	}
}

// CapabilityError is a mode this process lacks the Linux capabilities for.
// trellisd.service grants them in its unit (ADR-0015), so a process without
// them is one started some other way.
type CapabilityError struct {
	Mode    Mode
	Missing []string
}

// CapabilityRemedy is the next step for a [CapabilityError]: no command, since
// the service already holds what a scan needs.
const CapabilityRemedy = "The trellisd service's unit grants these. Use Trellis from the trellisd " +
	"service rather than a trellisd started by hand, then choose the adapter again."

func (e *CapabilityError) Error() string {
	return fmt.Sprintf("capture: %s mode needs %s, which trellisd does not hold",
		e.Mode, strings.Join(e.Missing, " and "))
}

// Frequency of the first channel in each band, in MHz.
const (
	freq24GHzChannel1  = 2407
	freq24GHzChannel14 = 2484
	freq5GHzBase       = 5000
	freq6GHzChannel1   = 5950
	channelSpacingMHz  = 5
	channel14          = 14
)

// snrFor derives signal-to-noise from a measured noise floor. A floor of 0 is
// one the driver did not report -- nl80211 never does with scan results,
// Native Wifi never does, CoreWLAN and radiotap only sometimes -- and then SNR
// is absent (0) too, the convention core/survey already reads as "not
// recorded". Substituting an assumed floor instead made every such SNR look
// measured: the EtherScope oracle put the real floor 4-6 dB above the old
// -95 dBm guess and Trellis called a weak link healthy (#600).
func snrFor(signalDBm, noiseDBm int) int {
	if noiseDBm == 0 {
		return 0
	}
	return signalDBm - noiseDBm
}

// Bands, in GHz, as reported by a driver.
const (
	band24GHz = 2
	band5GHz  = 5
	band6GHz  = 6
)

// Channel widths in MHz.
const (
	width20MHz  = 20
	width40MHz  = 40
	width80MHz  = 80
	width160MHz = 160
	width320MHz = 320
)

// Scanner observes nearby BSSs.
//
// This is the same shape as core/survey.Scanner, deliberately: the survey
// engine consumes a capture backend directly, with no adapter in between.
type Scanner interface {
	// Scan returns every BSS currently observable, including hidden networks.
	//
	// Cancellation is coarse. An active scan is a blocking call into the OS
	// radio stack — three to four seconds on macOS — and no platform offers a
	// way to abort one in flight. ctx is honoured before the call starts, so a
	// cancelled context prevents a scan rather than interrupting one.
	Scan(ctx context.Context) (wifi.Sweep, error)
}

// channelToFrequency converts a channel to MHz using the band the driver
// reported. Channel numbers collide across bands — 6 GHz channel 1 is 5955 MHz
// while 2.4 GHz channel 1 is 2412 MHz — so a channel number alone cannot be
// resolved.
func channelToFrequency(channel, bandGHz int) int {
	switch bandGHz {
	case band24GHz:
		if channel == channel14 {
			return freq24GHzChannel14
		}
		return freq24GHzChannel1 + (channel * channelSpacingMHz)
	case band5GHz:
		return freq5GHzBase + (channel * channelSpacingMHz)
	case band6GHz:
		return freq6GHzChannel1 + (channel * channelSpacingMHz)
	default:
		return 0
	}
}

// htModeForWidth names the widest PHY carrying a given channel width, using the
// vocabulary core/wifi already records.
func htModeForWidth(width int) string {
	switch width {
	case width40MHz:
		return "HT40"
	case width80MHz:
		return "VHT80"
	case width160MHz:
		return "HE160"
	case width320MHz:
		return "EHT320"
	default:
		return "HT20"
	}
}

// isDFSChannel reports whether a 5 GHz channel requires radar detection:
// 52-64 (UNII-2) and 100-144 (UNII-2 Extended).
func isDFSChannel(channel int) bool {
	return (channel >= 52 && channel <= 64) || (channel >= 100 && channel <= 144)
}

// withAssociation marks the scanned BSS the host is joined to.
//
// Which BSS that is comes from a different place on every platform — CoreWLAN
// reports the current network, nl80211 flags it on the scan dump itself — so
// the reconciliation lives here, once, and each backend supplies the answer in
// whatever way its OS offers.
//
// The scan's own reading of the associated BSS is kept rather than the
// association's: every other row was measured in the same sweep, and a signal
// from a different moment would not be comparable with them. current is only
// appended when the sweep did not see it at all, which happens when a beacon is
// missed or a driver omits the serving AP — blanking the row an operator most
// wants to read would be worse than one entry measured a moment apart.
func withAssociation(
	networks []wifi.ScannedNetwork,
	current *wifi.ScannedNetwork,
) []wifi.ScannedNetwork {
	if current == nil || current.BSSID == "" {
		return networks
	}

	if markAssociated(networks, current.BSSID) {
		return networks
	}

	associated := *current
	associated.Associated = true
	return append(networks, associated)
}

// markAssociated marks the scanned BSS with this BSSID as the one the host is
// joined to, reporting whether the sweep saw it. Drivers do not agree on the
// case of a BSSID, and a case-sensitive compare would report the connection as
// a network of its own beside itself.
func markAssociated(networks []wifi.ScannedNetwork, bssid string) bool {
	want := strings.ToLower(bssid)
	for i := range networks {
		if strings.ToLower(networks[i].BSSID) == want {
			networks[i].Associated = true
			return true
		}
	}
	return false
}

// dedupeBSSes collapses repeated observations of one BSS into a single entry.
//
// CoreWLAN reports a scan as a set of observations, not a set of BSSs, and a
// sweep of a real office returned the same hidden BSS three times with
// identical values. Every count downstream reads that as three access points:
// the co-channel and adjacent-channel figures on a survey point, the BSS count
// in the live view, and — because a BSSID is what identifies a row — the same
// key rendered three times.
//
// The key is BSSID *and* SSID because a multi-SSID radio broadcasts several
// networks from one BSSID, and those are genuinely different networks on the
// air. The strongest observation wins, so the reading does not depend on the
// order the radio happened to report; the first-seen position is kept, so
// whatever ordering the caller applies afterwards starts from a stable list.
func dedupeBSSes(networks []wifi.ScannedNetwork) []wifi.ScannedNetwork {
	type key struct{ bssid, ssid string }

	at := make(map[key]int, len(networks))
	deduped := make([]wifi.ScannedNetwork, 0, len(networks))
	for _, n := range networks {
		k := key{strings.ToLower(n.BSSID), n.SSID}
		if i, seen := at[k]; seen {
			if n.Signal > deduped[i].Signal {
				deduped[i] = n
			}
			continue
		}
		at[k] = len(deduped)
		deduped = append(deduped, n)
	}
	return deduped
}
