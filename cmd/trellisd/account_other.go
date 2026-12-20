// SPDX-License-Identifier: BUSL-1.1

//go:build !linux

package main

// becomeServiceAccount changes nothing off Linux: the Windows service's data
// directory belongs to SYSTEM and Administrators, which an elevated setup is,
// and the macOS app's to the operator who runs it.
func becomeServiceAccount(string) error { return nil }
