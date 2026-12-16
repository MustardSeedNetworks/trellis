// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

// PermissionRemedy is the Linux answer: triggering a scan is a privileged
// nl80211 operation, so the process needs the capability rather than a setting
// somebody has to click. A file capability applies when the executable next
// starts, hence the restart.
var PermissionRemedy = "Grant trellisd CAP_NET_ADMIN with `" + CapabilityCommand(ModeScan) +
	"`, then restart Trellis, or run it as root."
