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
// the service, in foundation's root-only record directory. Per-account records
// on macOS are subdirectories of it.
//
// On Windows it is %ProgramData%\Mustard Seed Networks\Trellis\trust, not
// under %ProgramData%\Trellis: that directory grants the service account
// Modify, and securedir rightly refuses a record whose parent the service
// could rename.
func serviceRecord() truststore.Record {
	return truststore.Record{Dir: truststore.RecordDir(httpserver.ServiceDirNames{
		Darwin: "Trellis", Linux: "trellis", Windows: `Mustard Seed Networks\Trellis`,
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
	// Fail closed: a previous trust that cannot be removed, or a record that
	// is not Trellis's own, stops the install with the old record kept, so
	// no root is ever left trusted without a record to remove it by.
	if err := untrustRecorded(ctx, stdout, record, scratch); err != nil {
		return fmt.Errorf("the certificate trusted by an earlier install was not removed, so nothing was changed: %w\n"+
			"Next step: remove the trellisd certificate from the trust store by hand, delete %s, then run the install again",
			err, record.Dir)
	}
	// Recorded before it is trusted: a record of a certificate that never got
	// trusted costs an uninstall nothing, a trust with no record is a root
	// nothing will ever remove.
	if err := record.Write(certPEM); err != nil {
		return fmt.Errorf("root's record of the certificate could not be written, so it was not trusted: %w", err)
	}
	opts, err := caOptions(certPath)
	if err != nil {
		return err
	}
	return truststore.InstallCA(ctx, stdout, opts)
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
// before it removes the trust for it: the daemon's common name and the shape
// foundation generates. It does not compare names with this host's, so a
// record made under an earlier hostname is still removed.
func acceptTrellis(cert *x509.Certificate) error {
	return httpserver.CheckSelfSignedShape(cert, certOptions().CommonName)
}
