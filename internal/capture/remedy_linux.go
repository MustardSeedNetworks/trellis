// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

// PermissionRemedy is the Linux answer: triggering a scan is a privileged
// nl80211 operation, and the trellisd service holds the capability for it in
// its unit (ADR-0015).
const PermissionRemedy = "Trellis needs CAP_NET_ADMIN to scan. " + CapabilityRemedy
