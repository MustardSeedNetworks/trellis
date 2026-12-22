// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"path/filepath"
	"strings"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// keyTrust is who may read a TLS key restored under dataDir: the account the
// daemon there runs as. The service is LocalSystem, which securedir always
// trusts, and it refuses a key that the administrator who ran the command can
// read. Any other directory is served by whoever runs trellisd on it.
func keyTrust(dataDir string) (securedir.Options, error) {
	service, err := serviceDataDir()
	if err == nil && service == "" {
		service, err = apppaths.DataDir()
	}
	if err != nil {
		return securedir.Options{}, err
	}
	if strings.EqualFold(filepath.Clean(dataDir), filepath.Clean(service)) {
		return securedir.Options{}, nil
	}
	return auth.Trust()
}
