// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/trellis/internal/version"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

const usageText = `Usage: trellisd [--version]
       trellisd setup [--username NAME] [--updates on|off] --generate-password|--password-stdin
       trellisd setup link [--wait DURATION] [--open] | trellisd setup reset
       trellisd open
       trellisd update [--mode off|check|automatic] [--source S] [--scheduled]
       trellisd version [--json]
       trellisd install-ca [--cert FILE] [--uninstall|--print-fingerprint]
       trellisd backup [-o FILE] | trellisd restore ARCHIVE
       trellisd service install|start|stop|status|uninstall   (Windows only)
       trellisd migrate-data [--from DIR]                      (Linux only)
       trellisd support-bundle [-o FILE]

Serves the Trellis survey API over HTTPS. On first start it writes a one-time
setup code to a private file under the data directory and logs the path; the
setup page asks for it. trellisd is configured through the environment:
TRELLIS_ADDR, TRELLIS_DATA_DIR, TRELLIS_TLS_CERT, TRELLIS_TLS_KEY and
TRELLIS_PUBLIC_ORIGIN (the https:// address passkeys work on; by default
https://localhost on the port it serves). The Wi-Fi adapter and capture mode
are chosen in Settings.

Flags:
`

// handleArgs settles the command line before the daemon starts. done reports
// that the process must exit with code instead of serving: --version and
// --help answer and leave, setup, open, update, version, backup, restore,
// service, migrate-data and support-bundle run their command and leave, and
// anything else is refused, because a mistyped flag that started a second
// daemon would sit beside the running service.
func handleArgs(args []string, stdin io.Reader, stdout, stderr io.Writer) (code int, done bool) {
	if len(args) > 0 {
		switch args[0] {
		case "service":
			return serviceCommand(args[1:], stdout, stderr), true
		case "install-ca":
			return installCACommand(context.Background(), args[1:], stdout, stderr), true
		case "setup":
			return setupCommand(context.Background(), args[1:], stdin, stdout, stderr), true
		case "open":
			return openCommand(context.Background(), args[1:], stdout, stderr), true
		case "backup":
			return backupCommand(context.Background(), args[1:], stdout, stderr), true
		case "restore":
			return restoreCommand(context.Background(), args[1:], stdout, stderr), true
		case "migrate-data":
			return migrateDataCommand(args[1:], stdout, stderr), true
		case "support-bundle":
			return supportBundleCommand(context.Background(), args[1:], stdout, stderr), true
		case "update":
			return updateCommand(context.Background(), runtime.GOOS, args[1:], stdout, stderr), true
		case "version":
			return versionCommand(args[1:], stdout, stderr), true
		}
	}

	fs := flag.NewFlagSet("trellisd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showVersion := fs.Bool("version", false, "print the version and exit")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), usageText)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(stdout)
			fs.Usage()
			return exitOK, true
		}
		return exitUsage, true
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd: unexpected argument %q\n", fs.Arg(0))
		fs.Usage()
		return exitUsage, true
	}
	if *showVersion {
		info := version.Build()
		_, _ = fmt.Fprintf(stdout, "trellisd %s (commit %s, built %s)\n",
			info.Version, info.Commit, info.BuildTime)
		return exitOK, true
	}
	return exitOK, false
}

// versionCommand is `trellisd version [--json]`. The JSON form is what roots'
// update verb reads from the installed binary to judge a Windows install that
// runs no service.
func versionCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trellisd version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print the build as JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd version: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	info := version.Build()
	if *asJSON {
		// roots judges a build with no UI by an empty uiBuildHash; Resolve
		// fills a missing one with "unknown", which would pass.
		if info.UIBuildHash == buildinfo.Unknown {
			info.UIBuildHash = ""
		}
		if err := json.NewEncoder(stdout).Encode(info); err != nil {
			return exitFailure
		}
		return exitOK
	}
	_, _ = fmt.Fprintf(stdout, "trellisd %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuildTime)
	return exitOK
}
