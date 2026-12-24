// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// The service trusts SYSTEM and Administrators alone, so what a console writes in
// its data directory must not add the console's account.
func TestTrustAddsNoAccountInTheServiceDirectory(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("the test process is not elevated")
	}
	service, err := apppaths.DataDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, dir string
		wantOwn   bool
	}{
		{name: "the service's directory", dir: service},
		{name: "another case", dir: strings.ToUpper(service)},
		{name: "a user's directory", dir: t.TempDir(), wantOwn: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trust, err := readerTrust(tc.dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(trust.ExtraTrustedSIDs) == 1; got != tc.wantOwn {
				t.Errorf("readerTrust(%q) adds the running account: %v, want %v", tc.dir, got, tc.wantOwn)
			}
		})
	}
}

func TestSameFolderSeesThroughOtherNames(t *testing.T) {
	folder, other := t.TempDir(), t.TempDir()
	junction := filepath.Join(t.TempDir(), "junction")
	if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", junction, folder).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}
	for _, name := range []string{strings.ToUpper(folder), `\\?\` + folder, junction, filepath.Join(other, "what?")} {
		if !sameFolder(name, folder) {
			t.Errorf("%q is not seen as %q", name, folder)
		}
	}
	if sameFolder(other, folder) {
		t.Errorf("%q is seen as %q", other, folder)
	}
}
