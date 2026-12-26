// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// The service trusts SYSTEM and Administrators alone, so what a console writes in
// its data directory must not add the console's account.
//
// On a computer without Trellis it makes the real default directory under
// %ProgramData%, and removes it again: only what is there is found under every name.
func TestTrustAddsNoAccountInTheServiceDirectory(t *testing.T) {
	service, err := apppaths.DataDir()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(service); err != nil {
		made := service
		for parent := filepath.Dir(made); ; parent = filepath.Dir(made) {
			if _, statErr := os.Stat(parent); statErr == nil {
				break
			}
			made = parent
		}
		if err = securedir.Ensure(service, serviceTrust); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(made) })
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, dir string
		want      []string
	}{
		{name: "the service's directory", dir: service},
		{name: "another case", dir: strings.ToUpper(service)},
		{name: "a junction to it", dir: junctionTo(t, service)},
		{name: "a user's directory", dir: t.TempDir(), want: []string{user.User.Sid.String()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trust, err := readerTrust(tc.dir)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(trust.ExtraTrustedSIDs, tc.want) {
				t.Errorf("readerTrust(%q) adds %q, want %q", tc.dir, trust.ExtraTrustedSIDs, tc.want)
			}
		})
	}
}

// No service runs over a user's own directory, so setup reset leaves the certificate
// there as it is.
func TestSetupResetKeepsAUsersOwnAccess(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(envDataDir, dir)
	trust, err := auth.Trust()
	if err != nil {
		t.Fatal(err)
	}
	certs := filepath.Join(dir, certDirName)
	cert, key := filepath.Join(certs, httpserver.DefaultCertFileName), filepath.Join(certs, httpserver.DefaultKeyFileName)
	if _, err = httpserver.EnsureCertificate(nil, cert, key, httpserver.CertOptions{Dir: trust}); err != nil {
		t.Fatal(err)
	}
	before := access(t, certs)
	if status := setupInstallerCommand(t.Context(), setupResetVerb, nil, io.Discard, os.Stderr); status != 0 {
		t.Fatalf("setup reset ended with %d", status)
	}
	if after := access(t, certs); after != before {
		t.Errorf("setup reset changed the access from\n%s\nto\n%s", before, after)
	}
}

func access(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "icacls", dir, "/t").CombinedOutput()
	if err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
	return string(out)
}

func junctionTo(t *testing.T, folder string) string {
	t.Helper()
	junction := filepath.Join(t.TempDir(), "junction")
	if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", junction, folder).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}
	return junction
}

func TestSameFolderSeesThroughOtherNames(t *testing.T) {
	folder, other := t.TempDir(), t.TempDir()
	for _, name := range []string{strings.ToUpper(folder), `\\?\` + folder, junctionTo(t, folder), filepath.Join(other, "what?")} {
		if !sameFolder(name, folder) {
			t.Errorf("%q is not seen as %q", name, folder)
		}
	}
	if sameFolder(other, folder) {
		t.Errorf("%q is seen as %q", other, folder)
	}
}

// Access denied says nothing about whose folder it is when an administrator or the
// service gets it.
func TestAFolderKeptFromAnAdministratorMayBeTheServices(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an elevated administrator")
	}
	withoutBackupPrivilege(t)
	const forSystem, forAll = "D:P(A;OICI;FA;;;SY)", "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
	parent := t.TempDir()
	closed := filepath.Join(parent, "closed")
	if err := os.Mkdir(closed, 0o700); err != nil {
		t.Fatal(err)
	}
	setDACL(t, closed, forSystem)
	setDACL(t, parent, forSystem)
	t.Cleanup(func() { setDACL(t, parent, forAll); setDACL(t, closed, forAll) })
	if _, err := os.Stat(closed); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Stat = %v; want access denied, or the test shows nothing", err)
	}
	if !sameFolder(closed, t.TempDir()) {
		t.Error("a folder that cannot be looked at is taken for another one")
	}
	if outOfSight(windows.ERROR_ACCESS_DENIED) {
		t.Error("access denied counts as an ordinary user's")
	}
}

// withoutBackupPrivilege turns off the right to look at any file whatever its access
// is, until the test ends. Git Bash turns it on for what it starts, the tests in CI
// among them. The right belongs to the whole process, so no other test may run
// meanwhile: do not call this from a parallel test.
func withoutBackupPrivilege(t *testing.T) {
	t.Helper()
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = token.Close() })
	name, err := windows.UTF16PtrFromString("SeBackupPrivilege")
	if err != nil {
		t.Fatal(err)
	}
	off := windows.Tokenprivileges{PrivilegeCount: 1}
	if err = windows.LookupPrivilegeValue(nil, name, &off.Privileges[0].Luid); err != nil {
		t.Fatal(err)
	}
	var before windows.Tokenprivileges
	var size uint32
	if err = windows.AdjustTokenPrivileges(token, false, &off, uint32(unsafe.Sizeof(before)), &before, &size); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := windows.AdjustTokenPrivileges(token, false, &before, 0, nil, nil); err != nil {
			t.Errorf("turn the backup privilege back on: %v", err)
		}
	})
}

// An ordinary user cannot look at the service's folder, so another name for it does
// not count as the service's. Nothing can be done through it either: access is
// denied. It needs an ordinary user and the installed service, so CI skips it.
func TestAnotherNameForAFolderOutOfSightIsNotTheServices(t *testing.T) {
	service, err := apppaths.DataDir()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(service); !outOfSight(err) {
		t.Skip("needs an ordinary user on a computer with the service")
	}
	programData := os.Getenv("ProgramData")
	long, err := windows.UTF16PtrFromString(programData)
	if err != nil {
		t.Fatal(err)
	}
	short := make([]uint16, windows.MAX_PATH)
	if _, err = windows.GetShortPathName(long, &short[0], windows.MAX_PATH); err != nil {
		t.Fatal(err)
	}
	below, err := filepath.Rel(programData, service)
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		dir  string
		ours bool
	}{
		"its own name": {service, true},
		"a short name": {filepath.Join(windows.UTF16ToString(short), below), false},
		"a junction":   {junctionTo(t, service), false},
	} {
		if ours, err := isServiceDataDir(tc.dir); err != nil || ours != tc.ours {
			t.Errorf("%s, %s: isServiceDataDir = %v, %v; want %v", name, tc.dir, ours, err, tc.ours)
		}
		planted := filepath.Join(tc.dir, "planted")
		err := os.WriteFile(planted, nil, 0o600)
		if err == nil {
			err = os.Remove(planted)
			t.Errorf("%s: wrote %s there, removed again: %v; want access denied", name, planted, err)
		} else if !errors.Is(err, fs.ErrPermission) {
			t.Errorf("%s: writing there = %v; want access denied", name, err)
		}
	}
}
