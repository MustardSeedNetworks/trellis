// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

// prepareDefaultDataDir changes nothing off Windows: the Linux package creates
// the service's state directory, and the macOS default is the operator's own.
func prepareDefaultDataDir(string) error { return nil }
