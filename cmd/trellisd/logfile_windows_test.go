// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"crypto/rand"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/logsetup"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"golang.org/x/sys/windows"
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

// An update checks every file in the log directory, so the ones the service rotates
// and compresses must pass, whichever elevated account it runs as.
func TestTheServicesRotatedLogsPassTheUpdatesCheck(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an elevated token")
	}
	if err := securedir.OwnFilesAsAdministrators(); err != nil { // as main does
		t.Fatal(err)
	}
	logDir, err := apppaths.ServiceLogDir()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(filepath.Dir(filepath.Dir(logDir)), "trellis-test-"+rand.Text()) // under ProgramData
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	dir := filepath.Join(root, "logs")
	if err = ensureLogDir(dir, serviceTrust); err != nil {
		t.Fatal(err)
	}
	logger, err := openLogFile(filepath.Join(dir, "trellisd.log"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = logger.Write([]byte("before\n")); err != nil {
		t.Fatal(err)
	}
	if err = logger.Rotate(); err != nil {
		t.Fatal(err)
	}
	if _, err = logger.Write([]byte("after\n")); err != nil {
		t.Fatal(err)
	}
	// Compressing goes on in the background; the plain file goes last.
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		packed, _ := filepath.Glob(filepath.Join(dir, "trellisd-*.log.gz"))
		plain, _ := filepath.Glob(filepath.Join(dir, "trellisd-*.log"))
		if len(packed) == 1 && len(plain) == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("compressed files = %v, others = %v; want one and none", packed, plain)
		}
	}
	if err = logger.Close(); err != nil {
		t.Fatal(err)
	}
	if err = securedir.Verify(dir, securedir.Options{}); err != nil {
		t.Errorf("Verify = %v", err)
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

// junction puts a link in the place of folder, as `mklink /J` does.
func junction(t *testing.T, folder, target string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", folder, target).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v\n%s", err, out)
	}
}

// An administrator moved the folder of Trellis to another disk and left a link. The
// service opens no log behind it, and `setup reset` makes no folder there.
func TestALinkInPlaceOfTheDataFolder(t *testing.T) {
	t.Parallel()
	trust := currentUserTrust(t)
	root := filepath.Join(t.TempDir(), "Trellis")
	junction(t, root, t.TempDir())
	data, logs := filepath.Join(root, "data"), filepath.Join(root, "logs")

	setupErr := prepareDirs(data, logs, trust)
	if err := ensureLogDir(logs, trust); err != nil {
		t.Fatal(err)
	}
	_, logErr := logsetup.RotatingFile(filepath.Join(logs, "trellisd.log"), logsetup.Rotation{Trust: &trust})
	for name, err := range map[string]error{"setup reset": setupErr, "the log": refusedLogDir(logErr, logs)} {
		if !errors.Is(err, securedir.ErrReparsePoint) {
			t.Errorf("%s: %v, want ErrReparsePoint", name, err)
			continue
		}
		if text := err.Error(); !strings.Contains(text, root+" is a link") ||
			!strings.Contains(text, `rmdir "`+root+`"`) || strings.Contains(text, "inspect") {
			t.Errorf("%s: %q does not name the link and its repair", name, text)
		}
	}
}

func TestALinkInPlaceOfTheLogFolder(t *testing.T) {
	t.Parallel()
	trust := currentUserTrust(t)
	root := filepath.Join(t.TempDir(), "Trellis")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	protect(t, root, trust)
	logs := filepath.Join(root, "logs")
	junction(t, logs, t.TempDir())

	_, err := logsetup.RotatingFile(filepath.Join(logs, "trellisd.log"), logsetup.Rotation{Trust: &trust})
	err = refusedLogDir(err, logs)
	if !errors.Is(err, securedir.ErrReparsePoint) || !strings.Contains(err.Error(), "inspect "+logs+" and remove it") {
		t.Errorf("%v, want the advice about the log folder", err)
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
