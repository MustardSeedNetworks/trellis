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
	withStore := func(name string) string {
		home := filepath.Join(homes, name)
		if err := os.MkdirAll(filepath.Join(home, datamigrate.LegacyDir), 0o700); err != nil {
			t.Fatal(err)
		}
		return home
	}
	alice, bob, svc, nobody := withStore("alice"), withStore("bob"), withStore("svc"), withStore("nobody")
	for _, home := range []string{alice, bob, svc, nobody} {
		write(t, filepath.Join(home, datamigrate.LegacyDir, "surveys.db"), "x", 0o600)
	}
	empty := withStore("empty")
	carol := filepath.Join(homes, "carol") // no store
	linked := filepath.Join(homes, "linked")
	if err := os.MkdirAll(filepath.Join(linked, ".local", "share"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(alice, datamigrate.LegacyDir), filepath.Join(linked, datamigrate.LegacyDir)); err != nil {
		t.Fatal(err)
	}

	passwd := strings.Join([]string{
		"root:x:0:0:root:/root:/bin/bash",
		"svc:x:998:998::" + svc + ":/usr/sbin/nologin",
		"alice:x:1000:1000::" + alice + ":/bin/bash",
		"bob:x:1001:1001::" + bob + ":/bin/bash",
		"carol:x:1002:1002::" + carol + ":/bin/bash",
		"linked:x:1003:1003::" + linked + ":/bin/bash",
		"nobody:x:65534:65534::" + nobody + ":/usr/sbin/nologin",
		"broken line",
		"rel:x:1004:1004::relative/home:/bin/bash",
		"empty:x:1005:1005::" + empty + ":/bin/bash",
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

func TestCopyKeepsTreeAndModes(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, "trellis.db"), "surveys", 0o600)
	write(t, filepath.Join(from, "certs", "server.crt"), "cert", 0o644)
	write(t, filepath.Join(from, instance.LockFileName), "", 0o600)
	if err := os.Chmod(filepath.Join(from, "certs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(to, "lost+found"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := datamigrate.Copy(from, to, os.Getuid(), os.Getgid()); err != nil {
		t.Fatalf("Copy: %v", err)
	}

	for path, want := range map[string]struct {
		body string
		perm os.FileMode
	}{
		"trellis.db":       {"surveys", 0o600},
		"certs/server.crt": {"cert", 0o644},
	} {
		body, err := os.ReadFile(filepath.Join(to, path))
		if err != nil || string(body) != want.body {
			t.Errorf("%s = %q, %v; want %q", path, body, err, want.body)
		}
		if info, err := os.Stat(filepath.Join(to, path)); err != nil || info.Mode().Perm() != want.perm {
			t.Errorf("%s mode = %v, %v; want %v", path, info.Mode().Perm(), err, want.perm)
		}
	}
	if info, err := os.Stat(filepath.Join(to, "certs")); err != nil || info.Mode().Perm() != 0o750 {
		t.Errorf("certs mode = %v, %v; want 0750", info.Mode().Perm(), err)
	}
	if _, err := os.Stat(filepath.Join(to, instance.LockFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("instance lock copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(from, "trellis.db")); err != nil {
		t.Errorf("source not left in place: %v", err)
	}
}

func TestCopyRefuses(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, from, to string)
		wantErr error
		wantMsg string
	}{
		{
			name: "target in use",
			prepare: func(t *testing.T, from, to string) {
				write(t, filepath.Join(from, "trellis.db"), "old", 0o600)
				write(t, filepath.Join(to, "trellis.db"), "new", 0o600)
			},
			wantErr: datamigrate.ErrTargetInUse,
		},
		{
			name: "symbolic link",
			prepare: func(t *testing.T, from, _ string) {
				write(t, filepath.Join(from, "trellis.db"), "old", 0o600)
				if err := os.Symlink("/etc/shadow", filepath.Join(from, "certs")); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "refusing to migrate",
		},
		{
			name: "store held by a running daemon",
			prepare: func(t *testing.T, from, _ string) {
				lock, err := instance.Acquire(from)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = lock.Release() })
			},
			wantErr: datamigrate.ErrInUse,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := t.TempDir(), t.TempDir()
			tt.prepare(t, from, to)
			before, _ := os.ReadDir(to)

			err := datamigrate.Copy(from, to, os.Getuid(), os.Getgid())
			switch {
			case err == nil:
				t.Fatal("Copy succeeded")
			case tt.wantErr != nil && !errors.Is(err, tt.wantErr):
				t.Fatalf("Copy = %v, want %v", err, tt.wantErr)
			case tt.wantMsg != "" && !strings.Contains(err.Error(), tt.wantMsg):
				t.Fatalf("Copy = %v, want it to mention %q", err, tt.wantMsg)
			}
			if after, _ := os.ReadDir(to); len(after) != len(before) {
				t.Errorf("target changed: %d entries before, %d after", len(before), len(after))
			}
		})
	}
}

func TestCopyRemovesAPartialCopy(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, "a", "readable"), "x", 0o600)
	write(t, filepath.Join(from, "b", "unreadable"), "x", 0o000)
	if os.Getuid() == 0 {
		t.Skip("root reads a 0000 file")
	}

	if err := datamigrate.Copy(from, to, os.Getuid(), os.Getgid()); err == nil {
		t.Fatal("Copy of an unreadable file succeeded")
	}
	if empty, err := datamigrate.Empty(to); err != nil || !empty {
		t.Errorf("target left with a partial copy (empty=%v, err=%v)", empty, err)
	}
}
