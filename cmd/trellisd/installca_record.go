// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"
)

// serviceRecord is root's record of the certificate an installer trusted for
// the service, in foundation's root-only record directory
// (%ProgramData%\Trellis\trust on Windows). Per-account records on macOS are
// subdirectories of it.
func serviceRecord() truststore.Record {
	return truststore.Record{Dir: truststore.RecordDir(httpserver.ServiceDirNames{
		Darwin: "Trellis", Linux: "trellis", Windows: "Trellis",
	})}
}

// trustRecorded trusts certPEM, bytes the caller read once, and records them.
// The certificate trusted before under the same record is untrusted first, by
// root's recorded bytes, so an upgrade does not leave the old root behind and
// no file the service or a user can write decides what is removed.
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
	if err := checkTrustable(certPath); err != nil {
		return err
	}
	if err := untrustRecorded(ctx, stdout, record, scratch); err != nil {
		_, _ = fmt.Fprintf(stdout, "The previously trusted certificate was not removed: %v\n", err)
	}
	opts, err := caOptions(certPath)
	if err != nil {
		return err
	}
	if err := truststore.InstallCA(ctx, stdout, opts); err != nil {
		return err
	}
	if err := record.Write(certPEM); err != nil {
		return fmt.Errorf("the certificate is trusted, but root's record of it was not written, so uninstall cannot remove it: %w", err)
	}
	return nil
}

// uninstallRecorded removes the trust record holds and the record itself.
// With nothing recorded there is nothing to remove.
func uninstallRecorded(ctx context.Context, stdout io.Writer, record truststore.Record) error {
	scratch, err := os.MkdirTemp("", "trellis-ca-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	if err := untrustRecorded(ctx, stdout, record, scratch); err != nil {
		return err
	}
	return record.Remove()
}

// untrustRecorded removes the trust for the certificate record holds, if it
// holds one acceptTrellis accepts as Trellis's own: a record that is anything
// else is refused, and nothing is removed on its say-so.
func untrustRecorded(ctx context.Context, stdout io.Writer, record truststore.Record, scratch string) error {
	pemBytes, _, found, err := record.Read(acceptTrellis)
	if err != nil || !found {
		return err
	}
	certPath, err := writeScratchCert(scratch, "previous", pemBytes)
	if err != nil {
		return err
	}
	opts, err := caOptions(certPath)
	if err != nil {
		return err
	}
	return truststore.UninstallCA(ctx, stdout, opts)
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

// acceptTrellis is root's test that a recorded certificate is Trellis's own
// before it removes the trust for it: the daemon's common name, and
// constrained to Trellis's names.
func acceptTrellis(cert *x509.Certificate) error {
	if cn := certOptions().CommonName; cert.Subject.CommonName != cn {
		return fmt.Errorf("the recorded certificate is for %q, not %q", cert.Subject.CommonName, cn)
	}
	return constrained(cert)
}
