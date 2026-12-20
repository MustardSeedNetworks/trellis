// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	rootspassword "github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

const setupUsage = `Usage: trellisd setup [--username NAME] --generate-password
       trellisd setup [--username NAME] --password-stdin

Creates the operator account without the browser, for a headless or scripted
install. The username defaults to admin. --generate-password prints a random
password once; --password-stdin reads the first line of standard input. Run it with the same TRELLIS_DATA_DIR
the daemon uses, while the daemon is stopped. On Linux, run as root for the
service (sudo systemctl stop trellisd first); it writes as the trellis account.

Flags:
`

// setupCommand runs `trellisd setup` and returns the exit code.
func setupCommand(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trellisd setup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	username := fs.String("username", setupcode.DefaultUsername, "the operator's username")
	generate := fs.Bool("generate-password", false, "generate a random password and print it once")
	fromStdin := fs.Bool("password-stdin", false, "read the password from the first line of standard input")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), setupUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(stdout)
			fs.Usage()
			return exitOK
		}
		return exitUsage
	}
	switch {
	case fs.NArg() > 0:
		_, _ = fmt.Fprintf(stderr, "trellisd setup: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	case *generate == *fromStdin:
		_, _ = fmt.Fprintln(stderr, "trellisd setup: give exactly one of --generate-password and --password-stdin")
		return exitUsage
	}

	var password string
	var err error
	if *generate {
		password, err = setupcode.GeneratePassword()
	} else {
		password, err = setupcode.ReadPassword(stdin)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd setup: %v\n", err)
		return exitFailure
	}

	if err := claimAccount(ctx, *username, password); err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd setup: %v\n", err)
		return exitFailure
	}
	if *generate {
		_, _ = fmt.Fprintf(stdout, "Operator %q created. Password (shown once, store it now):\n%s\n", *username, password)
	} else {
		_, _ = fmt.Fprintf(stdout, "Operator %q created.\n", *username)
	}
	return exitOK
}

// claimAccount claims the store under the data directory, holding the
// instance lock so it cannot race a running daemon claiming it through the
// setup page.
func claimAccount(ctx context.Context, username, password string) error {
	dataDir, err := resolveDataDir()
	if err != nil {
		return err
	}
	if err := becomeServiceAccount(dataDir); err != nil {
		return err
	}
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		if held, ok := errors.AsType[*instance.HeldError](err); ok {
			return fmt.Errorf("%w; stop it first, or finish setup in the browser", held)
		}
		return err
	}
	defer func() { _ = lock.Release() }()

	trust, err := auth.Trust()
	if err != nil {
		return err
	}
	store, err := auth.OpenStore(dataDir, trust)
	if err != nil {
		return err
	}
	if err := auth.Claim(ctx, store, username, password, rootspassword.Hash); err != nil {
		if errors.Is(err, credstore.ErrClaimed) {
			return fmt.Errorf("trellis is already set up; to reset a forgotten password use recovery from the sign-in page: %w", err)
		}
		return err
	}
	return nil
}
