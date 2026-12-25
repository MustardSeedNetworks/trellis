// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/logsetup"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
)

func TestServiceLogFileRotatesThroughSecuredir(t *testing.T) {
	t.Parallel()

	trust := currentUserTrust(t)
	dir := filepath.Join(t.TempDir(), "logs")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	protect(t, dir, trust)
	path := filepath.Join(dir, "trellisd.log")

	logger, err := logsetup.RotatingFile(path, logsetup.Rotation{MaxSizeMB: logMaxSizeMB, Trust: &trust})
	if err != nil {
		t.Fatalf("RotatingFile: %v", err)
	}
	if _, err := logger.Write([]byte("before\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := logger.Rotate(); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if _, err := logger.Write([]byte("after\n")); err != nil {
		t.Fatalf("write after rotate: %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if got, err := os.ReadFile(path); err != nil || string(got) != "after\n" {
		t.Errorf("live log = %q, %v; want %q", got, err, "after\n")
	}
	backups, err := filepath.Glob(filepath.Join(dir, "trellisd-*.log"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("rotated backups = %v, %v; want one", backups, err)
	}
	// The rotated file was created by lumberjack, not securedir; it must still
	// be something the service would verify, which is what a restart does.
	if err := securedir.Verify(dir, trust); err != nil {
		t.Errorf("Verify after rotation: %v", err)
	}
}

func TestCreateLogFileRefusesWhatSecuredirRefuses(t *testing.T) {
	t.Parallel()

	trust := currentUserTrust(t)
	dir := filepath.Join(t.TempDir(), "logs")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	protect(t, dir, trust)

	target := filepath.Join(t.TempDir(), "elsewhere.log")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked.log")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symbolic link on this runner: %v", err)
	}

	tests := []struct {
		name string
		path string
		want error
	}{
		{name: "a link planted as the log file", path: link, want: securedir.ErrReparsePoint},
		{name: "a missing log directory", path: filepath.Join(dir, "absent", "trellisd.log"), want: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := logsetup.RotatingFile(tc.path, logsetup.Rotation{Trust: &trust}); !errors.Is(err, tc.want) {
				t.Fatalf("RotatingFile() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestEnsureLogDir(t *testing.T) {
	t.Parallel()
	trust := currentUserTrust(t)
	newRoot := func(t *testing.T) string {
		t.Helper()
		root := filepath.Join(t.TempDir(), "Trellis")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		protect(t, root, trust)
		return root
	}

	t.Run("a missing one is made private", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(newRoot(t), "logs")
		if err := ensureLogDir(dir, trust); err != nil {
			t.Fatalf("ensureLogDir() = %v", err)
		}
		if err := securedir.Verify(dir, trust); err != nil {
			t.Errorf("Verify() = %v", err)
		}
	})

	t.Run("none is made in a directory others can change", func(t *testing.T) {
		t.Parallel()
		root := newRoot(t)
		setDACL(t, root, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;"+trust.ExtraTrustedSIDs[0]+")(A;OICI;FA;;;BU)")
		dir := filepath.Join(root, "logs")
		if err := ensureLogDir(dir, trust); !errors.Is(err, securedir.ErrUnsafeAccess) {
			t.Errorf("ensureLogDir() = %v, want ErrUnsafeAccess", err)
		}
		if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the directory was made (%v)", err)
		}
	})
}
