// SPDX-License-Identifier: BUSL-1.1

//go:build darwin && cgo

package capture

import "github.com/MustardSeedNetworks/roots/pkg/corewlan"

// LocationConsent reads Trellis.app's Location Services authorization now,
// without asking for it, so a grant or revocation in System Settings shows on
// the next call.
func LocationConsent() Consent {
	return consentFrom(corewlan.AuthorizationStatus())
}

func consentFrom(a corewlan.Authorization) Consent {
	switch a {
	case corewlan.AuthAuthorized:
		return ConsentGranted
	case corewlan.AuthDenied, corewlan.AuthRestricted:
		return ConsentDenied
	case corewlan.AuthNotDetermined:
		return ConsentNotDetermined
	default:
		return ConsentUnknown
	}
}
