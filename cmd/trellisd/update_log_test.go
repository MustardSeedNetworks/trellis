// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"io"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/update"
)

// What an undone update keeps of the log. The lines are from real starts, good and
// bad; those with a value in braces were made up.
func TestUndoneUpdateLogLines(t *testing.T) {
	t.Setenv(envDataDir, t.TempDir())
	cli, err := newUpdateCLI(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	// Put together here, so that no scanner takes one for a real secret.
	random := strings.Repeat("q7Xv2LmP", 4)
	values := map[string]string{
		"{code}":    strings.Join([]string{"7KQ4M", "X2WRT", "9HNBC", "P5VDE"}, "-"),
		"{session}": "eyJ" + random + ".eyJ" + random + "." + random,
		"{random}":  random,
		"{plain}":   "planted",
	}
	for _, tc := range []struct{ line, want string }{
		{`time=2026-12-24T09:05:27.807Z level=INFO msg="loaded surveys" count=0 data_dir=/var/lib/trellis`, `time=2026-12-24T09:05:27.807Z level=INFO msg="loaded surveys" count=0 data_dir=/var/lib/trellis`},
		{`time=2026-12-24T09:05:27.807Z level=INFO msg="trellisd listening" addr=127.0.0.1:8446 scheme=https claimed=false`, `time=2026-12-24T09:05:27.807Z level=INFO msg="trellisd listening" addr=127.0.0.1:8446 scheme=https claimed=false`},
		{`time=2026-12-24T09:05:27.807Z level=WARN msg="no Wi-Fi capture backend on this host; imported surveys only" error="capture: no Wi-Fi interface"`, `time=2026-12-24T09:05:27.807Z level=WARN msg="no Wi-Fi capture backend on this host; imported surveys only" error="capture: no Wi-Fi interface"`},
		{`time=2026-12-24T09:05:27.807Z level=INFO msg="shutting down trellisd" restart=false`, `time=2026-12-24T09:05:27.807Z level=INFO msg="shutting down trellisd" restart=false`},
		{"trellisd: Address 127.0.0.1:8446 is already in use by another process.", "trellisd: Address 127.0.0.1:8446 is already in use by another process."},
		{"Next step: Find the process holding it with `sudo lsof -nP -i :8446` and stop it, or choose another port.", "Next step: Find the process holding it with `sudo lsof -nP -i :8446` and stop it, or choose another port."},
		{"trellisd: Trellis could not start: open survey store /var/lib/trellis: apply survey migrations: failed to initialize: create version table: file is not a database (26).", "trellisd: Trellis could not start: open survey store /var/lib/trellis: apply survey migrations: failed to initialize: create version table: file is not a database (26)."},
		{`time=2026-12-24T09:05:27.807Z level=INFO msg="trellis is not set up; enter the setup code from this file to create the operator account" path=/var/lib/trellis/setup/setup-code`, `time=2026-12-24T09:05:27.807Z level=INFO msg="trellis is not set up; enter the setup code [REDACTED] this file to create the operator account" path=[REDACTED]`},
		{"the code {code} was refused", "the code [REDACTED] was refused"},
		{"open https://localhost:8443/setup#code={code}", "open https://localhost:8443/[REDACTED]"},
		{"session {session} refused", "session [REDACTED] refused"},
		{"Cookie: trellis_session={session}", "Cookie: [REDACTED]"},
		{"Authorization: Bearer {session}", "Authorization: Bearer [REDACTED]"},
		{"redirect to https://login.example.com/authorize?login_hint={plain}", "redirect to https://login.example.com/[REDACTED]"},
		{"sign-in of admin@example.com refused", "sign-in of [REDACTED] refused"},
		// Nothing marks this one as a secret, so it stays. Only an administrator is
		// shown the lines, who can read the service's log as well.
		{"auth failed for {plain}", "auth failed for planted"},
	} {
		line := tc.line
		for name, value := range values {
			line = strings.ReplaceAll(line, name, value)
		}
		if got := strings.Join(update.LogLines(cli.Redact, []byte(line)), "|"); got != tc.want {
			t.Errorf("%q\nbecame %q\nwant   %q", line, got, tc.want)
		}
	}
}
