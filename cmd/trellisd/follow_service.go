// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
)

// followService makes a command work in the data directory that the installed Windows
// service was given for itself, which Windows tells no other process. A caller who
// names one gets that. installed is serviceDataDir.
//
// The daemon has its settings already, and an update asks for them on its own: it
// writes down why it could not read them.
func followService(args []string, installed func() (string, error), stderr io.Writer) error {
	if !worksOnTheService(args) || os.Getenv(envDataDir) != "" {
		return nil
	}
	dir, err := installed()
	switch {
	case err == nil && dir != "":
		return os.Setenv(envDataDir, dir)
	case err == nil || securedir.OutOfSight(err):
		return nil
	}
	err = fmt.Errorf("find the data directory of the installed service: %w", err)
	if args[0] == "support-bundle" { // it helps to put the service right
		_, err = fmt.Fprintf(stderr, "Warning: %v\n", err)
	}
	return err
}

func worksOnTheService(args []string) bool {
	if len(args) == 0 || slices.ContainsFunc(args, isHelpFlag) {
		return false
	}
	switch args[0] {
	case "setup", "install-ca", "backup", "restore", "support-bundle":
		return true
	default:
		return false
	}
}

func isHelpFlag(arg string) bool { return arg == "-h" || arg == "-help" || arg == "--help" }
