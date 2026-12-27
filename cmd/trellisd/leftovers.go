// SPDX-License-Identifier: BUSL-1.1

package main

import (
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

// The names end in what rand.Text returns.
var (
	scratchFile = regexp.MustCompile(`^(` + regexp.QuoteMeta(backupScratch) + `|` +
		regexp.QuoteMeta(restoreScratch) + `)[A-Z2-7]{26}$`)
	scratchDir = regexp.MustCompile(`^(` + regexp.QuoteMeta(survey.VersionScratch) + `|` +
		regexp.QuoteMeta(checkScratch) + `)[A-Z2-7]{26}$`)
)

// removeLeftovers removes what a trellisd that was killed left in its data
// directory: copies of the surveys, a copy of the account, and second names of
// the surveys, for which the Windows service would refuse the directory. No
// other trellisd may be at work there. What cannot be removed is logged.
func removeLeftovers(dataDir *os.Root) {
	entries, err := fs.ReadDir(dataDir.FS(), ".")
	if err != nil {
		slog.Warn("could not look for leftover files", "data_dir", dataDir.Name(), "error", err)
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		ours := entry.IsDir() && scratchDir.MatchString(name) ||
			entry.Type().IsRegular() && scratchFile.MatchString(name)
		if !ours {
			continue
		}
		if err = dataDir.RemoveAll(name); err != nil {
			slog.Warn("could not remove a leftover", "data_dir", dataDir.Name(), "name", name, "error", err)
		}
	}
}
