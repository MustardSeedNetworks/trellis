// SPDX-License-Identifier: BUSL-1.1

//go:build !linux

package capture

// RequireCapabilities has nothing to check: only Linux gates scanning on a
// capability, and only Linux has a monitor mode.
func RequireCapabilities(Mode) error { return nil }
