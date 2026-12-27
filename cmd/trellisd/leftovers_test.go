// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// leaveScratch leaves what a trellisd killed in each step would, and beside it
// what only looks like that. It returns the names of both.
func leaveScratch(t *testing.T, dataDir string) (leftovers, foreign []string) {
	t.Helper()
	leftovers = []string{
		survey.VersionScratch + rand.Text(), checkScratch + rand.Text(),
		backupScratch + rand.Text(), restoreScratch + rand.Text(),
	}
	writeFile(t, dataDir, leftovers[0]+"/"+survey.DatabaseName+"-shm", "index")
	if err := os.Link(filepath.Join(dataDir, survey.DatabaseName),
		filepath.Join(dataDir, leftovers[0], survey.DatabaseName)); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dataDir, leftovers[1]+"/auth/credential.key", "key")
	writeFile(t, dataDir, leftovers[2], "surveys")
	writeFile(t, dataDir, leftovers[3], "surveys")

	foreign = []string{
		survey.VersionScratch + "mine", checkScratch + rand.Text() + "-old", "my" + checkScratch + rand.Text(),
	}
	for _, name := range foreign {
		writeFile(t, dataDir, name+"/notes", "foreign")
	}
	return leftovers, foreign
}

func TestLeftoversOfAKilledTrellisAreRemoved(t *testing.T) {
	source := t.TempDir()
	seedState(t, source)
	archive := backupOf(t, source)
	bin := buildDaemon(t)

	for name, use := range map[string]func(t *testing.T, dataDir string){
		"backup": func(t *testing.T, dataDir string) {
			if err := backupState(t.Context(), dataDir, io.Discard, archiveLimits()); err != nil {
				t.Fatal(err)
			}
		},
		"restore": func(t *testing.T, dataDir string) {
			if _, err := restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits()); err != nil {
				t.Fatal(err)
			}
		},
		// It gets as far as the surveys, which a later version has changed.
		"start": func(t *testing.T, dataDir string) {
			changeSurveys(t, dataDir)
			out, code := runDaemon(t, dataDir, bin)
			if code != exitNeedsOperator || !strings.Contains(out, "A later version of Trellis") {
				t.Fatalf("exit code %d, want the start to reach the surveys:\n%s", code, out)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			dataDir := t.TempDir()
			seedState(t, dataDir)
			leftovers, foreign := leaveScratch(t, dataDir)
			use(t, dataDir)
			for _, left := range leftovers {
				if _, err := os.Lstat(filepath.Join(dataDir, left)); !os.IsNotExist(err) {
					t.Errorf("%s was left: %v", left, err)
				}
			}
			for _, kept := range foreign {
				if _, err := os.Lstat(filepath.Join(dataDir, kept, "notes")); err != nil {
					t.Errorf("%s is not Trellis's and is gone: %v", kept, err)
				}
			}
		})
	}
}

func TestALinkNamedLikeALeftoverStays(t *testing.T) {
	dataDir, elsewhere := t.TempDir(), t.TempDir()
	writeFile(t, elsewhere, "keep", "mine")
	name := checkScratch + rand.Text()
	if err := os.Symlink(elsewhere, filepath.Join(dataDir, name)); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	removeLeftovers(root)
	if _, err = root.Lstat(name); err != nil {
		t.Errorf("the link is gone: %v", err)
	}
	if got := tree(t, elsewhere); got["keep"] != "mine" {
		t.Errorf("behind the link: %q", got)
	}
}
