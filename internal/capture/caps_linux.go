// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"os"
	"path/filepath"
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
// with a [CapabilityError] naming the command that grants it. trellisd runs as
// the operator and cannot grant itself a capability, so the answer is always a
// command for them to run.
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
	return &CapabilityError{Mode: mode, Missing: missing, Command: CapabilityCommand(mode)}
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

// CapabilityCommand is the line that lets this executable read an adapter in
// mode. setcap refuses a symbolic link, so it names the file the link reaches.
func CapabilityCommand(mode Mode) string {
	names := make([]string, 0, 2)
	for _, c := range capabilitiesFor(mode) {
		names = append(names, c.name)
	}
	return "sudo setcap " + strings.Join(names, ",") + "+ep " + executablePath()
}

func executablePath() string {
	exe, err := os.Executable()
	if err != nil {
		return os.Args[0]
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}
	return exe
}
