// SPDX-License-Identifier: BUSL-1.1

package capture

// Consent is the state of the OS location consent that decides whether a scan
// can name networks (ADR-0015 #10).
type Consent int

const (
	// ConsentNotApplicable is an OS with no such consent: Linux.
	ConsentNotApplicable Consent = iota
	ConsentGranted
	ConsentDenied
	// ConsentNotDetermined is a consent never asked for yet.
	ConsentNotDetermined
	// ConsentUnknown is a state that cannot be read now, such as a Windows
	// service with no scan helper connected.
	ConsentUnknown
)
