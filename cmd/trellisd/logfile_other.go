// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import "github.com/MustardSeedNetworks/roots/pkg/securedir"

// logTrust is nil off Windows: the log directory is created owner-only.
func logTrust() (*securedir.Options, error) { return nil, nil }
