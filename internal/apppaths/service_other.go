// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package apppaths

// UnderService is always false off Windows: the Linux service logs to the
// journal, and macOS runs the app bundle.
func UnderService() bool { return false }

func serviceLogFile() (string, error) { return "", nil }
