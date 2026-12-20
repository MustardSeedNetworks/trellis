// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/winservice"
	"golang.org/x/sys/windows"
)

// The service registers only a binary under %ProgramFiles%\Trellis, the
// directory install.ps1 copies trellisd.exe to.
func TestTrellisServiceInstallDir(t *testing.T) {
	t.Parallel()
	programFiles, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		t.Fatal(err)
	}
	service, err := trellisService([]string{envDataDir + `=C:\data`})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(programFiles, "Trellis"); !strings.EqualFold(service.InstallDir, want) {
		t.Errorf("InstallDir = %q, want %q", service.InstallDir, want)
	}
	// LocalSystem (an empty account) and automatic start (ADR-0015).
	if service.Account != "" || service.StartType != winservice.StartAutomatic {
		t.Errorf("account/start = %q/%v, want LocalSystem/automatic", service.Account, service.StartType)
	}
	if got := strings.Join(service.Args, " "); got != "service run" {
		t.Errorf("Args = %q, want %q", got, "service run")
	}
}

// currentUserTrust trusts the account running the tests, standing in for the
// service account: the runner is neither SYSTEM nor the Trellis virtual account.
func currentUserTrust(t *testing.T) securedir.Options {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatalf("read process token user: %v", err)
	}
	return securedir.Options{ExtraTrustedSIDs: []string{user.User.Sid.String()}}
}

// protect gives dir the descriptor install.ps1 writes: SYSTEM, Administrators
// and the trusted account only, inherited by children.
func protect(t *testing.T, dir string, trust securedir.Options) {
	t.Helper()
	setDACL(t, dir, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;"+trust.ExtraTrustedSIDs[0]+")")
}

// setDACL replaces path's DACL with the one in sddl, protected.
func setDACL(t *testing.T, path, sddl string) {
	t.Helper()
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatalf("parse %q: %v", sddl, err)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		t.Fatalf("DACL of %q: %v", sddl, err)
	}
	err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
	if err != nil {
		t.Fatalf("set DACL on %s: %v", path, err)
	}
}

func TestVerifyDataDir(t *testing.T) {
	t.Parallel()

	trust := currentUserTrust(t)
	base := t.TempDir()
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	installed := func(t *testing.T) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "data")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		protect(t, dir, trust)
		return dir
	}

	tests := []struct {
		name    string
		dir     func(t *testing.T) string
		wantErr string
		wantIs  error
	}{
		{name: "the installer's layout is accepted", dir: installed},
		{
			name:    "a missing directory is refused",
			dir:     func(*testing.T) string { return filepath.Join(base, "missing") },
			wantErr: "does not exist",
		},
		{name: "a file is refused", dir: func(*testing.T) string { return file }, wantIs: windows.ERROR_DIRECTORY},
		{
			name: "an extra user ACE is refused, not repaired",
			dir: func(t *testing.T) string {
				dir := installed(t)
				setDACL(t, dir, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;"+trust.ExtraTrustedSIDs[0]+")(A;OICI;FA;;;BU)")
				return dir
			},
			wantIs: securedir.ErrUnsafeAccess,
		},
		{
			name: "a junction inside the directory is refused",
			dir: func(t *testing.T) string {
				dir := installed(t)
				target := filepath.Join(t.TempDir(), "target")
				if err := os.Mkdir(target, 0o700); err != nil {
					t.Fatal(err)
				}
				junction := filepath.Join(dir, "junction")
				out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", junction, target).CombinedOutput()
				if err != nil {
					t.Fatalf("mklink /J: %v: %s", err, out)
				}
				return dir
			},
			wantIs: securedir.ErrReparsePoint,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := verifyDataDir(tc.dir(t), trust)
			switch {
			case tc.wantIs != nil:
				if !errors.Is(err, tc.wantIs) {
					t.Fatalf("verifyDataDir() = %v, want %v", err, tc.wantIs)
				}
			case tc.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("verifyDataDir() = %v, want one containing %q", err, tc.wantErr)
				}
			case err != nil || got == "":
				t.Fatalf("verifyDataDir() = %q, %v; want a canonical path", got, err)
			}
		})
	}
}
