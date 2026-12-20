// SPDX-License-Identifier: BUSL-1.1

//go:build !linux

package main

import (
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// becomeServiceAccount changes nothing off Linux: the Windows service's data
// directory belongs to SYSTEM and Administrators, which an elevated setup is,
// and the macOS app's to the operator who runs it.
func becomeServiceAccount(string) error { return nil }

// readerTrust is the process's own trust off Linux, where the service's data
// directory belongs to an account an elevated process already trusts.
func readerTrust(string) (securedir.Options, error) { return auth.Trust() }
