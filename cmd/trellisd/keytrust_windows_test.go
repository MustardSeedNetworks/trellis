// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/securedir/securedirtest"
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

// An ordinary user may not look at the service's directory, and has their own.
func TestAUserSetsUpTheirOwnDirectory(t *testing.T) {
	securedirtest.WithoutAdministratorsRights(t, func() string {
		service, err := apppaths.DataDir()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(filepath.Dir(service)); err == nil {
			t.Skip("Trellis is installed here")
		}
		if err = prepareDefaultDataDir(service); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(service)) })
		return service
	}, func(service string) {
		if _, err := os.ReadDir(service); err == nil {
			t.Fatal("the user can read the service's directory, so this proves nothing")
		}
		own := userFolder(t)
		t.Setenv(envDataDir, own)
		var stdout, stderr bytes.Buffer
		code := setupCommand(t.Context(), []string{"--password-stdin"}, strings.NewReader(testPassword), &stdout, &stderr)
		if code != exitOK {
			t.Fatalf("setup ended with %d: %s", code, &stderr)
		}
		if _, err := os.Stat(auth.PathsFor(own).Store); err != nil {
			t.Errorf("no account in the user's own directory: %v", err)
		}
	})
}

// userFolder is a folder in this user's profile. The usual one for temporary files can be
// below a folder for administrators only. It comes before any t.TempDir of the test.
func userFolder(t *testing.T) string {
	t.Helper()
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMP", cache)
	return t.TempDir()
}
