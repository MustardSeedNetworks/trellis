// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"regexp"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

const (
	backupScratch  = ".surveys-backup-"
	restoreScratch = ".surveys-restore-"
	checkScratch   = ".state-check-"
)

// The names end in what rand.Text returns. SQLite puts its own files beside a
// copy of the surveys.
var (
	scratchFile = regexp.MustCompile(`^(` + regexp.QuoteMeta(backupScratch) + `|` +
		regexp.QuoteMeta(restoreScratch) + `)[A-Z2-7]{26}(-wal|-shm|-journal)?$`)
	scratchDir = regexp.MustCompile(`^(` + regexp.QuoteMeta(survey.VersionScratch) + `|` +
		regexp.QuoteMeta(checkScratch) + `)[A-Z2-7]{26}$`)
)

// removeLeftovers removes from dataDir what a trellisd that was killed left
// there: copies of the surveys, a copy of the account, and second names of the
// surveys, for which the Windows service would refuse the directory. No other
// trellisd may be at work there. It is no reason not to start when one cannot be
// removed.
func removeLeftovers(dataDir string) {
	removed, err := clearScratch(dataDir)
	if len(removed) > 0 {
		slog.Info("removed the working files of a Trellis that was cut off", "data_dir", dataDir, "names", removed)
	}
	if err != nil {
		slog.Warn("could not remove the working files of a Trellis that was cut off", "data_dir", dataDir, "error", err)
	}
}

func clearScratch(dataDir string) (removed []string, err error) {
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		ours := entry.IsDir() && scratchDir.MatchString(name) ||
			entry.Type().IsRegular() && scratchFile.MatchString(name)
		if !ours {
			continue
		}
		if removeErr := root.RemoveAll(name); removeErr != nil {
			err = errors.Join(err, removeErr)
			continue
		}
		removed = append(removed, name)
	}
	return removed, err
}
