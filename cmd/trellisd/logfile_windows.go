// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import "github.com/MustardSeedNetworks/roots/pkg/securedir"

// logTrust is the service's trust: its only Windows log file sits under the
// directory install.ps1 secured, and the log is opened through securedir so a
// planted link cannot redirect the service's writes. The service does not
// create that directory, so a missing one fails the start rather than being
// built under whatever the parent inherits.
func logTrust() (*securedir.Options, error) {
	trust, err := serviceTrust()
	if err != nil {
		return nil, err
	}
	return &trust, nil
}
