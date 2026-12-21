// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// sddlOf reads path's owner and DACL back as SDDL.
func sddlOf(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read security of %s: %v", path, err)
	}
	return sd.String()
}

// The default data directory holds the TLS key and the credential store, so
// it is created for SYSTEM and Administrators alone, with no access for Users
// and nothing inherited from %ProgramData%. CI's runner is elevated.
func TestPrepareDefaultDataDirCreatesItPrivate(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "Trellis", "data")
	if err := prepareDefaultDataDir(dir); err != nil {
		t.Fatalf("prepareDefaultDataDir: %v", err)
	}
	const want = "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
	if got := sddlOf(t, dir); got != want {
		t.Fatalf("created %s with %s, want %s", dir, got, want)
	}
}

// An existing directory is not repaired or re-owned: whoever made it, the
// service's verifyDataDir is what judges it.
func TestPrepareDefaultDataDirLeavesAnExistingOneAlone(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	setDACL(t, dir, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FR;;;BU)")
	before := sddlOf(t, dir)
	if err := prepareDefaultDataDir(dir); err != nil {
		t.Fatalf("prepareDefaultDataDir: %v", err)
	}
	if after := sddlOf(t, dir); after != before {
		t.Fatalf("prepareDefaultDataDir changed %s from %s to %s", dir, before, after)
	}
}
