// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strconv"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
)

const installCAUsage = `Usage: trellisd install-ca [--cert FILE]
       trellisd install-ca --uninstall [--cert FILE]
       trellisd install-ca --print-fingerprint [--cert FILE]
       trellisd install-ca --new-certificate

Trusts the HTTPS certificate trellisd generated in this computer's system
trust store, which command-line clients such as curl read. Trusting needs an
administrator.

For a browser, the web UI is simpler: Settings > Daemon > Trust this
certificate (or the link under the sign-in form) downloads the certificate for
the computer you browse from. It needs no administrator and works from a remote
browser.

Run it first as yourself: it finds the certificate in your Trellis data
directory and prints the exact administrator command, with the certificate's
path, because an administrator's run does not see your data directory. Start
Trellis once before this so the certificate exists.

If TRELLIS_TLS_CERT and TRELLIS_TLS_KEY name a certificate of your own, Trellis
serves that one: --print-fingerprint prints its fingerprint, and install-ca trusts
nothing.
Trellis generates two certificates: the one it serves, and the authority that
signed it. install-ca trusts the authority, which can only vouch for this
host's own names, and its private key was discarded once it had signed.

To replace both, for example when the service's private key may have been copied,
use --new-certificate. It deletes the certificate, and nothing else changes until
you restart Trellis: the restart makes a new key, certificate and authority. The
old authority stays trusted where it was, and whoever has the old key can still
pose as this host there. So, after the restart:
  - on this host, run install-ca again, which trusts the new authority; on Linux
    and Windows it also removes the old one, on macOS you remove that by hand
  - on every other computer that trusted the old one, remove it from the trust
    store, then trust the new one

Flags:
`

// startHint is how an operator gets trellisd to generate its certificate.
const startHint = "Trellis (open Trellis.app, or run trellisd)"

// installCACommand runs `trellisd install-ca` and returns the exit code.
func installCACommand(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trellisd install-ca", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var f truststore.Flags
	f.Register(fs)
	forUser := fs.String("for-user", "", "for an installer running as root: generate the certificate, trust it, and install it for this user")
	receive := fs.Bool("receive-pair", false, "internal to --for-user: store the pair read on stdin in your data directory")
	served := fs.Bool("print-served", false, "internal to --for-user: print the certificates in your data directory")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), installCAUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(stdout)
			fs.Usage()
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd install-ca: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	if *receive || *served {
		dataDir, err := receiveDataDir()
		switch {
		case err != nil:
		case *receive:
			err = receivePair(os.Stdin, dataDir)
		default:
			err = printServed(stdout, stderr, dataDir)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
			return exitFailure
		}
		return exitOK
	}
	if *forUser != "" {
		if f.PrintFingerprint || f.NewCertificate || f.Cert != "" {
			_, _ = fmt.Fprintln(stderr, "trellisd install-ca: --for-user takes no flag but --uninstall")
			return exitUsage
		}
		run := installForUser
		if f.Uninstall {
			run = uninstallForUser
		}
		if err := run(ctx, stdout, *forUser); err != nil {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
			return exitFailure
		}
		return exitOK
	}

	if served, _ := operatorPair(); served != "" && f.Cert == "" && !f.Uninstall {
		if !f.PrintFingerprint {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", notOurCertificate(served))
			return exitFailure
		}
		f.Cert = served
	}
	err := adviseOnEarlierHost(installCACLI.Exec(ctx, stdout, f), f.Cert)
	switch {
	case errors.Is(err, truststore.ErrUsage):
		_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
		return exitUsage
	case err != nil:
		_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// notOurCertificate refuses to trust or replace the certificate that Trellis generates
// while it serves the operator's own.
func notOurCertificate(served string) error {
	return &truststore.Error{
		What: "nothing was changed",
		Why: "Trellis serves " + served + ", which you supplied (" + envTLSCert + "), and install-ca trusts and " +
			"replaces only the certificate that Trellis generates",
		Next: "trust the authority that issued yours; to use Trellis's own certificate instead, unset " +
			envTLSCert + " and " + envTLSKey + " for the service",
	}
}

// replaceCertificate is how to replace a certificate that names an earlier host
// name, which a restart alone keeps (namesEarlierHost).
func replaceCertificate() string {
	how := "run `sudo trellisd install-ca --new-certificate`"
	switch runtime.GOOS {
	case "darwin":
		// The certificate is in the operator's own data directory.
		how = "run `trellisd install-ca --new-certificate` without sudo"
	case "windows":
		how = "run `trellisd install-ca --new-certificate` as administrator"
	}
	return how + ", restart Trellis, then trust the new certificate"
}

// adviseOnEarlierHost replaces roots' next step, a restart, in install-ca's
// refusal of a certificate that names an earlier host name.
func adviseOnEarlierHost(err error, certFile string) error {
	var refusal *truststore.Error
	if !errors.As(err, &refusal) || !errors.Is(refusal.Err, httpserver.ErrNotTrustable) {
		return err
	}
	opts, optsErr := caOptions(certFile)
	if optsErr != nil {
		return err
	}
	if cert := locatedCert(opts.Locator); cert == nil || !namesEarlierHost(cert) {
		return err
	}
	advised := *refusal
	advised.Next = replaceCertificate()
	return &advised
}

// installCACLI runs install-ca's own actions (fingerprint, administrator
// command, install, uninstall). The certificate lives in the operator's data
// directory, which a sudo run would resolve against root's home, so an
// unprivileged run prints the administrator command with its path.
var installCACLI = truststore.CLI{Program: "trellisd", Options: cliOptions, AdminCommand: true}

// serviceRecord is root's record of the certificate an installer trusted for
// the service, in roots' root-only record directory. Per-account records
// on macOS are subdirectories of it.
func serviceRecord() truststore.Record {
	return truststore.Record{Dir: truststore.RecordDir(httpserver.ServiceDirNames{
		Darwin: "Trellis", Linux: "trellis", Windows: "Trellis",
	})}
}

// cliOptions is caOptions with root's record on Linux and Windows, where one
// service runs per computer: an uninstall then takes out every certificate
// Trellis had trusted, even one the service has since replaced. macOS records
// per account (userRecord).
func cliOptions(certFile string) (truststore.CAOptions, error) {
	opts, err := caOptions(certFile)
	if err == nil && runtime.GOOS != "darwin" {
		opts.Record = serviceRecord()
	}
	return opts, err
}

// serviceAccount is the account the Linux package runs the service as
// (deploy/linux/preinstall.sh); it owns the data directory there.
const serviceAccount = "trellis"

// caOptions is install-ca's policy: trellis's name and port, and the
// certificate directory the daemon uses, so the two cannot name different
// files. It is a candidate rather than an explicit directory because trusting
// the certificate makes it a root: roots then accepts it only if root, this
// user or the service account owns it and nobody else can write to it. An
// explicit --cert replaces it. A data directory that cannot be used is an error
// once the certificate is needed: an uninstall ends the recorded trust without it.
func caOptions(certFile string) (truststore.CAOptions, error) {
	_, portText, err := net.SplitHostPort(defaultAddr)
	if err != nil {
		return truststore.CAOptions{}, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return truststore.CAOptions{}, err
	}
	opts := truststore.CAOptions{
		Product: "trellis", Locator: httpserver.Locator{CertFile: certFile}, StartHint: startHint, Port: port,
		// Only exactly the certificate listen generates for this host is ever
		// trusted (roots' CheckTrustAnchor).
		Cert: certOptions(),
	}
	if certFile == "" {
		opts.Locator, opts.Source = serviceCertificate(resolveDataDir())
	}
	if opts.Source == nil {
		if cert := locatedCert(opts.Locator); cert != nil {
			opts.Cert = trustOptions(cert)
		}
	}
	return opts, nil
}

// serviceCertificate is where roots looks for the certificate in dataDir, or, if
// that cannot be used, the source that says why once the certificate is needed.
func serviceCertificate(dataDir string, err error) (httpserver.Locator, func() (string, []byte, error)) {
	if err != nil {
		return httpserver.Locator{}, func() (string, []byte, error) {
			return "", nil, &truststore.Error{What: "cannot look for the certificate", Why: err.Error(), Err: err}
		}
	}
	return httpserver.Locator{Candidates: []string{certLocator(dataDir).Resolve().Dir}, ServiceAccount: serviceAccount}, nil
}

// locatedCert is the certificate install-ca will act on, read as roots reads
// it: the bytes the Locator judged, or the file the operator named. It only
// decides which names are asked for; roots judges the certificate itself. nil
// when there is none yet.
func locatedCert(locator httpserver.Locator) *x509.Certificate {
	loc, err := locator.Find()
	if err != nil {
		return nil
	}
	if loc.Cert == nil {
		cert, err := truststore.ValidateCertFile(loc.CertPath)
		if err != nil {
			return nil
		}
		return cert
	}
	chain, err := parseChain(loc.Cert)
	if err != nil {
		return nil
	}
	return httpserver.Anchor(chain)
}

// parseChain reads a certificate file Trellis generated: the server certificate
// and the authority that signed it, or one that is its own authority.
func parseChain(data []byte) ([]*x509.Certificate, error) {
	var chain []*x509.Certificate
	for len(chain) < 2 && len(data) > 0 {
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" {
			break
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		chain, data = append(chain, cert), rest
	}
	if len(chain) == 0 || len(data) > 0 {
		return nil, errors.New("it is not a certificate and its authority")
	}
	return chain, nil
}

// checkTrustable returns the certificate in certPath that installing trusts:
// the authority that signed the one Trellis serves. It refuses, before
// anything is recorded or trusted, every authority but exactly the one listen
// generates for this host (roots' CheckTrustAnchor; InstallCA applies the same
// test).
func checkTrustable(certPath string) (*x509.Certificate, error) {
	cert, err := truststore.ValidateCertFile(certPath)
	if err != nil {
		return nil, err
	}
	if err := httpserver.CheckTrustAnchor(cert, trustOptions(cert)); err != nil {
		return nil, fmt.Errorf("refusing to trust %s: %w.\nNext step: restart Trellis so it replaces the "+
			"certificate with one limited to this host's names, then run install-ca again", certPath, err)
	}
	return cert, nil
}
