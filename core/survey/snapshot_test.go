// SPDX-License-Identifier: BUSL-1.1

package survey_test

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func TestVerifyRefusesADatabaseThisBuildCannotOpen(t *testing.T) {
	tests := []struct {
		name  string
		spoil func(t *testing.T, path string)
		want  string
	}{
		{"sound", func(*testing.T, string) {}, ""},
		{"not a database", func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte(strings.Repeat("not sqlite ", 100)), 0o600); err != nil {
				t.Fatal(err)
			}
		}, "check survey db"},
		{"cut short", func(t *testing.T, path string) {
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.Truncate(path, info.Size()/2); err != nil {
				t.Fatal(err)
			}
		}, "survey d"},
		{"another program's database", func(t *testing.T, path string) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			execSQL(t, path, "CREATE TABLE other (x)")
		}, "not a Trellis survey database"},
		{"a version table that says nothing was made", func(t *testing.T, path string) {
			execSQL(t, path, "DELETE FROM goose_db_version WHERE version_id > 0")
		}, "not a Trellis survey database"},
		{"a later schema", func(t *testing.T, path string) {
			execSQL(t, path, "INSERT INTO goose_db_version (version_id, is_applied) VALUES (99999, 1)")
		}, "later Trellis"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			mgr, err := survey.NewManager(dir, nil, nil, nil, nil)
			if err != nil {
				t.Fatalf("NewManager: %v", err)
			}
			if err = mgr.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			path := filepath.Join(dir, "surveys.db")
			tc.spoil(t, path)

			err = survey.Verify(t.Context(), path)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("Verify = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Verify = %v, want an error naming %q", err, tc.want)
			}
		})
	}
}

func execSQL(t *testing.T, path, statement string) {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err = conn.ExecContext(t.Context(), statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}
