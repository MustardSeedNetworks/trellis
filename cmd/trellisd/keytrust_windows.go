// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// keyTrust is who may use what this process writes under dataDir, a restored TLS
// key among it: the account the daemon there runs as. The service is LocalSystem,
// which securedir always trusts, and it refuses a file or folder that the
// administrator who ran a command has access to. Any other directory is served by
// whoever runs trellisd on it. dataDir is a data directory, not one below it.
func keyTrust(dataDir string) (securedir.Options, error) {
	ours, err := isServiceDataDir(dataDir)
	if err != nil || ours {
		return securedir.Options{}, err
	}
	return auth.Trust()
}

// isServiceDataDir reports whether dataDir is the data directory the service uses,
// or would use once it is installed.
func isServiceDataDir(dataDir string) (bool, error) {
	service, err := serviceDataDir()
	if (err == nil && service == "") || outOfSight(err) {
		service, err = apppaths.DataDir()
	}
	return err == nil && sameFolder(dataDir, service), err
}

// sameFolder reports whether a and b name one folder: a short name, a \\?\ prefix
// or a junction is another name for it. While either is not there, as with a
// junction to a folder still to be made, they are compared by name only. When a name
// cannot be looked at because access is denied and the process is not elevated, it
// is compared by name only too. When it cannot tell otherwise, they count as one:
// the other mistake would keep the service from starting.
func sameFolder(a, b string) bool {
	first, firstErr := os.Stat(a)
	second, secondErr := os.Stat(b)
	if firstErr == nil && secondErr == nil {
		return os.SameFile(first, second)
	}
	for _, err := range []error{firstErr, secondErr} {
		if err != nil && !errors.Is(err, fs.ErrNotExist) && !outOfSight(err) {
			return true
		}
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// outOfSight reports that err keeps a user who is no administrator from looking at
// the service or its folder. Such a user runs trellisd over a folder of their own,
// and could not write to the service's. The service runs as LocalSystem, whose
// token is elevated, so it is never on this side.
func outOfSight(err error) bool {
	return errors.Is(err, fs.ErrPermission) && !windows.GetCurrentProcessToken().IsElevated()
}
