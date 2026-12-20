// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

// Command trellis-scanhelper is the Windows scan helper (ADR-0015 #7). macOS
// and Linux scan inside trellisd.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "trellis-scanhelper runs on Windows only; trellisd scans itself here")
	os.Exit(2)
}
