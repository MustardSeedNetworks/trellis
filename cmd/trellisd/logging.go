// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"log/slog"
	"os"

	"github.com/MustardSeedNetworks/roots/pkg/logsetup"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// Rotation bounds for the bundled daemon's log: it runs for as long as the
// operator leaves the app open, so an unbounded file grows until the disk
// fills. Ten 10 MB generations, compressed, for at most a month.
const (
	logMaxSizeMB  = 10
	logMaxBackups = 10
	logMaxAgeDays = 30
)

// installLogger points slog at stdout, or at a file when stdout would be
// discarded, through the shared redactor, and returns a close function for
// whatever it opened.
//
// A macOS bundle launched through LaunchServices gets /dev/null for stdout and
// stderr (docs/10-WIFI-CAPTURE). Left alone, the bundled daemon — the only
// build that can read network names — would be the one build with no output.
func installLogger() (func() error, error) {
	path, err := apppaths.LogFile()
	if err != nil {
		return nil, err
	}
	if path == "" {
		slog.SetDefault(slog.New(logsetup.NewHandler(os.Stdout, logsetup.Text, nil)))
		return func() error { return nil }, nil
	}

	writer, err := openLogFile(path)
	if err != nil {
		return nil, err
	}

	slog.SetDefault(slog.New(logsetup.NewHandler(writer, logsetup.Text, nil)))
	slog.Info("logging to file", "path", path)
	return writer.Close, nil
}

// openLogFile creates the log file, readable only by the user who ran the
// survey (it records which Wi-Fi networks were in range of them), and returns
// a writer that rotates it.
func openLogFile(path string) (*lumberjack.Logger, error) {
	trust, err := logTrust()
	if err != nil {
		return nil, err
	}
	return logsetup.RotatingFile(path, logsetup.Rotation{
		MaxSizeMB:  logMaxSizeMB,
		MaxBackups: logMaxBackups,
		MaxAgeDays: logMaxAgeDays,
		Compress:   true,
		Trust:      trust,
	})
}
