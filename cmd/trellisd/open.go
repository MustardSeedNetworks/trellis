// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"io"
	"os"
	"runtime"

	"github.com/MustardSeedNetworks/roots/pkg/fleet"
	"golang.org/x/term"
)

const openUsage = `Usage: trellisd open

Finds the Trellis running on this computer and opens its page in the default
browser, on whichever port it bound (8446, or the next free port up to 8455).
Before the operator account exists the page is first-run setup. Trellis's
entry in the app menu runs this.

From a terminal it reports what it found. From a menu, where printed output
goes unseen, it always opens the browser: at the running Trellis, or at
Trellis's default address, where the browser shows that the page cannot be
reached or that its certificate is not trusted.
`

// openCommand is `trellisd open`.
func openCommand(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		_, _ = io.WriteString(stderr, openUsage)
		if args[0] == "-h" || args[0] == "--help" {
			return exitOK
		}
		return exitUsage
	}
	interactive := term.IsTerminal(int(os.Stdout.Fd()))
	if err := fleet.Launch(ctx, fleet.Trellis, "localhost", stdout, interactive, openHints(runtime.GOOS)); err != nil {
		_, _ = io.WriteString(stderr, "trellisd open: "+err.Error()+"\n")
		return exitFailure
	}
	return exitOK
}

// openHints say how to start Trellis and trust its certificate on goos.
func openHints(goos string) fleet.Hints {
	switch goos {
	case "windows":
		return fleet.Hints{
			Start:     "Start it with `trellisd service start` in a terminal opened as administrator, then run `trellisd open` again.",
			InstallCA: "Trust Trellis's certificate with `trellisd install-ca` in a terminal opened as administrator, then run `trellisd open` again.",
		}
	case "darwin":
		return fleet.Hints{
			Start:     "Start it with `open -a Trellis`, then run `trellisd open` again.",
			InstallCA: "Trust Trellis's certificate with `sudo trellisd install-ca`, then run `trellisd open` again.",
		}
	default:
		return fleet.Hints{
			Start:     "Start the service with `sudo systemctl start trellisd`, then run `trellisd open` again.",
			InstallCA: "Trust Trellis's certificate with `sudo trellisd install-ca`, then run `trellisd open` again.",
		}
	}
}
