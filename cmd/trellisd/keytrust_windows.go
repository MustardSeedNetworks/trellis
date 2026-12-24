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
// whoever runs trellisd on it, and so is this one without elevation, which cannot
// write what the service keeps.
func keyTrust(dataDir string) (securedir.Options, error) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return auth.Trust()
	}
	service, err := serviceDataDir()
	if err == nil && service == "" {
		service, err = apppaths.DataDir()
	}
	if err != nil {
		return securedir.Options{}, err
	}
	if sameFolder(dataDir, service) {
		return securedir.Options{}, nil
	}
	return auth.Trust()
}

// sameFolder reports whether a and b name one folder: a short name, a \\?\ prefix
// or a junction is another name for it. Folders that are not there yet are compared
// by name only. When it cannot tell, they count as one: the other mistake would
// keep the service from starting.
func sameFolder(a, b string) bool {
	first, firstErr := os.Stat(a)
	second, secondErr := os.Stat(b)
	if firstErr == nil && secondErr == nil {
		return os.SameFile(first, second)
	}
	for _, err := range []error{firstErr, secondErr} {
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return true
		}
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
