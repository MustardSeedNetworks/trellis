// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package updatepolicy

import "context"

// StartTrigger has nothing to do here: trellisd-update.path starts the update
// when the request file changes, and macOS has no in-place update.
func StartTrigger(context.Context) error { return nil }
