// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// keyTrust is the process's own trust off Windows, where a restore already
// runs as the account the daemon does.
func keyTrust(string) (securedir.Options, error) { return auth.Trust() }
