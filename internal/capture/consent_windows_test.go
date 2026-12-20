// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package capture

import "testing"

func TestConsentOf(t *testing.T) {
	tests := []struct {
		values []string
		want   Consent
	}{
		{[]string{"Allow", "Allow", "Allow"}, ConsentGranted},
		{[]string{"Deny", "Allow", "Allow"}, ConsentDenied},
		{[]string{"Allow", "Allow", "Deny"}, ConsentDenied},
		{[]string{"Allow", "", "Allow"}, ConsentNotDetermined},
		{[]string{"", "Deny", ""}, ConsentDenied},
	}
	for _, tt := range tests {
		if got := consentOf(tt.values...); got != tt.want {
			t.Errorf("consentOf(%q) = %v, want %v", tt.values, got, tt.want)
		}
	}
}
