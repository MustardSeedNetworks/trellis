// SPDX-License-Identifier: BUSL-1.1

//go:build unix

package datamigrate_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/instance"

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

// Only the survey database moves: the account, certificate, setup state and
// approvals in a user-writable home are never adopted.
func TestCopyMovesOnlyTheSurveys(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, datamigrate.SurveyDB), "surveys", 0o600)
	write(t, filepath.Join(from, datamigrate.SurveyDB+"-wal"), "wal", 0o600)
	for _, planted := range []string{"auth/credentials.sealed", "certs/server.key", "setup/setup-code", "capture-adapters"} {
		write(t, filepath.Join(from, planted), "planted", 0o600)
	}
	write(t, filepath.Join(to, "auth", "credentials.sealed"), "the service's own", 0o600)

	if err := datamigrate.Copy(from, to, os.Getuid(), os.Getgid()); err != nil {
		t.Fatalf("Copy: %v", err)
	}

	for name, body := range map[string]string{datamigrate.SurveyDB: "surveys", datamigrate.SurveyDB + "-wal": "wal"} {
		got, err := os.ReadFile(filepath.Join(to, name))
		if err != nil || string(got) != body {
			t.Errorf("%s = %q, %v; want %q", name, got, err, body)
		}
		if info, err := os.Stat(filepath.Join(to, name)); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %v, %v; want 0600", name, info.Mode().Perm(), err)
		}
	}
	for _, planted := range []string{"certs", "setup", "capture-adapters"} {
		if _, err := os.Stat(filepath.Join(to, planted)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was migrated: %v", planted, err)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(to, "auth", "credentials.sealed")); string(got) != "the service's own" {
		t.Errorf("the service's account was replaced: %q", got)
	}
	if _, err := os.Stat(filepath.Join(from, datamigrate.SurveyDB)); err != nil {
		t.Errorf("source not left in place: %v", err)
	}
}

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
				write(t, filepath.Join(from, datamigrate.SurveyDB), "old", 0o600)
				write(t, filepath.Join(to, datamigrate.SurveyDB), "new", 0o600)
			},
			wantErr: datamigrate.ErrTargetInUse,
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
				write(t, filepath.Join(from, datamigrate.SurveyDB), "old", 0o600)
				if err := os.Symlink("/etc/shadow", filepath.Join(from, datamigrate.SurveyDB+"-wal")); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "refusing to migrate",
		},
		{
			name: "source held by a running daemon",
			prepare: func(t *testing.T, from, _ string) {
				write(t, filepath.Join(from, datamigrate.SurveyDB), "old", 0o600)
				hold(t, from)
			},
			wantErr: datamigrate.ErrInUse,
		},
		{
			name: "target held by the running service",
			prepare: func(t *testing.T, from, to string) {
				write(t, filepath.Join(from, datamigrate.SurveyDB), "old", 0o600)
				hold(t, to)
			},
			wantErr: datamigrate.ErrInUse,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := t.TempDir(), t.TempDir()
			tt.prepare(t, from, to)

			err := datamigrate.Copy(from, to, os.Getuid(), os.Getgid())
			switch {
			case err == nil:
				t.Fatal("Copy succeeded")
			case tt.wantErr != nil && !errors.Is(err, tt.wantErr):
				t.Fatalf("Copy = %v, want %v", err, tt.wantErr)
			case tt.wantMsg != "" && !strings.Contains(err.Error(), tt.wantMsg):
				t.Fatalf("Copy = %v, want it to mention %q", err, tt.wantMsg)
			}
			if !errors.Is(tt.wantErr, datamigrate.ErrTargetInUse) {
				if _, err := os.Lstat(filepath.Join(to, datamigrate.SurveyDB)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("a refused copy left %s behind: %v", datamigrate.SurveyDB, err)
				}
			}
		})
	}
}
