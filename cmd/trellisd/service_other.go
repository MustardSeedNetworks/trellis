// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"fmt"
	"io"
)

// serviceCommand refuses on every platform but Windows. Linux's service is
// trellisd.service, which the package manages, and macOS runs the app bundle
// (ADR-0015).
func serviceCommand(args []string, _, stderr io.Writer) int {
	if _, err := parseServiceAction(args); err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd service: %v\n", err)
		return exitUsage
	}
	_, _ = fmt.Fprintln(stderr, "trellisd service: only available on Windows; on Linux the package runs trellisd.service, on macOS open the app")
	return exitUsage
}

// serviceDataDir is "" off Windows: trellisd.service sets no
// TRELLIS_DATA_DIR, and macOS has no in-place update.
func serviceDataDir() (string, error) { return "", nil }
