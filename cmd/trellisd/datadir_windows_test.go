// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"golang.org/x/sys/windows"
)

// fileAllAccess is FILE_ALL_ACCESS, SDDL's FA, which x/sys/windows does not name.
const fileAllAccess = 0x1f01ff

// assertPrivate fails unless path is owned by Administrators with a protected
// DACL that grants full control to SYSTEM and Administrators and nobody else.
func assertPrivate(t *testing.T, path string) {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read security of %s: %v", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil {
		t.Fatal(err)
	}
	if !owner.IsWellKnown(windows.WinBuiltinAdministratorsSid) {
		t.Errorf("%s is owned by %s, want Administrators", path, owner)
	}
	control, _, err := sd.Control()
	if err != nil {
		t.Fatal(err)
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		t.Errorf("%s inherits from its parent: %s", path, sd)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	var granted []string
	for i := range uint32(dacl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			t.Fatal(err)
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Mask != fileAllAccess {
			t.Errorf("%s has an ACE other than full control: %s", path, sd)
		}
		granted = append(granted, sid.String())
	}
	slices.Sort(granted)
	if want := []string{"S-1-5-18", "S-1-5-32-544"}; !slices.Equal(granted, want) {
		t.Errorf("%s grants %v, want only SYSTEM and Administrators (%v)", path, granted, want)
	}
}

// The default data directory holds the TLS key and the credential store, so
// it and the log directory are created for SYSTEM and Administrators alone,
// with no access for Users and nothing inherited from %ProgramData%. CI's
// runner is elevated; its temp directory sits under a profile owned by the
// runner's account, so verification trusts that account as well.
func TestPrepareDirsCreatesThemPrivate(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "Trellis")
	dataDir, logDir := filepath.Join(root, "data"), filepath.Join(root, "logs")
	if err := prepareDirs(dataDir, logDir, currentUserTrust(t)); err != nil {
		t.Fatalf("prepareDirs: %v", err)
	}
	assertPrivate(t, dataDir)
	assertPrivate(t, logDir)
}

// An existing directory is verified, never repaired: one that lets Users
// write is refused and left as it was, for an administrator to inspect.
func TestPrepareDirsRefusesALoosenedDataDir(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "Trellis")
	dataDir := filepath.Join(root, "data")
	if err := securedir.Ensure(dataDir, serviceTrust); err != nil {
		t.Fatal(err)
	}
	setDACL(t, dataDir, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FW;;;BU)")
	if err := prepareDirs(dataDir, filepath.Join(root, "logs"), currentUserTrust(t)); !errors.Is(err, securedir.ErrUnsafeAccess) {
		t.Fatalf("prepareDirs() = %v, want %v", err, securedir.ErrUnsafeAccess)
	}
	sd, err := windows.GetNamedSecurityInfo(dataDir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	if got := sd.String(); !strings.Contains(got, ";;;BU)") {
		t.Fatalf("prepareDirs repaired %s: %s", dataDir, got)
	}
}

// A directory owned outside SYSTEM and Administrators, or loosened, is refused
// with the fix; the cause stays matchable.
func TestRefusedDataDirNamesTheFix(t *testing.T) {
	t.Parallel()
	for _, cause := range []error{securedir.ErrUntrustedOwner, securedir.ErrUnsafeAccess, securedir.ErrReparsePoint} {
		err := refusedDataDir(cause)
		if !errors.Is(err, cause) || !strings.Contains(err.Error(), "trellisd setup reset") {
			t.Errorf("refusedDataDir(%v) = %v, want it to keep the cause and name the fix", cause, err)
		}
	}
}

// The repair command is only for a file in a directory that is the service's: one
// that somebody else may have planted is to be inspected.
func TestRefusedDataDirNeverRepairsThePlantedOne(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	const private, open = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)", "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;BU)"
	for name, tc := range map[string]struct {
		dirDACL, fileDACL string
		dirOwner          *windows.SID
		repair            bool
	}{
		"a file open to others":            {dirDACL: private, fileDACL: open},
		"a file open to the administrator": {dirDACL: private, fileDACL: "D:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;FA;;;" + user.User.Sid.String() + ")", repair: true},
		"the directory open to others":     {dirDACL: open, fileDACL: private},
		"the directory of another":         {dirDACL: private, fileDACL: private, dirOwner: user.User.Sid},
	} {
		t.Run(name, func(t *testing.T) {
			// Not under the profile, which the service's trust refuses.
			root, err := os.OpenRoot(os.Getenv("ProgramData"))
			if err != nil {
				t.Fatal(err)
			}
			name := "trellis-test-" + rand.Text()
			t.Cleanup(func() { _ = root.RemoveAll(name); _ = root.Close() })
			dir := filepath.Join(root.Name(), name, "data")
			if err = securedir.Ensure(dir, serviceTrust); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "server.key")
			if err = securedir.WriteFile(file, nil, serviceTrust); err != nil {
				t.Fatal(err)
			}
			setDACL(t, file, tc.fileDACL)
			setDACL(t, dir, tc.dirDACL)
			if tc.dirOwner != nil {
				if err = windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION, tc.dirOwner, nil, nil, nil); err != nil {
					t.Fatal(err)
				}
			}
			_, err = verifyDataDir(dir, serviceTrust)
			if err == nil {
				t.Fatal("the directory was accepted")
			}
			repairs := strings.Contains(err.Error(), "icacls") || strings.Contains(err.Error(), "takeown")
			if repairs != tc.repair || !strings.Contains(err.Error(), dir) {
				t.Errorf("%v; want the path named and a repair command: %v", err, tc.repair)
			}
			if !tc.repair && !strings.Contains(err.Error(), "Inspect it") {
				t.Errorf("%v; want it to ask for an inspection", err)
			}
		})
	}
}

// An update is refused where the service would not start afterwards, so it has to
// look at every directory the service starts on.
func TestAnUpdateChecksTheServicesDirectories(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(envDataDir, dir)
	cli, err := newUpdateCLI(io.Discard)
	if err != nil {
		t.Fatalf("newUpdateCLI: %v", err)
	}
	logDir, err := apppaths.ServiceLogDir()
	if err != nil {
		t.Fatal(err)
	}
	for what, used := range map[string]string{
		"data": dir, "certificate": certLocator(dir).Resolve().Dir, "log": logDir,
	} {
		if !slices.ContainsFunc(cli.ServiceDirs, func(checked string) bool {
			rel, relErr := filepath.Rel(checked, used)
			return relErr == nil && filepath.IsLocal(rel)
		}) {
			t.Errorf("the update looks at %v, not at the %s directory %s", cli.ServiceDirs, what, used)
		}
	}
}
