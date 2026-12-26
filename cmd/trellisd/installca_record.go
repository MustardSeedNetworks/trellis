// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"context"
	"crypto/x509"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
)

// trustRecorded trusts certPEM, bytes the caller read once, under root's record.
// roots trusts it before it removes the one trusted before, because macOS asks for
// a password when the last trusted certificate goes, and records each until it is
// gone. Only root's record decides what is removed, never a file the service or a
// user can write.
func trustRecorded(ctx context.Context, stdout io.Writer, record truststore.Record, certPEM []byte) error {
	if record.Dir == "" {
		return errors.New("no trust record directory on this platform")
	}
	scratch, err := os.MkdirTemp("", "trellis-ca-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	certPath, err := writeScratchCert(scratch, "trust", certPEM)
	if err != nil {
		return err
	}
	if _, err := checkTrustable(certPath); err != nil {
		return err
	}
	opts, err := caOptions(certPath)
	if err != nil {
		return err
	}
	opts.Record = record
	return truststore.InstallCA(ctx, stdout, opts)
}

// uninstallRecorded removes the trust for every certificate record holds, and the
// record itself. The options name no certificate file: the one in the data
// directory is the operator's, and has no say in what root removes.
func uninstallRecorded(ctx context.Context, stdout io.Writer, record truststore.Record) error {
	return truststore.UninstallCA(ctx, stdout, truststore.CAOptions{
		Product: "trellis", Cert: certOptions(), Record: record,
	})
}

// writeScratchCert puts a certificate in its own subdirectory of root's
// private scratch directory, for truststore to read by path.
func writeScratchCert(scratch, name string, certPEM []byte) (string, error) {
	dir := filepath.Join(scratch, name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	if err := root.WriteFile(httpserver.DefaultCertFileName, certPEM, 0o600); err != nil {
		return "", err
	}
	return filepath.Join(dir, httpserver.DefaultCertFileName), nil
}

// acceptTrellis is root's test that a recorded certificate is Trellis's own: the
// daemon's common name and the shape roots generates. It does not compare names
// with this host's, so a record made under an earlier hostname still counts.
func acceptTrellis(cert *x509.Certificate) error {
	return httpserver.CheckSelfSignedShape(cert, certOptions().CommonName)
}
