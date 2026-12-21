// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package apppaths

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// UnderService is always false off Windows: the Linux service logs to the
// journal, and macOS runs the app bundle.
func UnderService() bool { return false }

func serviceLogFile() (string, error) { return "", nil }

func platformDataDir() (string, error) {
	if runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		return filepath.Join(home, HomeDataDir()), nil
	}
	// The system service's state directory (ADR-0015). It is the default
	// rather than only the unit's environment, so `trellisd setup` run by an
	// administrator opens the store the service does.
	return ServiceDataDir, nil
}
