// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
	"github.com/MustardSeedNetworks/trellis/internal/version"
)

// exitNotPrivileged is `trellisd update` run without root or an elevated
// token: sysexits' EX_NOPERM, so a script can tell it from a failed install.
const exitNotPrivileged = 77

const updateUsage = `Usage: trellisd update [--source SOURCE]
       trellisd update --mode off|check|automatic [--source SOURCE]
       trellisd update --scheduled
       trellisd update --settle

Installs the newest Trellis release in place, or sets the update mode. It needs
an administrator. Settings > Updates does
the same from the browser.

Modes:
  check      look for a newer release every 6 hours and show it, with its
             release notes and an Install button, in Settings > Updates
             (the default; first-run setup records on or off)
  automatic  as check, and the daily update run installs a newer release
             unattended
  off        make no update request at all: the air-gapped choice

Nothing calls out before first-run setup is complete, whatever the mode.

Every release is verified offline against its signature, checksum and build
provenance before anything is touched. The data directory is copied before the
install and restored with the previous version if the new one is not healthy.
Only a newer version is ever installed, except by Roll back in Settings.

An update never interrupts a survey walk: an Install pressed during one runs
once the walk ends, and an automatic install waits for the next daily run.

--scheduled is what the update triggers run (the trellisd-update timer and path
units on Linux, the "Trellis Update" scheduled task on Windows). It acts only
when an administrator pressed Install or Roll back, or the mode is automatic.

A power failure can cut an update off. --settle is what the boot trigger runs
after the next start: it finishes the update or puts the previous version back,
installs nothing else and uses no network. "trellisd update" does the same
first, by hand. --settle exits 0 when the host ends up on one whole version, the
previous one included, and 1 when it could not be settled.

macOS: Trellis.app does not update itself. Download the new release instead.

Sources:
  github                     the GitHub releases of Trellis (default)
  https://mirror/trellis     a mirror laid out as <base>/vX.Y.Z/<asset>, naming
                             its newest tag in <base>/latest
  /srv/trellis-releases      an air-gapped directory with the same layout,
                             on Windows for example C:\trellis-releases

Flags:
`

// updateCommand runs `trellisd update` and returns the exit code.
func updateCommand(ctx context.Context, goos string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trellisd update", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mode := fs.String("mode", "", `set the update mode: "off", "check" or "automatic"`)
	source := fs.String("source", "", `where releases come from: "github", an https:// mirror, or an absolute directory`)
	scheduled := fs.Bool("scheduled", false, "run as the update triggers do: install only what is due")
	settle := fs.Bool("settle", false,
		"run as the boot trigger does: finish an update that was cut off, and nothing else")
	unfinished := fs.Bool("unfinished", false,
		"only say whether an update or a rollback was cut off: exit 3 when one has to be finished, 4 when that cannot be told, 0 when none has")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), updateUsage)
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
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd update: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	if !*unfinished && !updatepolicy.InstallSupported(goos) {
		_, _ = fmt.Fprintf(stderr, "trellisd update: %s\n", updatepolicy.DownloadInstead)
		return exitFailure
	}
	parsed := update.Args{
		Mode: update.Mode(*mode), Source: *source,
		Scheduled: *scheduled, Settle: *settle, Unfinished: *unfinished,
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "mode":
			parsed.ModeSet = true
		case "source":
			parsed.SourceSet = true
		}
	})

	cli, err := newUpdateCLI(stdout)
	if err != nil && parsed.Unfinished {
		err = fmt.Errorf("%w: %w", update.ErrCannotTell, err)
	}
	if err == nil {
		err = cli.Run(ctx, parsed)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd update: %v\n", err)
	}
	return updateStatus(err)
}

// updateStatus is the exit status for what the update verb answered. The
// package scripts refuse a removal on an unfinished update, and when that cannot be
// told.
func updateStatus(err error) int {
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, update.ErrNotPrivileged):
		return exitNotPrivileged
	case errors.Is(err, update.ErrUnfinished):
		return update.ExitUnfinished
	case errors.Is(err, update.ErrCannotTell):
		return update.ExitCannotTell
	default:
		return exitFailure
	}
}

// newUpdateCLI is roots' update verb over the service's data directory.
func newUpdateCLI(stdout io.Writer) (update.CLI, error) {
	dataDir, blocked, err := updateDataDir()
	if err != nil {
		return update.CLI{}, err
	}
	trust, err := readerTrust(dataDir)
	if err != nil {
		return update.CLI{}, err
	}
	verified, err := serviceDirsOn(dataDir)
	if err != nil {
		return update.CLI{}, err
	}
	store := auth.PathsFor(dataDir).Store
	return update.CLI{
		Product:      updatepolicy.Product(),
		Running:      version.Build().Version,
		DataDir:      dataDir,
		LockDir:      dataDir,
		DataDirTrust: trust,
		Blocked:      blocked,
		ServiceDirs:  verified,
		// Read on every call and never created: root asks the service's store
		// whether it is claimed, and a claim the service makes after the verb
		// starts opens the update gate.
		SetupComplete: func() (bool, error) {
			return credstore.ClaimedAt(store, credstore.Options{Trust: trust})
		},
		DaemonHealth: update.ServiceHealth(dataDir, servedPin(dataDir)),
		Out:          stdout,
		Messages: update.Messages{
			RunActive: "a survey walk is recording; stop it (Stop walking on the survey) " +
				"and run the update again, or press Install in Settings > Updates and it runs once the walk ends",
			ReplaceSettings: "run `trellisd update --mode off|check|automatic` as root, or choose a mode in Settings > Updates",
			Describe:        describeUpdateSettings,
		},
	}, nil
}

// updateDataDir is the data directory the service resolves, without creating
// or verifying it: the Windows preparation needs an elevated token, and the
// verb must reach roots' own privilege check to say so with its exit code. A
// Windows service registered with its own TRELLIS_DATA_DIR keeps it in the
// registry, which the update task, run without that environment, reads. blocked
// says that it could not be read; dir is the default then.
func updateDataDir() (dir string, blocked, err error) {
	dir = os.Getenv(envDataDir)
	if dir == "" {
		dir, blocked = serviceDataDir()
	}
	if dir == "" {
		if dir, err = apppaths.DataDir(); err != nil {
			return "", nil, err
		}
	}
	dir, err = filepath.Abs(dir)
	return dir, blocked, err
}

func describeUpdateSettings(settings update.Settings) string {
	switch settings.Mode {
	case update.ModeAutomatic:
		return "Updates are installed automatically, from " + settings.ShownSource() + "."
	case update.ModeCheck:
		return "Trellis checks for updates and shows them, from " + settings.ShownSource() +
			"; installs wait for an administrator."
	case update.ModeOff:
	}
	return "Updates are off: Trellis makes no update request."
}
