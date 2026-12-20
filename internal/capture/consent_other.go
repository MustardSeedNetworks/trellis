// SPDX-License-Identifier: BUSL-1.1

//go:build !darwin && !windows

package capture

// LocationConsent is not applicable: Linux gates scanning on a capability,
// which the service unit grants, not on a user's consent.
func LocationConsent() Consent { return ConsentNotApplicable }
