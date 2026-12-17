// SPDX-License-Identifier: BUSL-1.1

//go:build linux || windows

package capture

import "github.com/MustardSeedNetworks/foundation/pkg/dot11"

// What a BSS advertises, in the vocabulary core/wifi records. foundation's
// dot11 decodes the elements into facts; naming them is trellis policy.

// securityLabel names the strongest scheme a BSS advertises.
//
// "Strongest" matters for transition modes: an AP offering both SAE and PSK is
// a WPA3 network that still accepts WPA2 clients, and reporting it as WPA2
// would understate what the site actually supports.
func securityLabel(p dot11.Protection) string {
	var sae, owe, enterprise, psk bool
	for _, akm := range p.AKMs {
		switch akm {
		case dot11.AKMSAE, dot11.AKMFTSAE, dot11.AKMSAEExt, dot11.AKMFTSAEExt:
			sae = true
		case dot11.AKMOWE:
			owe = true
		case dot11.AKMPSK, dot11.AKMFTPSK, dot11.AKMPSKSHA256:
			psk = true
		case dot11.AKM8021X, dot11.AKMFT8021X, dot11.AKM8021XSHA256,
			dot11.AKM8021XSuiteB, dot11.AKM8021XSuiteB192, dot11.AKMFT8021XSHA384:
			enterprise = true
		}
	}

	switch {
	case sae:
		return "WPA3"
	case owe:
		return "OWE"
	case p.RSN && enterprise && !psk:
		return "Enterprise"
	case p.RSN:
		return "WPA2"
	case p.WPA:
		return "WPA"
	case p.Privacy:
		return "WEP"
	default:
		return "Open"
	}
}

// channelUtilizationScale converts the BSS Load element's 0-255 reading to a
// percentage.
const channelUtilizationScale = 255

// channelUtilization is the share of the beacon interval an AP measured its
// own channel busy, as a percentage, from its BSS Load element (802.11
// 11.10.2).
//
// It is the only utilisation figure a scan can yield. The alternative — an
// nl80211 survey dump — measures the channel the adapter is parked on and
// nothing else, so it says nothing about the other channels a walk sees, and it
// has no equivalent on the other two platforms. Not every AP advertises the
// element, and CoreWLAN hands back no raw elements at all, so the absence of a
// reading is nil rather than a zero that would read as an idle channel.
func channelUtilization(bss dot11.BSS) *int {
	if !bss.HasBSSLoad {
		return nil
	}
	percent := int(bss.ChannelUtilization) * 100 / channelUtilizationScale
	return &percent
}
