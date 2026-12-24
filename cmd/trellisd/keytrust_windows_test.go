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

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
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

// No service runs over a user's own directory, so setup reset leaves the sign-in
// files there as they are.
func TestSetupResetKeepsAUsersOwnAccess(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(envDataDir, dir)
	trust, err := auth.Trust()
	if err != nil {
		t.Fatal(err)
	}
	store := auth.PathsFor(dir).Store
	if err = securedir.Ensure(store, trust); err != nil {
		t.Fatal(err)
	}
	for _, name := range credstore.Files() {
		if err = securedir.WriteFile(filepath.Join(store, name), nil, trust); err != nil {
			t.Fatal(err)
		}
	}
	before := access(t, store)
	if status := setupInstallerCommand(t.Context(), setupResetVerb, nil, io.Discard, os.Stderr); status != 0 {
		t.Fatalf("setup reset ended with %d", status)
	}
	if after := access(t, store); after != before {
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
// service gets it. An ordinary user's side needs one, and runs in the proof of the
// package.
func TestAFolderKeptFromAnAdministratorMayBeTheServices(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an elevated administrator")
	}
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
