// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"io"
)

// installForUser has no Windows form: the Windows installer runs the service,
// which writes its own certificate, and trusts that file with --cert.
func installForUser(context.Context, io.Writer, string) error {
	return errors.New("--for-user is not used on Windows; run `trellisd install-ca` from an elevated prompt")
}
