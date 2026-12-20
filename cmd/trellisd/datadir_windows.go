// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"errors"
	"io/fs"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
)

// serviceTrust is SYSTEM and Administrators, securedir's default: only they
// may own or write the service's data directory (ADR-0015).
var serviceTrust = securedir.Options{}

// verifyDataDir fails closed on the data directory and returns its canonical
// path under trust; the service passes serviceTrust. install.ps1 creates the
// directory owned by Administrators, and the service never creates the directory, because a service must not create it
// under whatever the parent inherits; securedir.Ensure is the installer's
// call for that reason, and the service only verifies.
func verifyDataDir(dir string, trust securedir.Options) (string, error) {
	canonical, err := securedir.Canonical(dir, trust)
	if err == nil {
		err = securedir.Verify(canonical, trust)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("does not exist; run install.ps1")
	}
	return canonical, err
}
