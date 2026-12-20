// SPDX-License-Identifier: BUSL-1.1

//go:build (!darwin && !windows) || (darwin && !cgo)

package capture

// LocationConsent is not applicable: Linux gates scanning on a capability,
// which the service unit grants, not on a user's consent. A macOS build made
// with CGO_ENABLED=0 has no capture backend at all (see capture_other.go), so
// there is no consent for it to read either.
func LocationConsent() Consent { return ConsentNotApplicable }
