// SPDX-License-Identifier: BUSL-1.1

//go:build !linux

package main

import (
	"fmt"
	"io"
)

// migrateDataCommand refuses off Linux: only the Linux user unit kept surveys
// in a home directory the service cannot read (ADR-0015).
func migrateDataCommand(_ []string, _, stderr io.Writer) int {
	_, _ = fmt.Fprintln(stderr, "trellisd migrate-data: only available on Linux")
	return exitUsage
}
