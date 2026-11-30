// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"os/exec"
)

// showAlert puts a critical alert in front of the operator. The text goes in
// as arguments, never into the script, so nothing in an error message can be
// read as AppleScript.
func showAlert(ctx context.Context, title, body string) error {
	return exec.CommandContext(ctx, "/usr/bin/osascript",
		"-e", "on run argv",
		"-e", "display alert (item 1 of argv) message (item 2 of argv) as critical",
		"-e", "end run",
		title, body,
	).Run()
}
