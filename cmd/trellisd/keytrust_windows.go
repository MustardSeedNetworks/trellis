// SPDX-License-Identifier: BUSL-1.1

package main

import (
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
// or would use once it is installed. When it cannot tell, it is: the other mistake
// would keep the service from starting. A user who may not look at the service's has
// their own.
func isServiceDataDir(dataDir string) (bool, error) {
	service, err := serviceDataDir()
	if (err == nil && service == "") || securedir.OutOfSight(err) {
		service, err = apppaths.DataDir()
	}
	return err == nil && securedir.MayBeSameFile(dataDir, service), err
}
