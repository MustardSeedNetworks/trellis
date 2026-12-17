// SPDX-License-Identifier: BUSL-1.1

//go:build linux || windows

package capture

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/dot11"
)

// Element IDs and the Capability Information privacy bit the fixtures build
// with (IEEE 802.11-2020 Table 9-92).
const (
	elemSSID    = 0
	elemBSSLoad = 11
	elemRSN     = 48
	elemVendor  = 221

	capabilityPrivacy = 0x0010
)

// IEEE AKM suite types the fixtures advertise.
const (
	akmDot1X          = byte(dot11.AKM8021X)
	akmPSK            = byte(dot11.AKMPSK)
	akmDot1XSHA256    = byte(dot11.AKM8021XSHA256)
	akmSAE            = byte(dot11.AKMSAE)
	akmDot1XSuiteB192 = byte(dot11.AKM8021XSuiteB192)
	akmOWE            = byte(dot11.AKMOWE)
	akmSAEExt         = byte(dot11.AKMSAEExt)
	akmFTPSK          = byte(dot11.AKMFTPSK)
)

// ie builds one information element.
//
// An element's length field is a single byte, so a fixture longer than 255
// bytes could not exist on the air either — hence the check rather than a
// silent truncation.
func ie(id byte, data ...byte) []byte {
	return append([]byte{id, uint8Len(data)}, data...)
}

// uint8Len is the length field of an information element. It saturates rather
// than wrapping, because a fixture that long is a mistake in the test and a
// silently wrapped length would make the parser look broken instead.
func uint8Len(data []byte) uint8 {
	switch n := len(data); {
	case n > math.MaxUint8:
		return math.MaxUint8
	case n < 0:
		return 0
	default:
		return uint8(n)
	}
}

// uint16Count is the same for a two-byte count field.
func uint16Count(n int) uint16 {
	switch {
	case n > math.MaxUint16:
		return math.MaxUint16
	case n < 0:
		return 0
	default:
		return uint16(n)
	}
}

// rsnIE builds an RSN element advertising the given IEEE AKM suite types.
func rsnIE(akms ...byte) []byte {
	var b bytes.Buffer
	b.Write([]byte{0x01, 0x00})             // version 1
	b.Write([]byte{0x00, 0x0f, 0xac, 0x04}) // group cipher CCMP
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	b.Write([]byte{0x00, 0x0f, 0xac, 0x04}) // one pairwise cipher, CCMP
	_ = binary.Write(&b, binary.LittleEndian, uint16Count(len(akms)))
	for _, akm := range akms {
		b.Write([]byte{0x00, 0x0f, 0xac, akm})
	}
	b.Write([]byte{0x00, 0x00}) // RSN capabilities
	return ie(elemRSN, b.Bytes()...)
}

// TestSecurityLabel runs the decoded elements through trellis's naming, so a
// fixture is the bytes an AP sends and the assertion is what a survey stores.
func TestSecurityLabel(t *testing.T) {
	t.Parallel()

	wpaVendor := ie(elemVendor, 0x00, 0x50, 0xf2, 0x01, 0x01, 0x00)

	tests := []struct {
		name       string
		blob       []byte
		capability uint16
		want       string
	}{
		{"open", ie(elemSSID, 'a'), 0, "Open"},
		{"WEP is privacy without RSN or WPA", ie(elemSSID, 'a'), capabilityPrivacy, "WEP"},
		{"WPA2 personal", rsnIE(akmPSK), capabilityPrivacy, "WPA2"},
		{"WPA2 personal with fast transition", rsnIE(akmFTPSK), capabilityPrivacy, "WPA2"},
		{"WPA3 personal", rsnIE(akmSAE), capabilityPrivacy, "WPA3"},
		// Wi-Fi 7 APs may advertise only the SAE extended-key suite.
		{"WPA3 personal, SAE extended key only", rsnIE(akmSAEExt), capabilityPrivacy, "WPA3"},
		// The case that decides whether a site reads as WPA3-capable: an AP
		// offering both is WPA3 that still accepts WPA2 clients.
		{"WPA3 transition reports as WPA3", rsnIE(akmSAE, akmPSK), capabilityPrivacy, "WPA3"},
		{"enterprise", rsnIE(akmDot1X), capabilityPrivacy, "Enterprise"},
		{"enterprise SHA256", rsnIE(akmDot1XSHA256), capabilityPrivacy, "Enterprise"},
		{"WPA3 enterprise Suite B", rsnIE(akmDot1XSuiteB192), capabilityPrivacy, "Enterprise"},
		{"enterprise alongside PSK reads as WPA2", rsnIE(akmDot1X, akmPSK), capabilityPrivacy, "WPA2"},
		{"OWE is not Open", rsnIE(akmOWE), capabilityPrivacy, "OWE"},
		{"original WPA", wpaVendor, capabilityPrivacy, "WPA"},
		// A non-WPA vendor element must not be mistaken for WPA.
		{"unrelated vendor element", ie(elemVendor, 0x00, 0x10, 0x18, 0x02), 0, "Open"},
		{"RSN wins over the legacy WPA element", append(rsnIE(akmPSK), wpaVendor...), capabilityPrivacy, "WPA2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := securityLabel(dot11.ParseBSS(tt.blob, tt.capability, 0).Protection)
			if got != tt.want {
				t.Errorf("securityLabel = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestChannelUtilization covers the BSS Load element, the only
// channel-utilisation reading available from a scan: the AP advertises how busy
// it saw its own channel, so a client learns it without a survey-dump call and
// without listening on every channel itself.
func TestChannelUtilization(t *testing.T) {
	t.Parallel()

	// BSS Load is station count (2 bytes), channel utilisation (1 byte, 0-255),
	// available admission capacity (2 bytes).
	bssLoad := func(stations uint16, utilization byte) []byte {
		var count [2]byte
		binary.LittleEndian.PutUint16(count[:], stations)
		return ie(elemBSSLoad, count[0], count[1], utilization, 0x00, 0x00)
	}

	tests := []struct {
		name     string
		elements []byte
		want     int
		wantOK   bool
	}{
		{name: "absent leaves it unknown", elements: ie(elemSSID, 'a')},
		{name: "idle channel", elements: bssLoad(0, 0), want: 0, wantOK: true},
		{name: "half busy", elements: bssLoad(4, 128), want: 50, wantOK: true},
		{name: "saturated", elements: bssLoad(30, 255), want: 100, wantOK: true},
		{
			name:     "truncated element is not a reading",
			elements: ie(elemBSSLoad, 0x00, 0x00),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := channelUtilization(dot11.ParseBSS(tc.elements, 0, 0))
			if (got != nil) != tc.wantOK {
				t.Fatalf("reported = %v, want %v", got != nil, tc.wantOK)
			}
			if got != nil && *got != tc.want {
				t.Errorf("utilization = %d%%, want %d%%", *got, tc.want)
			}
		})
	}
}
