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
	"path/filepath"
	"strconv"

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"
)

const installCAUsage = `Usage: trellisd install-ca [--cert FILE]
       trellisd install-ca --uninstall [--cert FILE]
       trellisd install-ca --print-fingerprint [--cert FILE]

Trusts the HTTPS certificate trellisd generated in this computer's system
trust store, which command-line clients such as curl read. Trusting needs an
administrator (sudo on macOS and Linux, an elevated prompt on Windows).

For a browser, the web UI is simpler: Settings > Daemon > Trust this
certificate (or the link under the sign-in form) downloads the certificate for
the computer you browse from, with no sudo, and works from a remote browser.

Run it first as yourself: it finds the certificate in your Trellis data
directory and prints the exact administrator command, with the certificate's
path, because sudo does not see your data directory. Start Trellis once before
this so the certificate exists.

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
	service := fs.Bool("service", false, "for an installer: trust the service's certificate and keep root's record of it (with --uninstall: remove the recorded trust)")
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
	if *receive {
		dataDir, err := receiveDataDir()
		if err == nil {
			err = receivePair(os.Stdin, dataDir)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
			return exitFailure
		}
		return exitOK
	}
	if *service {
		if *forUser != "" || f.PrintFingerprint {
			_, _ = fmt.Fprintln(stderr, "trellisd install-ca: --service takes only --cert and --uninstall")
			return exitUsage
		}
		if err := trustForService(ctx, stdout, f.Cert, f.Uninstall); err != nil {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
			return exitFailure
		}
		return exitOK
	}
	if *forUser != "" {
		if f.PrintFingerprint || f.Cert != "" {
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

	err := installCACLI.Exec(ctx, stdout, f)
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

// installCACLI runs install-ca's own actions (fingerprint, administrator
// command, install, uninstall). The certificate lives in the operator's data
// directory, which a sudo run would resolve against root's home, so an
// unprivileged run prints the administrator command with its path.
var installCACLI = truststore.CLI{Program: "trellisd", Options: caOptions, AdminCommand: true}

// caOptions is install-ca's policy: trellis's name and port, and the same
// Locator the daemon picks its certificate directory with, so the two cannot
// name different files. An explicit --cert replaces the data directory.
func caOptions(certFile string) (truststore.CAOptions, error) {
	locator := httpserver.Locator{CertFile: certFile}
	if certFile == "" {
		dataDir, err := resolveDataDir()
		if err != nil {
			return truststore.CAOptions{}, err
		}
		locator = certLocator(dataDir)
	}
	_, portText, err := net.SplitHostPort(defaultAddr)
	if err != nil {
		return truststore.CAOptions{}, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return truststore.CAOptions{}, err
	}
	return truststore.CAOptions{
		Product: "trellis", Locator: locator, StartHint: startHint, Port: port,
		// Only exactly the certificate listen generates for this host is ever
		// trusted (foundation's CheckTrustAnchor).
		Cert: certOptions(),
	}, nil
}

// checkTrustable refuses, before anything is recorded or trusted, every
// certificate but exactly the CA listen generates for this host
// (foundation's CheckTrustAnchor; InstallCA applies the same test).
func checkTrustable(certPath string) error {
	raw, err := readFileIn(filepath.Dir(certPath), filepath.Base(certPath))
	if err != nil {
		return fmt.Errorf("read %s: %w", certPath, err)
	}
	block, _ := pem.Decode(raw)
	if block == nil || block.Type != "CERTIFICATE" {
		return fmt.Errorf("%s holds no PEM certificate", certPath)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse %s: %w", certPath, err)
	}
	if err := httpserver.CheckTrustAnchor(cert, certOptions()); err != nil {
		return fmt.Errorf("refusing to trust %s: %w.\nNext step: restart Trellis so it replaces the "+
			"certificate with one limited to this host's names, then run install-ca again", certPath, err)
	}
	return nil
}

// readFileIn reads name from dir without following a path out of it.
func readFileIn(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(name)
}

// trustForService is the installer's recorded trust for the service: the
// certificate's bytes are read once, checked, trusted and recorded, and
// uninstall removes what the record holds, not whatever the service's
// directory holds by then.
func trustForService(ctx context.Context, stdout io.Writer, certFile string, uninstall bool) error {
	if uninstall {
		return uninstallRecorded(ctx, stdout, serviceRecord())
	}
	opts, err := caOptions(certFile)
	if err != nil {
		return err
	}
	loc, err := opts.Locator.Find()
	if err != nil {
		return truststore.PrintFingerprint(io.Discard, opts)
	}
	certPEM, err := readFileIn(filepath.Dir(loc.CertPath), filepath.Base(loc.CertPath))
	if err != nil {
		return err
	}
	return trustRecorded(ctx, stdout, serviceRecord(), certPEM)
}
