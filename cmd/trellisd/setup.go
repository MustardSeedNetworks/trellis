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
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

const setupUsage = `Usage: trellisd setup [--username NAME] [--updates on|off] --generate-password
       trellisd setup [--username NAME] [--updates on|off] --password-stdin
       trellisd setup link [--wait DURATION] [--open]
       trellisd setup reset

Creates the operator account without the browser, for a headless or scripted
install. The username defaults to admin. --generate-password prints a random
password once; --password-stdin reads the first line of standard input. --updates is the
setup page's update choice: on (the default) looks for releases, off never
calls out. Run it with the same TRELLIS_DATA_DIR
the daemon uses (on Windows it finds the installed service's without it), while
the daemon is stopped. For the installed service, stop it first and run this as
an administrator. On Linux it writes as the trellis account.

Flags:
`

// setupCommand runs `trellisd setup` and returns the exit code.
func setupCommand(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == setupLinkVerb || args[0] == setupResetVerb) {
		return setupInstallerCommand(ctx, args[0], args[1:], stdout, stderr)
	}
	fs := flag.NewFlagSet("trellisd setup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	username := fs.String("username", setupcode.DefaultUsername, "the operator's username")
	generate := fs.Bool("generate-password", false, "generate a random password and print it once")
	fromStdin := fs.Bool("password-stdin", false, "read the password from the first line of standard input")
	updates := fs.String("updates", string(setupcode.UpdatesOn), "look for updates: on or off")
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
	choice := setupcode.Updates(*updates)
	if err := choice.Validate(); err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd setup: --updates: %v\n", err)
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

	if err := claimAccount(ctx, *username, password, choice); err != nil {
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
func claimAccount(ctx context.Context, username, password string, updates setupcode.Updates) error {
	dataDir, err := resolveDataDir()
	if err != nil {
		return err
	}
	// An update that was cut off can leave entries missing here, which would read
	// as a new install. This is the last moment to ask: past the next step the
	// process is the service account, which cannot read the record of an update.
	if err := refuseUnsettled(dataDir); err != nil {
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
	// Again, for what the service account can see: an updater replaces the data only
	// while nobody holds this lock, and may have done so just before.
	if err = update.CheckState(updatepolicy.Product(), dataDir); err != nil {
		return err
	}

	trust, err := keyTrust(dataDir)
	if err != nil {
		return err
	}
	store, err := auth.OpenStore(dataDir, trust)
	if err != nil {
		return err
	}
	// Before the claim, as the setup page does: a missing choice reads as on.
	// An install already set up keeps the choice it made.
	claimed, err := auth.Claimed(store)
	if err != nil {
		return err
	}
	if !claimed {
		// Before the claim too, so a failure here leaves no account whose generated
		// password was never shown. The lock keeps a daemon from writing a new code.
		if err := clearSetupCode(dataDir, trust); err != nil {
			return fmt.Errorf("clear the setup code: %w", err)
		}
		if err := update.SaveSetupChoice(dataDir, updates); err != nil {
			return fmt.Errorf("save the update choice: %w", err)
		}
	}
	if err := auth.Claim(ctx, store, username, password, rootspassword.Hash); err != nil {
		if errors.Is(err, credstore.ErrClaimed) {
			return fmt.Errorf("trellis is already set up; to reset a forgotten password use recovery from the sign-in page: %w", err)
		}
		return err
	}
	return nil
}

// clearSetupCode removes the code a daemon left for the setup page. That daemon
// is gone, so the code can no longer claim anything.
func clearSetupCode(dataDir string, trust securedir.Options) error {
	codes, err := setupcode.New(auth.PathsFor(dataDir).Setup, setupcode.DefaultTTL, setupcode.Options{Trust: trust})
	if err != nil {
		return err
	}
	return codes.Prepare()
}
