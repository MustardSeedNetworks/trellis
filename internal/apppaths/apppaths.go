// SPDX-License-Identifier: BUSL-1.1

// Package apppaths resolves where trellisd keeps its data and its log on the
// host it is running on.
//
// It exists because trellisd is launched two very different ways on macOS. From
// a terminal it behaves like any daemon. Launched as the signed application
// bundle — which is the only way macOS will let it read Wi-Fi network names
// (docs/10-WIFI-CAPTURE) — LaunchServices sets the working directory to "/" and
// connects stdout and stderr to /dev/null. A relative data directory then
// resolves under the root of the filesystem, and every log line is discarded.
package apppaths

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// appName is the directory these paths are grouped under, in the capitalised
// form macOS expects under Application Support and Logs.
const appName = "Trellis"

// DataDir returns the default location for the survey store, as an absolute
// path: the app's per-user folder on macOS, %AppData%\Trellis on Windows (the
// service sets its own), and the service's state directory on Linux.
//
// TRELLIS_DATA_DIR overrides it. Nothing here reads the working directory —
// see the package comment for why that is not an option.
func DataDir() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		return filepath.Join(home, HomeDataDir()), nil

	case "windows":
		// %AppData%. os.UserConfigDir is the only Go API that reads the
		// known-folder path rather than assuming a layout under the profile.
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve application data directory: %w", err)
		}
		return filepath.Join(dir, appName), nil

	default:
		// The system service's state directory (ADR-0015). It is the default
		// rather than only the unit's environment, so `trellisd setup` run by
		// an administrator opens the store the service does.
		return ServiceDataDir, nil
	}
}

// ServiceDataDir is where trellisd.service keeps its data on Linux, owned by
// the trellis account.
const ServiceDataDir = "/var/lib/trellis"

// HomeDataDir is the macOS default data directory relative to a user's home:
// what DataDir resolves to for that user. An installer running as root uses
// it to place a file for the console user without reading root's own home.
func HomeDataDir() string {
	return filepath.Join("Library", "Application Support", appName)
}

// LogFile returns the file trellisd should write its log to, or "" when writing
// to stdout is enough.
//
// Only a bundled macOS launch and the Windows service need a file: LaunchServices gives the process
// /dev/null for stdout and stderr, so a bundled daemon that logs to stdout is
// silent — including the warning that says a survey will record no network
// names. ~/Library/Logs is where the Console app looks.
func LogFile() (string, error) {
	if underService() {
		return serviceLogFile()
	}

	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable path: %w", err)
	}
	if !inBundle(exe) {
		return "", nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, "Library", "Logs", appName, "trellisd.log"), nil
}

// inBundle reports whether an executable path sits at the
// <name>.app/Contents/MacOS/<binary> position that makes LaunchServices, and
// therefore macOS privacy permissions, treat the process as that bundle.
func inBundle(exe string) bool {
	macOS := filepath.Dir(exe)
	contents := filepath.Dir(macOS)
	bundle := filepath.Dir(contents)

	return filepath.Base(macOS) == "MacOS" &&
		filepath.Base(contents) == "Contents" &&
		strings.HasSuffix(filepath.Base(bundle), ".app")
}
