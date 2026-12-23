// SPDX-License-Identifier: BUSL-1.1

// Package updatepolicy is Trellis's half of the in-place update: the names
// its packages, service and release assets use, and where an install can
// update itself. The mechanism lives in roots pkg/update; the daemon's checker
// and the `trellisd update` verb both read this one Product so they cannot
// disagree about what they update.
package updatepolicy

import (
	"context"

	"github.com/MustardSeedNetworks/roots/pkg/update"
)

// WindowsUpdateTask is the scheduled task the MSI registers to run
// `trellisd update --scheduled` as SYSTEM.
const WindowsUpdateTask = "Trellis Update"

// Product is Trellis's update policy. Release assets, the systemd unit and
// the deb/rpm package are all named trellisd.
//
// The macOS fields satisfy Validate and name the app bundle honestly, but
// Trellis.app runs no launchd job, so roots' darwin method could never stop
// or restart it: [InstallSupported] keeps darwin out of the install path.
func Product() update.Product {
	return update.Product{
		Name:           "trellisd",
		Repository:     "MustardSeedNetworks/trellis",
		LaunchdLabel:   "net.mustardseed.trellis",
		DarwinBinary:   "/Applications/Trellis.app/Contents/MacOS/trellisd",
		WindowsService: "Trellis",
		// Who may sign in, and which adapter Trellis may use, never goes back in
		// time when an update is undone: an older copy could undo a changed
		// password, or bring back a passkey or an approval that was taken away. The older release has to read the newer files. roots'
		// credstore has kept its format since v0.72.0; a release that changes it
		// must carry the changes over instead (update.Updater.AfterRestore).
		KeepOnRollback: []string{
			"auth", "setup", "recovery", "capture-adapters", "capture-adapter-selected",
		},
		// upgrade-code and install-dir-name in release.yml.
		WindowsPackage: update.WindowsPackage{
			UpgradeCode: "6B0C1C5E-3D0F-4B7A-9E52-7C1F0A84D2B6",
			InstallDir:  "Trellis",
		},
	}
}

// StartTrigger starts the update a request asks for. Only Windows needs it:
// trellisd-update.path starts it on Linux when the request file changes, and
// macOS has no in-place update.
func StartTrigger(ctx context.Context) error { return update.StartWindowsTask(ctx, WindowsUpdateTask) }

// InstallSupported reports whether an install on goos can update itself in
// place. macOS cannot yet: the newer release is downloaded instead.
func InstallSupported(goos string) bool { return goos != "darwin" }

// ReleasesURL is the page a macOS operator downloads a newer release from.
const ReleasesURL = "https://github.com/MustardSeedNetworks/trellis/releases/latest"

// DownloadInstead is what an install request on macOS is told.
const DownloadInstead = "Trellis on macOS does not update itself: download the new release from " +
	ReleasesURL + " and install it over this one."
