// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"strings"
	"testing"
)

// The help is one text for every system, and Windows has no sudo.
func TestHelpNamesNoSudo(t *testing.T) {
	t.Parallel()
	for _, verb := range []string{"", "service", "install-ca", "setup", "open", "backup", "restore", "support-bundle", "update"} {
		t.Run("trellisd "+verb, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			args := append(strings.Fields(verb), "--help")
			if _, done := handleArgs(args, strings.NewReader(""), &stdout, &stderr); !done {
				t.Fatal("the daemon would start")
			}
			text := stdout.String() + stderr.String()
			if !strings.Contains(text, "trellisd") || strings.Contains(text, "sudo") || strings.Contains(text, "elevated") {
				t.Errorf("help names sudo or an elevated prompt, or is missing:\n%s", text)
			}
		})
	}
}
