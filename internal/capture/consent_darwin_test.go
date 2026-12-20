// SPDX-License-Identifier: BUSL-1.1

//go:build darwin && cgo

package capture

import (
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/corewlan"
)

func TestConsentFrom(t *testing.T) {
	tests := []struct {
		in   corewlan.Authorization
		want Consent
	}{
		{corewlan.AuthAuthorized, ConsentGranted},
		{corewlan.AuthDenied, ConsentDenied},
		{corewlan.AuthRestricted, ConsentDenied},
		{corewlan.AuthNotDetermined, ConsentNotDetermined},
		{corewlan.Authorization(99), ConsentUnknown},
	}
	for _, tt := range tests {
		if got := consentFrom(tt.in); got != tt.want {
			t.Errorf("consentFrom(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
