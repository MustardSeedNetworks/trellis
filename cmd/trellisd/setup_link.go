// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"fmt"
	"io"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// The installer verbs under `trellisd setup`, which the packages run as root
// or LocalSystem (FR-F3). roots owns their flags, the wait and what they print.
const (
	setupLinkVerb  = "link"
	setupResetVerb = "reset"
)

// installerSetupCLI is roots' installer side of first run over the installed
// service's data directory: where its setup code is and whether it has its
// operator.
func installerSetupCLI(dataDir string) setupcode.CLI {
	paths := auth.PathsFor(dataDir)
	return setupcode.CLI{
		Program: "trellisd",
		Port:    defaultPort,
		Dir:     func() (string, error) { return paths.Setup, nil },
		Claimed: func() (bool, error) {
			trust, err := readerTrust(dataDir)
			if err != nil {
				return false, err
			}
			return credstore.ClaimedAt(paths.Store, credstore.Options{Trust: trust})
		},
		// `trellisd setup` of an earlier release left the store open to the
		// administrator who ran it, and the service refuses that.
		RestoreAccess: func() ([]string, error) {
			if ours, err := isServiceDataDir(dataDir); err != nil || !ours {
				return nil, err // a user's own directory keeps the user's access
			}
			return securedir.RestoreAccess(paths.Store, credstore.Files(), securedir.Options{})
		},
	}
}

// setupInstallerCommand runs `trellisd setup link` or `trellisd setup reset`
// over the installed service's data directory. Its exit status is roots'
// contract, which the packages key on: 0 done, 2 bad command line, 3 already
// set up, 4 no current code, 5 nobody at the console.
func setupInstallerCommand(ctx context.Context, verb string, args []string, stdout, stderr io.Writer) int {
	resolve := resolveDataDir
	if verb == setupResetVerb {
		// The check refuses the files whose access Reset is there to restore.
		resolve = func() (string, error) {
			dir, _, err := dataDirPath()
			return dir, err
		}
	}
	dataDir, err := resolve()
	if err == nil {
		err = runSetupInstaller(ctx, verb, dataDir, args, stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd setup %s: %v\n", verb, err)
	}
	return setupcode.ExitCode(err)
}

func runSetupInstaller(ctx context.Context, verb, dataDir string, args []string, stdout io.Writer) error {
	cli := installerSetupCLI(dataDir)
	if verb == setupResetVerb {
		cli.Dir = func() (string, error) { // checked, after Reset has restored
			dir, err := resolveDataDir()
			return auth.PathsFor(dir).Setup, err
		}
		return cli.Reset(ctx, stdout, args)
	}
	return cli.Link(ctx, stdout, args)
}
