// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/winservice"

	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

// followService makes a command work with the data directory, address and certificate
// that the installed Windows service was given for itself, which Windows tells no other
// process. A caller who names a data directory gets that one and nothing of the
// service's; an address or a certificate of the caller's wins, too. installed is
// winservice.InstalledEnvironment.
//
// The daemon has its settings already, and an update asks for them on its own: it
// writes down why it could not read them.
func followService(args []string, installed func(string) ([]string, error), stderr io.Writer) error {
	if !worksOnTheService(args) || os.Getenv(envDataDir) != "" {
		return nil
	}
	env, err := installed(updatepolicy.Product().WindowsService)
	switch {
	case err == nil:
		return adoptSettings(env)
	case securedir.OutOfSight(err):
		return nil
	}
	err = fmt.Errorf("find the data directory of the installed service: %w", err)
	if args[0] == "support-bundle" { // it helps to put the service right
		_, err = fmt.Fprintf(stderr, "Warning: %v\n", err)
	}
	return err
}

func adoptSettings(env []string) error {
	names := []string{envDataDir}
	if os.Getenv(envAddr) == "" {
		names = append(names, envAddr)
	}
	if os.Getenv(envTLSCert) == "" && os.Getenv(envTLSKey) == "" { // never one from each
		names = append(names, envTLSCert, envTLSKey)
	}
	for _, name := range names {
		if value := winservice.Setting(env, name); value != "" {
			if err := os.Setenv(name, value); err != nil {
				return err
			}
		}
	}
	return nil
}

// operatorPair is the certificate and key of the operator's own that listen serves in
// place of the ones it generates. Both are empty unless both are named.
func operatorPair() (string, string) {
	cert, key := cleanPath(os.Getenv(envTLSCert)), cleanPath(os.Getenv(envTLSKey))
	if cert == "" || key == "" {
		return "", ""
	}
	return cert, key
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
