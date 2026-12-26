// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// logTrust is the service's trust, SYSTEM and Administrators: its only
// Windows log file sits under the directory the MSI secured, and the log
// is opened through securedir so a planted link cannot redirect the service's
// writes.
func logTrust() (*securedir.Options, error) {
	return &serviceTrust, nil
}

// serviceDirsOn are the directories that a service on dataDir refuses to start with
// when somebody else can change them: that one, with the certificate in it, and the
// one of its log, which openServiceLog judges.
func serviceDirsOn(dataDir string) ([]string, error) {
	logDir, err := apppaths.ServiceLogDir()
	if err != nil {
		return nil, err
	}
	return []string{dataDir, logDir}, nil
}

// openServiceLog is installLogger for the service, which makes a missing log
// directory first.
func openServiceLog() (func() error, error) {
	dir, err := apppaths.ServiceLogDir()
	if err != nil {
		return nil, err
	}
	if err = ensureLogDir(dir, serviceTrust); err != nil {
		return nil, fmt.Errorf("log directory %s: %w", dir, refusedLogDir(err, dir))
	}
	closeLog, err := installLogger()
	if err != nil {
		return nil, refusedLogDir(err, dir)
	}
	return closeLog, nil
}

// refusedLogDir names the fix for a log directory that the service does not trust:
// the folder of Trellis above it, when that is a link, and else dir itself.
func refusedLogDir(err error, dir string) error {
	if advice := linkAdvice(err, dir); advice != "" {
		return fmt.Errorf("%w; %s", err, advice)
	}
	if untrustedPath(err) {
		return fmt.Errorf("%w; inspect %s and remove it, then start the service, which makes a new one", err, dir)
	}
	return err
}

// ensureLogDir creates dir when it does not exist, but only where nobody
// outside trust can replace a directory above it. An existing one is left as it
// is, for openLogFile to judge.
func ensureLogDir(dir string, trust securedir.Options) error {
	if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	canonical, err := securedir.Canonical(dir, trust)
	if err != nil {
		return err
	}
	return securedir.Ensure(canonical, trust)
}
