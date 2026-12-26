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
	return errors.New("--for-user is not used on Windows; run `trellisd install-ca` in a terminal opened as administrator")
}

// receivePair has no Windows form, for the same reason.
func receivePair(io.Reader, string) error {
	return errors.New("--receive-pair is not used on Windows")
}

func printServed(io.Writer, io.Writer, string) error {
	return errors.New("--print-served is not used on Windows")
}

func receiveDataDir() (string, error) {
	return "", errors.New("--receive-pair is not used on Windows")
}

func uninstallForUser(context.Context, io.Writer, string) error {
	return errors.New("--for-user is not used on Windows; run `trellisd install-ca --uninstall` in a terminal opened as administrator")
}
