// SPDX-License-Identifier: BUSL-1.1

//go:build unix

package datamigrate_test

import (
	"bytes"
	"database/sql"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/instance"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/datamigrate"
)

func write(t *testing.T, path, body string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), perm); err != nil {
		t.Fatal(err)
	}
}

func TestCandidates(t *testing.T) {
	homes := t.TempDir()
	home := func(name string, db bool) string {
		h := filepath.Join(homes, name)
		if err := os.MkdirAll(filepath.Join(h, datamigrate.LegacyDir), 0o700); err != nil {
			t.Fatal(err)
		}
		if db {
			write(t, filepath.Join(h, datamigrate.LegacyDir, datamigrate.SurveyDB), "x", 0o600)
		}
		return h
	}
	alice, bob := home("alice", true), home("bob", true)
	svc, nobody := home("svc", true), home("nobody", true)
	noDB := home("nodb", false)
	linked := home("linked", false)
	if err := os.Symlink(filepath.Join(alice, datamigrate.LegacyDir, datamigrate.SurveyDB),
		filepath.Join(linked, datamigrate.LegacyDir, datamigrate.SurveyDB)); err != nil {
		t.Fatal(err)
	}

	passwd := strings.Join([]string{
		"root:x:0:0:root:/root:/bin/bash",
		"svc:x:998:998::" + svc + ":/usr/sbin/nologin",
		"alice:x:1000:1000::" + alice + ":/bin/bash",
		"bob:x:1001:1001::" + bob + ":/bin/bash",
		"nodb:x:1002:1002::" + noDB + ":/bin/bash",
		"linked:x:1003:1003::" + linked + ":/bin/bash",
		"nobody:x:65534:65534::" + nobody + ":/usr/sbin/nologin",
		"broken line",
		"rel:x:1004:1004::relative/home:/bin/bash",
	}, "\n")

	got, err := datamigrate.Candidates(strings.NewReader(passwd))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(alice, datamigrate.LegacyDir), filepath.Join(bob, datamigrate.LegacyDir)}
	if !slices.Equal(got, want) {
		t.Errorf("Candidates = %v, want %v", got, want)
	}
}

// newStore writes a survey database holding the named surveys into dir, as a
// daemon that ran there and stopped leaves it.
func newStore(t *testing.T, dir string, names ...string) {
	t.Helper()
	manager, err := survey.NewManager(dir, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if _, err = manager.CreateSurvey(name, "", "wlan0", survey.TypePassive); err != nil {
			t.Fatal(err)
		}
	}
	if err = manager.Close(); err != nil {
		t.Fatal(err)
	}
}

// surveysIn reads the surveys in the database at path as the daemon would.
func surveysIn(t *testing.T, path string) []string {
	t.Helper()
	dir := t.TempDir()
	if err := survey.Snapshot(t.Context(), path, filepath.Join(dir, datamigrate.SurveyDB)); err != nil {
		t.Fatal(err)
	}
	manager, err := survey.NewManager(dir, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = manager.Close() }()
	if err = manager.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, s := range manager.ListSurveys() {
		names = append(names, s.Name)
	}
	slices.Sort(names)
	return names
}

func migrate(t *testing.T, from, to string) (kept string, err error) {
	t.Helper()
	src, err := datamigrate.OpenSource(from)
	if err != nil {
		return "", err
	}
	defer src.Close()
	return src.CopyInto(t.Context(), to)
}

// dirEntries lists dir, the instance lock aside.
func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if entry.Name() != instance.LockFileName {
			names = append(names, entry.Name())
		}
	}
	return names
}

// Only the survey database moves: the account, certificate, setup state and
// approvals in a user-writable home are never adopted.
func TestCopyMovesOnlyTheSurveys(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	newStore(t, from, "Atrium")
	for _, planted := range []string{"auth/credentials.sealed", "certs/server.key", "setup/setup-code", "capture-adapters"} {
		write(t, filepath.Join(from, planted), "planted", 0o600)
	}
	write(t, filepath.Join(to, "auth", "credentials.sealed"), "the service's own", 0o600)

	kept, err := migrate(t, from, to)
	if err != nil || kept != "" {
		t.Fatalf("CopyInto = %q, %v; want nothing replaced", kept, err)
	}

	database := filepath.Join(to, datamigrate.SurveyDB)
	if got := surveysIn(t, database); !slices.Equal(got, []string{"Atrium"}) {
		t.Errorf("migrated surveys = %v, want Atrium", got)
	}
	if info, err := os.Stat(database); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v; want 0600", info.Mode().Perm(), err)
	}
	if got, want := dirEntries(t, to), []string{"auth", datamigrate.SurveyDB}; !slices.Equal(got, want) {
		t.Errorf("the data directory holds %v, want %v", got, want)
	}
	if got, _ := os.ReadFile(filepath.Join(to, "auth", "credentials.sealed")); string(got) != "the service's own" {
		t.Errorf("the service's account was replaced: %q", got)
	}
	if got := surveysIn(t, filepath.Join(from, datamigrate.SurveyDB)); !slices.Equal(got, []string{"Atrium"}) {
		t.Errorf("the source holds %v, want it left in place", got)
	}
}

// A daemon that was killed leaves its last writes in a journal beside the
// database. They are surveys too.
func TestCopyKeepsWhatIsStillInAJournal(t *testing.T) {
	live := t.TempDir()
	newStore(t, live, "Atrium")
	conn, err := sql.Open("sqlite", "file:"+filepath.Join(live, datamigrate.SurveyDB)+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	defer func() { _ = conn.Close() }()
	if _, err = conn.ExecContext(t.Context(), "UPDATE surveys SET name = 'Atrium, second visit'"); err != nil {
		t.Fatal(err)
	}
	// Copied while the connection is open, so the write is only in the log.
	from, to := t.TempDir(), t.TempDir()
	if err = os.CopyFS(from, os.DirFS(live)); err != nil {
		t.Fatal(err)
	}

	if _, err := migrate(t, from, to); err != nil {
		t.Fatal(err)
	}
	if got := surveysIn(t, filepath.Join(to, datamigrate.SurveyDB)); !slices.Equal(got, []string{"Atrium, second visit"}) {
		t.Errorf("migrated surveys = %v, want the write from the log", got)
	}
}

// The service starts after a migration that failed, and creates an empty
// database. The operator can still migrate, and what was replaced is kept.
func TestCopyReplacesADatabaseWithNoSurveys(t *testing.T) {
	for _, tt := range []struct {
		name    string
		prepare func(t *testing.T, to string)
	}{
		{"created by the service", func(t *testing.T, to string) { newStore(t, to) }},
		{"left by a first start that failed", func(t *testing.T, to string) {
			write(t, filepath.Join(to, datamigrate.SurveyDB), "", 0o600)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			from, to := t.TempDir(), t.TempDir()
			newStore(t, from, "Atrium", "Warehouse")
			tt.prepare(t, to)
			before, err := os.ReadFile(filepath.Join(to, datamigrate.SurveyDB))
			if err != nil {
				t.Fatal(err)
			}

			kept, err := migrate(t, from, to)
			if err != nil {
				t.Fatal(err)
			}
			if got := surveysIn(t, filepath.Join(to, datamigrate.SurveyDB)); !slices.Equal(got, []string{"Atrium", "Warehouse"}) {
				t.Errorf("migrated surveys = %v", got)
			}
			if got, err := os.ReadFile(filepath.Join(to, kept)); err != nil || !bytes.Equal(got, before) {
				t.Errorf("the replaced database was not kept as %q: %v", kept, err)
			}
			if got, want := dirEntries(t, to), []string{kept, datamigrate.SurveyDB}; !slices.Equal(got, want) {
				t.Errorf("the data directory holds %v, want %v", got, want)
			}
		})
	}
}

// Whatever stops a migration, the service's directory is as it was.
func TestCopyRefuses(t *testing.T) {
	hold := func(t *testing.T, dir string) {
		t.Helper()
		lock, err := instance.Acquire(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = lock.Release() })
	}
	tests := []struct {
		name    string
		prepare func(t *testing.T, from, to string)
		wantErr error
		wantMsg string
	}{
		{
			name: "target already has surveys",
			prepare: func(t *testing.T, from, to string) {
				newStore(t, from, "Atrium")
				newStore(t, to, "Warehouse")
			},
			wantErr: datamigrate.ErrTargetInUse,
		},
		{
			name: "target cannot be read",
			prepare: func(t *testing.T, from, to string) {
				newStore(t, from, "Atrium")
				write(t, filepath.Join(to, datamigrate.SurveyDB), strings.Repeat("not a database ", 100), 0o600)
			},
			wantMsg: "not a database",
		},
		{
			name: "target has a journal without its database",
			prepare: func(t *testing.T, from, to string) {
				newStore(t, from, "Atrium")
				write(t, filepath.Join(to, datamigrate.SurveyDB+"-wal"), "log", 0o600)
			},
			wantMsg: "may hold surveys",
		},
		{
			name: "source is damaged and the target is empty",
			prepare: func(t *testing.T, from, to string) {
				write(t, filepath.Join(from, datamigrate.SurveyDB), strings.Repeat("not a database ", 100), 0o600)
				newStore(t, to)
			},
			wantMsg: "not a database",
		},
		{
			name:    "no surveys in the source",
			prepare: func(*testing.T, string, string) {},
			wantErr: datamigrate.ErrNoSurveys,
		},
		{
			name: "survey database is a link",
			prepare: func(t *testing.T, from, _ string) {
				if err := os.Symlink("/etc/shadow", filepath.Join(from, datamigrate.SurveyDB)); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "refusing to migrate",
		},
		{
			name: "journal is a link",
			prepare: func(t *testing.T, from, _ string) {
				newStore(t, from, "Atrium")
				if err := os.Symlink("/etc/shadow", filepath.Join(from, datamigrate.SurveyDB+"-wal")); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "refusing to migrate",
		},
		{
			name: "source held by a running daemon",
			prepare: func(t *testing.T, from, _ string) {
				newStore(t, from, "Atrium")
				hold(t, from)
			},
			wantErr: datamigrate.ErrInUse,
		},
		{
			name: "target held by the running service",
			prepare: func(t *testing.T, from, to string) {
				newStore(t, from, "Atrium")
				hold(t, to)
			},
			wantErr: datamigrate.ErrInUse,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := t.TempDir(), t.TempDir()
			tt.prepare(t, from, to)
			before := readAll(t, to)

			_, err := migrate(t, from, to)
			switch {
			case err == nil:
				t.Fatal("the migration succeeded")
			case tt.wantErr != nil && !errors.Is(err, tt.wantErr):
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			case !strings.Contains(err.Error(), tt.wantMsg):
				t.Fatalf("got %v, want it to mention %q", err, tt.wantMsg)
			}
			if after := readAll(t, to); !maps.Equal(after, before) {
				t.Errorf("a refused migration changed the data directory: %v, was %v", dirEntries(t, to), slices.Sorted(maps.Keys(before)))
			}
		})
	}
}

func readAll(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, name := range dirEntries(t, dir) {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(body)
	}
	return files
}
