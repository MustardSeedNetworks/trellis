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
	"runtime"
	"strconv"
	"strings"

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
	certFile := fs.String("cert", "", "the certificate to trust; default: the one in your Trellis data directory")
	uninstall := fs.Bool("uninstall", false, "remove the certificate from the trust store")
	fingerprint := fs.Bool("print-fingerprint", false, "print the certificate's SHA-256 fingerprint and change nothing")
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
	if *uninstall && *fingerprint {
		_, _ = fmt.Fprintln(stderr, "trellisd install-ca: give at most one of --uninstall and --print-fingerprint")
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
		if *forUser != "" || *fingerprint {
			_, _ = fmt.Fprintln(stderr, "trellisd install-ca: --service takes only --cert and --uninstall")
			return exitUsage
		}
		if err := trustForService(ctx, stdout, *certFile, *uninstall); err != nil {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
			return exitFailure
		}
		return exitOK
	}
	if *forUser != "" {
		if *fingerprint || *certFile != "" {
			_, _ = fmt.Fprintln(stderr, "trellisd install-ca: --for-user takes no flag but --uninstall")
			return exitUsage
		}
		run := installForUser
		if *uninstall {
			run = uninstallForUser
		}
		if err := run(ctx, stdout, *forUser); err != nil {
			_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
			return exitFailure
		}
		return exitOK
	}

	opts, err := caOptions(*certFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
		return exitFailure
	}

	switch {
	case *fingerprint:
		err = truststore.PrintFingerprint(stdout, opts)
	case needsAdminCommand(runtime.GOOS, os.Geteuid(), *certFile):
		err = printAdminCommand(stdout, opts, *uninstall)
	case *uninstall:
		err = truststore.UninstallCA(ctx, stdout, opts)
	default:
		err = truststore.InstallCA(ctx, stdout, opts)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd install-ca: %v\n", err)
		return exitFailure
	}
	return exitOK
}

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

// needsAdminCommand reports whether this run should print the administrator
// command instead of trusting. On macOS and Linux the certificate lives in the
// operator's own data directory, which a sudo run resolves against root's home;
// so the unprivileged run, which can find it, names it for the privileged one.
// Windows elevates within the operator's own profile and trusts directly.
func needsAdminCommand(goos string, euid int, certFile string) bool {
	return goos != "windows" && euid != 0 && certFile == ""
}

// printAdminCommand finds the certificate as the operator and prints the one
// command an administrator runs to trust (or untrust) exactly that file.
func printAdminCommand(stdout io.Writer, opts truststore.CAOptions, uninstall bool) error {
	// Loading it the way install-ca will (found, one parseable certificate)
	// means a missing or damaged file is reported now, in install-ca's own
	// words, rather than after the operator has reached for sudo.
	if err := truststore.PrintFingerprint(io.Discard, opts); err != nil {
		return err
	}
	loc, err := opts.Locator.Find()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		exe = "trellisd"
	}
	verb := ""
	if uninstall {
		verb = " --uninstall"
	}
	_, err = fmt.Fprintf(stdout, "Trusting a certificate needs an administrator. Run:\n  sudo %s install-ca%s --cert %s\n",
		shellQuote(exe), verb, shellQuote(loc.CertPath))
	return err
}

// shellQuote single-quotes p for a POSIX shell when it holds anything but the
// characters a path normally needs ("Application Support" has a space).
func shellQuote(p string) string {
	plain := func(r rune) bool {
		return r == '/' || r == '.' || r == '-' || r == '_' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
	}
	if strings.IndexFunc(p, func(r rune) bool { return !plain(r) }) < 0 {
		return p
	}
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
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
