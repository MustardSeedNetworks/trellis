// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"strings"

	"golang.org/x/sys/unix"
)

// capability is one Linux capability a mode needs.
type capability struct {
	bit  int
	name string
}

var (
	// capNetAdmin triggers a scan, and creates, raises and retunes the
	// monitor interface.
	capNetAdmin = capability{unix.CAP_NET_ADMIN, "cap_net_admin"}
	// capNetRaw opens the AF_PACKET socket a monitor sweep reads frames from.
	capNetRaw = capability{unix.CAP_NET_RAW, "cap_net_raw"}
)

// capabilitiesFor is what reading an adapter in mode takes.
func capabilitiesFor(mode Mode) []capability {
	if mode == ModeMonitor {
		return []capability{capNetAdmin, capNetRaw}
	}
	return []capability{capNetAdmin}
}

// RequireCapabilities refuses a mode this process cannot read an adapter in,
// with a [CapabilityError]. trellisd.service holds both capabilities from its
// unit (ADR-0015), so this refuses only a trellisd started another way.
func RequireCapabilities(mode Mode) error {
	effective, err := effectiveCapabilities()
	if err != nil {
		return err
	}
	var missing []string
	for _, c := range capabilitiesFor(mode) {
		if effective&(1<<c.bit) == 0 {
			missing = append(missing, strings.ToUpper(c.name))
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return &CapabilityError{Mode: mode, Missing: missing}
}

// effectiveCapabilities is this process's effective set; every capability it
// needs is below 32, in the first word.
func effectiveCapabilities() (uint32, error) {
	header := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	var data [2]unix.CapUserData
	if err := unix.Capget(&header, &data[0]); err != nil {
		return 0, err
	}
	return data[0].Effective, nil
}
