// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package capture

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// consentStore is where Windows records the Location consent: the device-wide
// switch under HKLM, and under HKCU the user's own switch and, beneath it,
// "Let desktop apps access your location", which is the one Native Wifi
// checks for a program like trellisd.
const consentStore = `SOFTWARE\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\location`

// LocationConsent reads the signed-in user's Location consent now. It answers
// for the user whose registry hive the process sees, so the service, whose
// HKCU is SYSTEM's, asks the scan helper instead (ADR-0015).
func LocationConsent() Consent {
	return consentOf(
		consentValue(registry.LOCAL_MACHINE, consentStore),
		consentValue(registry.CURRENT_USER, consentStore),
		consentValue(registry.CURRENT_USER, consentStore+`\NonPackaged`),
	)
}

// consentOf combines the three switches: any "Deny" denies, all "Allow"
// grants, and an unset switch means Windows has not recorded a choice.
func consentOf(values ...string) Consent {
	granted := true
	for _, v := range values {
		switch v {
		case "Deny":
			return ConsentDenied
		case "Allow":
		default:
			granted = false
		}
	}
	if granted {
		return ConsentGranted
	}
	return ConsentNotDetermined
}

func consentValue(root registry.Key, path string) string {
	key, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer func() { _ = key.Close() }()
	value, _, err := key.GetStringValue("Value")
	if errors.Is(err, registry.ErrNotExist) {
		return ""
	}
	return value
}
