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

Lets your browser open Trellis without a security warning: trusts the HTTPS
certificate trellisd generated in this computer's trust store. Trusting needs
an administrator (sudo on macOS and Linux, an elevated prompt on Windows).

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
		err = installChecked(ctx, stdout, opts)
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
	return truststore.CAOptions{Product: "trellis", Locator: locator, StartHint: startHint, Port: port}, nil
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

// installChecked trusts the certificate opts locates, once checkTrustable
// has accepted it.
func installChecked(ctx context.Context, stdout io.Writer, opts truststore.CAOptions) error {
	loc, err := opts.Locator.Find()
	if err != nil {
		// install-ca's own not-found wording.
		return truststore.InstallCA(ctx, stdout, opts)
	}
	if err := checkTrustable(loc.CertPath); err != nil {
		return err
	}
	return truststore.InstallCA(ctx, stdout, opts)
}

// checkTrustable refuses a certificate whose key could vouch for names other
// than its own once it is a trusted root: a CA without critical name
// constraints and a zero path length (what foundation generated before
// v0.29.2, foundation#308). A leaf, or a constrained CA, is accepted.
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
	if err := constrained(cert); err != nil {
		return fmt.Errorf("refusing to trust %s: %w.\nNext step: restart Trellis so it replaces the "+
			"certificate with a constrained one, then run install-ca again", certPath, err)
	}
	return nil
}

// errUnconstrained is a CA whose key, once trusted, could vouch for any site.
var errUnconstrained = errors.New("it is a certificate authority without name constraints, " +
	"so once trusted its key could vouch for any site")

// constrained accepts a leaf, which vouches for nothing else, and a CA limited
// by critical name constraints and a zero path length to Trellis's own names:
// this host's names and loopback, what foundation generates since v0.29.2. A
// CA constrained to someone else's names is refused too, so a certificate the
// service account or a user wrote cannot get a root for another site trusted.
func constrained(cert *x509.Certificate) error {
	if !cert.IsCA && cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil
	}
	if !cert.PermittedDNSDomainsCritical || !cert.MaxPathLenZero || len(cert.PermittedDNSDomains) == 0 {
		return errUnconstrained
	}
	own := map[string]bool{}
	for _, name := range certDNSNames() {
		own[strings.ToLower(name)] = true
	}
	for _, name := range cert.PermittedDNSDomains {
		if !own[strings.ToLower(name)] {
			return fmt.Errorf("it is a certificate authority for %q, which is not one of this host's names", name)
		}
	}
	for _, ipNet := range cert.PermittedIPRanges {
		if ones, bits := ipNet.Mask.Size(); !ipNet.IP.IsLoopback() || ones != bits {
			return fmt.Errorf("it is a certificate authority for %s, which is not a loopback address", ipNet)
		}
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
