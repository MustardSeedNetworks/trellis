// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"errors"
	"strings"
	"testing"

	"github.com/mdlayher/genetlink"
	"github.com/mdlayher/genetlink/genltest"
	"github.com/mdlayher/netlink"
)

// interfaceDump answers NL80211_CMD_GET_INTERFACE with one message per
// interface, as the kernel does.
func interfaceDump(t *testing.T, ifaces ...map[uint16]uint32) *genetlink.Conn {
	t.Helper()
	names := map[uint32]string{3: "wlan0", 4: "wlan1", 5: "trlmon0"}
	return genltest.Dial(func(greq genetlink.Message, _ netlink.Message) ([]genetlink.Message, error) {
		if greq.Header.Command != nl80211CmdGetInterface {
			return nil, nil
		}
		msgs := make([]genetlink.Message, 0, len(ifaces))
		for _, attrs := range ifaces {
			ae := netlink.NewAttributeEncoder()
			for typ, v := range attrs {
				ae.Uint32(typ, v)
			}
			ae.String(nl80211AttrIfname, names[attrs[nl80211AttrIfindex]])
			data, err := ae.Encode()
			if err != nil {
				t.Fatalf("encode interface: %v", err)
			}
			msgs = append(msgs, genetlink.Message{Data: data})
		}
		return msgs, nil
	})
}

func TestWirelessInterfaceByName(t *testing.T) {
	ifaces := []map[uint16]uint32{
		{nl80211AttrIfindex: 3, nl80211AttrIftype: nl80211IftypeStation, nl80211AttrWiphy: 0},
		{nl80211AttrIfindex: 5, nl80211AttrIftype: nl80211IftypeMonitor, nl80211AttrWiphy: 0},
		{nl80211AttrIfindex: 4, nl80211AttrIftype: nl80211IftypeStation, nl80211AttrWiphy: 1},
	}
	tests := []struct {
		name      string
		want      string
		wantWiphy uint32
		wantErr   error
	}{
		{"", "wlan0", 0, nil},
		{"wlan1", "wlan1", 1, nil},
		{"trlmon0", "", 0, ErrNoInterface},
		{"eth0", "", 0, ErrNoInterface},
	}
	for _, tt := range tests {
		t.Run("name="+tt.name, func(t *testing.T) {
			conn := interfaceDump(t, ifaces...)
			defer func() { _ = conn.Close() }()

			got, err := wirelessInterface(conn, testFamily(), tt.name)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("wirelessInterface(%q) error = %v, want %v", tt.name, err, tt.wantErr)
			}
			if got.name != tt.want || got.wiphy != tt.wantWiphy {
				t.Errorf("wirelessInterface(%q) = %s on phy %d, want %s on phy %d",
					tt.name, got.name, got.wiphy, tt.want, tt.wantWiphy)
			}
		})
	}
}

func TestCapabilityCommandNamesWhatEachModeNeeds(t *testing.T) {
	tests := []struct {
		mode Mode
		want string
	}{
		{ModeScan, "sudo setcap cap_net_admin+ep /"},
		{ModeMonitor, "sudo setcap cap_net_admin,cap_net_raw+ep /"},
	}
	for _, tt := range tests {
		if got := CapabilityCommand(tt.mode); !strings.HasPrefix(got, tt.want) {
			t.Errorf("CapabilityCommand(%s) = %q, want it to start %q and name the executable by path", tt.mode, got, tt.want)
		}
	}
}

// A process holding every capability, as root does, needs no command; one
// without them is told the command. Which of the two this test runs as is the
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
		case !holds && (!isCapErr || capErr.Command != CapabilityCommand(mode)):
			t.Errorf("RequireCapabilities(%s) = %v, want a CapabilityError carrying %q", mode, err, CapabilityCommand(mode))
		}
	}
}
