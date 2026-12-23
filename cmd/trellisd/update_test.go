// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

func TestUpdateCommand(t *testing.T) {
	t.Setenv(envDataDir, t.TempDir())

	tests := []struct {
		name       string
		goos       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
		// unprivileged cases reach roots' privilege check, which an elevated
		// CI runner would pass.
		unprivileged bool
	}{
		{name: "help", goos: "linux", args: []string{"--help"}, wantCode: exitOK, wantStdout: "Usage: trellisd update"},
		{name: "unknown flag", goos: "linux", args: []string{"--force"}, wantCode: exitUsage, wantStderr: "flag provided but not defined"},
		{name: "positional argument", goos: "linux", args: []string{"now"}, wantCode: exitUsage, wantStderr: `unexpected argument "now"`},
		{name: "macOS refuses and names the download", goos: "darwin", args: nil, wantCode: exitFailure, wantStderr: updatepolicy.ReleasesURL},
		{name: "macOS refuses a mode change too", goos: "darwin", args: []string{"--mode", "off"}, wantCode: exitFailure, wantStderr: "does not update itself"},
		{name: "unknown mode", goos: "linux", args: []string{"--mode", "sometimes"}, wantCode: exitFailure, wantStderr: "--mode"},
		{name: "empty mode is checked", goos: "linux", args: []string{"--mode="}, wantCode: exitFailure, wantStderr: "--mode"},
		{name: "scheduled takes no other flag", goos: "linux", args: []string{"--scheduled", "--mode", "off"}, wantCode: exitFailure, wantStderr: "--scheduled takes no other flag"},
		{name: "settle takes no other flag", goos: "linux", args: []string{"--settle", "--scheduled"}, wantCode: exitFailure, wantStderr: "--settle takes no other flag"},
		{name: "relative source directory", goos: "linux", args: []string{"--source", "releases"}, wantCode: exitFailure, wantStderr: "--source"},
		{name: "unprivileged install", goos: "linux", args: nil, wantCode: exitNotPrivileged, wantStderr: "run this as root", unprivileged: true},
		{name: "unprivileged mode change", goos: "windows", args: []string{"--mode", "check"}, wantCode: exitNotPrivileged, wantStderr: "run this as root", unprivileged: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.unprivileged && update.Privileged() {
				t.Skip("this process is privileged")
			}
			var stdout, stderr bytes.Buffer
			code := updateCommand(t.Context(), tc.goos, tc.args, &stdout, &stderr)
			if code != tc.wantCode {
				t.Fatalf("updateCommand(%q) = %d, want %d; stderr %q", tc.args, code, tc.wantCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), tc.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tc.wantStdout)
			}
			if !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tc.wantStderr)
			}
		})
	}
}

func TestHandleArgsDispatchesUpdateAndVersion(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"update", "--help"}, {"version"}} {
		var stdout, stderr bytes.Buffer
		if code, done := handleArgs(args, strings.NewReader(""), &stdout, &stderr); !done || code != exitOK {
			t.Errorf("handleArgs(%q) = (%d, %v), want (0, true); stderr %q", args, code, done, stderr.String())
		}
	}
}

// roots' update verb reads `version --json` from the installed binary of a
// Windows install that runs no service.
func TestVersionJSON(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	if code := versionCommand([]string{"--json"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("version --json = %d; stderr %q", code, stderr.String())
	}
	var build struct {
		Version     string `json:"version"`
		UIBuildHash string `json:"uiBuildHash"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &build); err != nil || build.Version == "" {
		t.Fatalf("version --json = %q (%v), want a version", stdout.String(), err)
	}
	// A test build embeds no UI, which roots must see as an empty hash.
	if build.UIBuildHash != "" {
		t.Errorf("uiBuildHash = %q for a build with no UI, want empty", build.UIBuildHash)
	}
	if code := versionCommand([]string{"extra"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("version extra = %d, want %d", code, exitUsage)
	}
}

func TestDescribeUpdateSettings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		settings update.Settings
		want     string
	}{
		{update.Settings{Mode: update.ModeOff}, "Updates are off"},
		{update.Settings{Mode: update.ModeCheck}, "checks for updates and shows them, from github"},
		{update.Settings{Mode: update.ModeAutomatic, Source: "/srv/trellis"}, "installed automatically, from /srv/trellis"},
	} {
		if got := describeUpdateSettings(tc.settings); !strings.Contains(got, tc.want) {
			t.Errorf("describeUpdateSettings(%+v) = %q, want it to contain %q", tc.settings, got, tc.want)
		}
	}
}

func TestDaemonBuildHealth(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		build   buildinfo.Info
		want    string
		wantErr string
	}{
		{name: "the target with its UI", build: buildinfo.Info{Version: "v1.2.0", UIBuildHash: "abc"}, want: "1.2.0"},
		{name: "an older build", build: buildinfo.Info{Version: "v1.1.0", UIBuildHash: "abc"}, want: "1.2.0", wantErr: "not"},
		{name: "no UI embedded", build: buildinfo.Info{Version: "v1.2.0", UIBuildHash: buildinfo.Unknown}, want: "1.2.0", wantErr: "uiBuildHash"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(tc.build)
			}))
			defer srv.Close()
			build, err := fetchBuild(t.Context(), srv.Client(), srv.URL+buildinfo.Path)
			if err != nil {
				t.Fatal(err)
			}
			err = checkBuild(tc.want, build)
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("checkBuild = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("checkBuild = %v, want an error naming %q", err, tc.wantErr)
			}
		})
	}
}
