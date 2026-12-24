// SPDX-License-Identifier: BUSL-1.1

//go:build !linux

package main

import (
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
)

// becomeServiceAccount changes nothing off Linux: the Windows service's data
// directory belongs to SYSTEM and Administrators, which an elevated setup is,
// and the macOS app's to the operator who runs it.
func becomeServiceAccount(string) error { return nil }

// readerTrust is [keyTrust] off Linux, where the service's data directory belongs
// to an account an elevated process already trusts. The updater's folders are made
// with it, and the Windows service has to be able to use them later.
func readerTrust(dataDir string) (securedir.Options, error) { return keyTrust(dataDir) }
