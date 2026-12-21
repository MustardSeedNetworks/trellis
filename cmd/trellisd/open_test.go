// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"strings"
	"testing"
)

// open takes no arguments: anything after it is refused before a browser is
// opened, and --help prints the usage and succeeds.
func TestOpenCommandRefusesArguments(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"--help"}, exitOK},
		{[]string{"-h"}, exitOK},
		{[]string{"now"}, exitUsage},
	} {
		var stdout, stderr bytes.Buffer
		if got := openCommand(t.Context(), tc.args, &stdout, &stderr); got != tc.want {
			t.Errorf("open %v = %d, want %d", tc.args, got, tc.want)
		}
		if !strings.Contains(stderr.String(), "Usage: trellisd open") {
			t.Errorf("open %v printed no usage: %q", tc.args, stderr.String())
		}
	}
}

// Each platform's hints name its own way to start Trellis, and every hint
// sends the operator back to `trellisd open`.
func TestOpenHintsNameThePlatformsCommands(t *testing.T) {
	for goos, start := range map[string]string{
		"linux":   "systemctl start trellisd",
		"darwin":  "open -a Trellis",
		"windows": "trellisd service start",
	} {
		hints := openHints(goos)
		if !strings.Contains(hints.Start, start) {
			t.Errorf("%s: start hint %q does not name %q", goos, hints.Start, start)
		}
		for _, hint := range []string{hints.Start, hints.InstallCA} {
			if !strings.Contains(hint, "install-ca") && hint == hints.InstallCA {
				t.Errorf("%s: certificate hint %q does not name install-ca", goos, hint)
			}
			if !strings.HasSuffix(hint, "then run `trellisd open` again.") {
				t.Errorf("%s: hint %q does not end by sending the operator back", goos, hint)
			}
		}
	}
}
