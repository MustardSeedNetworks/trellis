// SPDX-License-Identifier: BUSL-1.1

//go:build !darwin

package main

import (
	"context"
	"errors"
)

// showAlert is unsupported off macOS: only a macOS application bundle starts
// without a terminal or a service manager to report to.
func showAlert(context.Context, string, string) error {
	return errors.ErrUnsupported
}
