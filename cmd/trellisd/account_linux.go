// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package main

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// serviceUser is the account trellisd.service runs as.
const serviceUser = "trellis"

// becomeServiceAccount makes a root process that works on the service's data
// directory continue as the trellis account, so what it writes there is the
// service's: the credential store trusts only files its own account owns, and
// a root-owned one would stop the service from starting. Anything else, and a
// process that is not root, is left as it is.
func becomeServiceAccount(dataDir string) error {
	if os.Geteuid() != 0 || dataDir != apppaths.ServiceDataDir {
		return nil
	}
	account, err := user.Lookup(serviceUser)
	if err != nil {
		return fmt.Errorf("%s belongs to the %s account, which does not exist; install the package: %w",
			dataDir, serviceUser, err)
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return err
	}
	// Groups, then group, then user: once the user changes, the rest cannot.
	// Go applies each to every thread of the process.
	if err := syscall.Setgroups(nil); err != nil {
		return fmt.Errorf("drop supplementary groups: %w", err)
	}
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("become group %s: %w", serviceUser, err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("become %s: %w", serviceUser, err)
	}
	return nil
}
