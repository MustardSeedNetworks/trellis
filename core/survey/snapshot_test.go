// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

func TestSnapshotCopiesTheSurveysOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	mgr, err := survey.NewManager(dir, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err = mgr.CreateSurvey("Atrium", "", "en0", survey.TypePassive); err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err = mgr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	copyDir := t.TempDir()
	dst := filepath.Join(copyDir, "surveys.db")
	if err = survey.Snapshot(t.Context(), filepath.Join(dir, "surveys.db"), dst); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if info, statErr := os.Stat(dst); runtime.GOOS != "windows" && (statErr != nil || info.Mode().Perm() != 0o600) {
		t.Errorf("snapshot mode = %v (%v), want 0600", info.Mode().Perm(), statErr)
	}

	copied, err := survey.NewManager(copyDir, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager on the copy: %v", err)
	}
	defer func() { _ = copied.Close() }()
	if err = copied.LoadSurveys(); err != nil {
		t.Fatalf("LoadSurveys: %v", err)
	}
	if got := copied.ListSurveys(); len(got) != 1 || got[0].Name != "Atrium" {
		t.Errorf("the copy holds %d surveys, want Atrium alone", len(got))
	}
}

func TestSnapshotRefusesAMissingSourceAndAnExistingCopy(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "surveys.db")
	if err := survey.Snapshot(t.Context(), missing, filepath.Join(dir, "copy.db")); err == nil {
		t.Error("Snapshot of a missing database succeeded")
	}
	for _, name := range []string{missing, filepath.Join(dir, "copy.db")} {
		if _, err := os.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a failed Snapshot left %s behind", filepath.Base(name))
		}
	}

	existing := filepath.Join(dir, "existing.db")
	if err := os.WriteFile(existing, []byte("an earlier copy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := survey.Snapshot(t.Context(), missing, existing); !errors.Is(err, fs.ErrExist) {
		t.Errorf("Snapshot over an existing file = %v, want it refused", err)
	}
}
