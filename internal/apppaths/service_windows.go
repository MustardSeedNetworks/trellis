// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package apppaths

import (
	"fmt"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// UnderService reports whether this process was started by the Service
// Control Manager.
func UnderService() bool {
	inService, err := svc.IsWindowsService()
	return err == nil && inService
}

// serviceLogFile is where the Windows service logs. A service has no console,
// and its profile is not somewhere an operator looks, so the log sits beside
// the data directory under %ProgramData%\Trellis.
func serviceLogFile() (string, error) {
	dir, err := ServiceLogDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "trellisd.log"), nil
}

// ServiceLogDir is the directory the Windows service logs to,
// %ProgramData%\Trellis\logs. An installer step creates it, and the service
// does when it is missing.
func ServiceLogDir() (string, error) {
	root, err := programDataRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "logs"), nil
}

// platformDataDir is %ProgramData%\Trellis\data for the service and every
// CLI verb alike: there is one store per host, so `trellisd setup` run from
// an elevated prompt opens the store the service does, and an installer that
// sets no environment still finds it.
func platformDataDir() (string, error) {
	root, err := programDataRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "data"), nil
}

// programDataRoot is %ProgramData%\Trellis, read through the known-folder API
// rather than the environment, which the caller controls.
func programDataRoot() (string, error) {
	programData, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return "", fmt.Errorf("resolve ProgramData: %w", err)
	}
	return filepath.Join(programData, appName), nil
}
