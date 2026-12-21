// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"golang.org/x/sys/windows"
)

// serviceTrust is SYSTEM and Administrators, securedir's default: only they
// may own or write the service's data directory (ADR-0015).
var serviceTrust = securedir.Options{}

// errNotElevated is what every verb that opens the default data directory
// reports from a prompt that is not elevated.
var errNotElevated = errors.New("run trellisd from an elevated prompt (Run as Administrator)")

// prepareDefaultDataDir makes the default data directory usable by this
// process. It belongs to SYSTEM and Administrators with no access for Users
// (it holds the TLS key and the credential store), so only an elevated
// process may use it. A missing one is created with that complete protected
// descriptor in one step, so it never exists under an inherited ACL; an
// existing one is left exactly as it is, for verifyDataDir to judge.
func prepareDefaultDataDir(dir string) error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return fmt.Errorf("the data directory %s is for Administrators only: %w", dir, errNotElevated)
	}
	_, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		err = securedir.Ensure(dir, serviceTrust)
	}
	if err != nil {
		return fmt.Errorf("data directory %s: %w", dir, err)
	}
	return nil
}

// verifyDataDir fails closed on the data directory and returns its canonical
// path under trust; the service passes serviceTrust. It never repairs: a
// directory someone else made or loosened is refused for an administrator to
// inspect.
func verifyDataDir(dir string, trust securedir.Options) (string, error) {
	canonical, err := securedir.Canonical(dir, trust)
	if err == nil {
		err = securedir.Verify(canonical, trust)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("does not exist")
	}
	return canonical, err
}
