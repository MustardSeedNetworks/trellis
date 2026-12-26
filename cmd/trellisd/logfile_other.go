// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import "github.com/MustardSeedNetworks/roots/pkg/securedir"

// logTrust is nil off Windows: the log directory is created owner-only.
func logTrust() (*securedir.Options, error) { return nil, nil }

// serviceDirsOn is dataDir alone off Windows, where a service starts on it.
func serviceDirsOn(dataDir string) ([]string, error) { return []string{dataDir}, nil }
