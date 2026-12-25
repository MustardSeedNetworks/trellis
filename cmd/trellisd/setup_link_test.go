// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// issueSetupCode writes a setup code under dataDir the way an unclaimed
// daemon does when it starts.
func issueSetupCode(t *testing.T, dataDir string) string {
	t.Helper()
	trust, err := auth.Trust()
	if err != nil {
		t.Fatal(err)
	}
	codes, err := setupcode.New(auth.PathsFor(dataDir).Setup, setupcode.DefaultTTL, setupcode.Options{Trust: trust})
	if err != nil {
		t.Fatal(err)
	}
	issued, err := codes.Issue()
	if err != nil {
		t.Fatal(err)
	}
	return issued.Path
}

var setupLinkPattern = regexp.MustCompile(`^https://localhost:8446/setup#code=[A-Z0-9-]+\n$`)

// The installer verbs read the installed service's state and turn roots'
// result into the exit statuses the packages key on.
func TestSetupInstallerVerbs(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		code, claimed bool
		want          int
		output        *regexp.Regexp
	}{
		{"link prints the link", []string{"link"}, true, false, setupcode.ExitOK, setupLinkPattern},
		{"link on a claimed daemon", []string{"link"}, true, true, setupcode.ExitAlreadySetUp, nil},
		{"link with no code", []string{"link"}, false, false, setupcode.ExitNoFreshCode, nil},
		{"link stray argument", []string{"link", "now"}, true, false, setupcode.ExitUsage, nil},
		{"link unknown flag", []string{"link", "--bogus"}, true, false, setupcode.ExitUsage, nil},
		{"reset stray argument", []string{"reset", "now"}, true, false, setupcode.ExitUsage, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			t.Setenv(envDataDir, dataDir)
			if tc.code {
				issueSetupCode(t, dataDir)
			}
			if tc.claimed {
				if code, _, stderr := runSetup(t, testPassword+"\n", "--password-stdin"); code != exitOK {
					t.Fatalf("claim = %d: %s", code, stderr)
				}
			}
			code, stdout, stderr := runSetup(t, "", tc.args...)
			if code != tc.want {
				t.Fatalf("setup %q = %d, stderr %q; want %d", tc.args, code, stderr, tc.want)
			}
			if tc.output != nil && !tc.output.MatchString(stdout) {
				t.Fatalf("setup %q printed %q", tc.args, stdout)
			}
			if code != setupcode.ExitOK && !strings.Contains(stderr, "trellisd setup "+tc.args[0]) {
				t.Fatalf("a failure printed %q, not naming the verb", stderr)
			}
		})
	}
}

// reset removes the setup-code directory before the service starts, so the
// service writes a fresh code under its own account; a second reset finds
// nothing to do.
func TestSetupResetRemovesTheCodeDirectory(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	issueSetupCode(t, dataDir)
	for range 2 {
		if code, _, stderr := runSetup(t, "", "reset"); code != exitOK {
			t.Fatalf("setup reset = %d: %s", code, stderr)
		}
		if _, err := os.Stat(auth.PathsFor(dataDir).Setup); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("the setup-code directory survived reset: %v", err)
		}
	}
}
