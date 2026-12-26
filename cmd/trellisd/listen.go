// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/runas"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

// An operator with a real certificate names it; otherwise the daemon generates
// a self-signed one, as Seed, Stem and NIAC do.
const (
	envTLSCert = "TRELLIS_TLS_CERT"
	envTLSKey  = "TRELLIS_TLS_KEY"
)

// certDirName is where a generated self-signed pair lives under the data
// directory. The file names inside it come from roots.
const certDirName = "certs"

// certLocator is where the daemon's certificate lives: always "certs" under
// the data directory, named explicitly so roots never falls back to the
// working directory, which a Finder launch sets to "/" and a Windows service to
// System32. The Windows service's data directory is already
// %ProgramData%\Trellis\data, so the same rule covers it.
func certLocator(dataDir string) httpserver.Locator {
	return httpserver.Locator{Dir: filepath.Join(cleanPath(dataDir), certDirName)}
}

// listenConfig is what the daemon knows about its listener before it opens it.
type listenConfig struct {
	// addr is the address to bind, and explicit marks it as operator-supplied
	// via TRELLIS_ADDR rather than the built-in default.
	addr     string
	explicit bool

	dataDir string
}

// listen opens the daemon's TLS listener: roots' shared listener, with
// the self-signed default and the same-port plaintext 308 for an operator who
// types the address without a scheme.
//
// Loopback is TLS too. Every request needs a session now, and the session
// cookies are Secure, which WebKit withholds from http://127.0.0.1, so a
// plain-HTTP loopback daemon could never keep a Safari user signed in.
func listen(ctx context.Context, cfg listenConfig) (*httpserver.Listener, error) {
	logger := slog.Default()

	certFile, keyFile := cleanPath(os.Getenv(envTLSCert)), cleanPath(os.Getenv(envTLSKey))
	if (certFile == "") != (keyFile == "") {
		return nil, apierr.New(apierr.ConfigInvalid,
			fmt.Sprintf("%s and %s must be set together.", envTLSCert, envTLSKey),
			"Set both to a matching certificate and key, or unset both to use a generated certificate.")
	}
	// Checked here, where the variables are known, so a pair that does not
	// match is reported as the operator's two files rather than as a listener
	// that failed to start.
	if certFile != "" {
		if _, err := tls.LoadX509KeyPair(certFile, keyFile); err != nil {
			return nil, apierr.Wrap(err, apierr.ConfigInvalid,
				fmt.Sprintf("The TLS certificate %s and key %s cannot be used together: %v.", certFile, keyFile, err),
				fmt.Sprintf("Point %s and %s at a PEM certificate and its own private key, or unset both to use a generated certificate.", envTLSCert, envTLSKey))
		}
	}

	before := generatedAnchor(cfg.dataDir)
	ln, err := httpserver.Listen(ctx, httpserver.Config{
		Addr:     cfg.addr,
		Explicit: cfg.explicit,
		// MinVersion is left at roots' default of TLS 1.3, which is what
		// seed, stem and niac already serve. trellis asked for 1.2 alone, and
		// keeping the fleet's floor in one place is the point of the shared
		// listener; roots refuses anything below 1.2 at start.
		CertFile: certFile,
		KeyFile:  keyFile,
		CertDir:  certLocator(cfg.dataDir).Resolve().Dir,
		Cert:     certOptionsFor(cfg.addr),
		Logger:   logger,
		// The directory of update.CLI.DataDir, which the updater marks.
		BeforeServing: updatepolicy.Product().Answering(cfg.dataDir),
	})
	if err != nil {
		return nil, bindError(err, cfg)
	}
	if certFile == "" && before != "" && before != ln.Fingerprint() {
		logger.Warn("Trellis replaced its certificate (reason above), so browsers warn until the new one is trusted",
			"next_step", "run `trellisd install-ca` on this computer; on others, use Trust this certificate in the web UI")
	}
	return ln, nil
}

// generatedAnchor is the fingerprint a person trusts for the pair already in
// the data directory, or "" when there is none to compare with.
func generatedAnchor(dataDir string) string {
	cert, err := truststore.ValidateCertFile(certLocator(dataDir).Resolve().CertPath)
	if err != nil {
		return ""
	}
	return truststore.Fingerprint(cert)
}

// bindError names the port an operator has to free. An explicit address that
// is taken is a *net.OpError the classifier reads; the default address walks
// ten ports first, and roots reports that walk running out in words only.
func bindError(err error, cfg listenConfig) error {
	if e := classify.Cause(err); e != nil {
		return e
	}
	if !cfg.explicit && strings.Contains(err.Error(), "every port is in use") {
		_, port, _ := net.SplitHostPort(cfg.addr)
		return apierr.Wrap(err, apierr.AddressConflict,
			fmt.Sprintf("Port %s and the %d ports after it are all in use, so Trellis has nowhere to listen.", port, httpserver.MaxPortOffset),
			fmt.Sprintf("Quit the program holding port %s, or set %s to a free address such as 127.0.0.1:18446.", port, envAddr))
	}
	return err
}

// certOptions is certOptionsFor the daemon TRELLIS_ADDR describes, for the verbs
// and routes that judge its certificate.
func certOptions() httpserver.CertOptions { return certOptionsFor(os.Getenv(envAddr)) }

// certOptionsFor describes the certificate a daemon bound to addr needs. A pair
// that covers less is replaced on the daemon's next start, which leaves a
// trusted certificate it no longer serves; one that covers more is kept.
//
// certOptions reads TRELLIS_ADDR from its own environment, so install-ca run for a
// daemon bound to a specific address needs the same TRELLIS_ADDR, or it
// refuses the daemon's certificate as naming an address this host never asked
// for.
func certOptionsFor(addr string) httpserver.CertOptions {
	return httpserver.CertOptions{
		CommonName: "trellisd",
		// The surveyor reaches the daemon by whatever address their tablet
		// can route to. When TRELLIS_ADDR names one, the certificate covers
		// it and the host's name, alongside the loopback SANs roots always
		// adds, and is expected to be trusted out of band.
		DNSNames:    certDNSNames(addr),
		IPAddresses: certIPAddresses(addr),
	}
}

// hostCertOptions is certOptions with this host's name, wherever trellisd listens
// now. A certificate made while it answered other computers still covers
// "localhost", so it stays in use when trellisd goes back to loopback.
func hostCertOptions() httpserver.CertOptions {
	opts := certOptions()
	opts.DNSNames = hostNames()
	return opts
}

// trustOptions is which of the two forms Trellis generates cert is checked
// against before it is trusted. Any other certificate gets certOptions, which
// refuses it.
func trustOptions(cert *x509.Certificate) httpserver.CertOptions {
	if host := hostCertOptions(); httpserver.CheckTrustAnchor(cert, host) == nil {
		return host
	}
	return certOptions()
}

// namesEarlierHost reports whether cert is one Trellis generates in everything
// but the host name: this computer's name has changed since, or it never was
// this computer's. Trellis cannot tell which, so it is never newly trusted. For
// a loopback bind a restart does not replace it either.
func namesEarlierHost(cert *x509.Certificate) bool {
	if httpserver.CheckTrustAnchor(cert, trustOptions(cert)) == nil {
		return false
	}
	opts := certOptions()
	opts.DNSNames = cert.PermittedDNSDomains
	return len(opts.DNSNames) == 2 && slices.Contains(opts.DNSNames, "localhost") &&
		httpserver.CheckTrustAnchor(cert, opts) == nil
}

// certIPAddresses is the address the certificate must cover beyond loopback:
// the one trellisd binds, when that is a single routable address. A wildcard
// bind (0.0.0.0, ::) answers on every address the host has, none of which is
// knowable here, and loopback is already covered.
func certIPAddresses(addr string) []net.IP {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() {
		return nil
	}
	return []net.IP{ip}
}

// certDNSNames returns the names the certificate must cover for a daemon bound
// to addr: "localhost", and this host's name only when other computers can
// reach the daemon by it. A Mac's host name changes with the network, and each
// change would replace a certificate that nobody reaches by that name.
func certDNSNames(addr string) []string {
	if !reachable(addr) {
		return []string{"localhost"}
	}
	return hostNames()
}

// reachable reports whether a daemon bound to addr answers other computers.
// Empty is the default address, which is loopback.
func reachable(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host == "localhost" {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}

// hostNames is "localhost" and this host's name, if it has one.
func hostNames() []string {
	names := []string{"localhost"}
	if host, err := os.Hostname(); err == nil && host != "" && host != "localhost" {
		names = append(names, host)
	}
	return names
}

// cleanPath normalises an operator-supplied path, leaving "" as "".
func cleanPath(p string) string {
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

// servedCertPath is the file of the certificate listen serves: the operator's
// TRELLIS_TLS_CERT, or the one it generated under the data directory.
func servedCertPath(dataDir string) string {
	if path := cleanPath(os.Getenv(envTLSCert)); path != "" {
		return path
	}
	return certLocator(dataDir).Resolve().CertPath
}

// maxCertBytes is more than a certificate with its chain takes.
const maxCertBytes = 1 << 20

// servedPin is the fingerprint of the certificate listen serves. The update verb
// asks for it as root, and the file may be in the service's own directory.
func servedPin(dataDir string) func() (string, error) {
	return func() (string, error) {
		cert, err := runas.ReadFile(servedCertPath(dataDir), maxCertBytes)
		if err != nil {
			return "", err
		}
		return httpserver.FingerprintPEM(cert)
	}
}
