// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/apierr/classify"
	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
)

// An operator with a real certificate names it; otherwise the daemon generates
// a self-signed one, as Seed, Stem and NIAC do.
const (
	envTLSCert = "TRELLIS_TLS_CERT"
	envTLSKey  = "TRELLIS_TLS_KEY"
)

// certDirName is where a generated self-signed pair lives under the data
// directory. The file names inside it come from foundation.
const certDirName = "certs"

// certLocator is where the daemon's certificate lives: always "certs" under
// the data directory, named explicitly so foundation never falls back to the
// working directory, which a Finder launch sets to "/" and a Windows service to
// System32. The Windows service's data directory is already
// %ProgramData%\Trellis\data, so the same rule covers it. trellis has no
// install-ca yet; one would read this Locator with Find, so the daemon and the
// CLI could not name different files.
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

// listen opens the daemon's TLS listener: foundation's shared listener, with
// the self-signed default and the same-port plaintext 308 for an operator who
// types the address without a scheme.
//
// Loopback is TLS too. Every request needs a session now, and the session
// cookies are Secure, which WebKit withholds from http://127.0.0.1, so a
// plain-HTTP loopback daemon could never keep a Safari user signed in.
func listen(ctx context.Context, cfg listenConfig) (net.Listener, error) {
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

	ln, err := httpserver.Listen(ctx, httpserver.Config{
		Addr:     cfg.addr,
		Explicit: cfg.explicit,
		// MinVersion is left at foundation's default of TLS 1.3, which is what
		// seed, stem and niac already serve. trellis asked for 1.2 alone, and
		// keeping the fleet's floor in one place is the point of the shared
		// listener; foundation refuses anything below 1.2 at start.
		CertFile: certFile,
		KeyFile:  keyFile,
		CertDir:  certLocator(cfg.dataDir).Resolve().Dir,
		Cert:     certOptions(),
		Logger:   logger,
	})
	if err != nil {
		return nil, bindError(err, cfg)
	}
	return ln, nil
}

// bindError names the port an operator has to free. An explicit address that
// is taken is a *net.OpError the classifier reads; the default address walks
// ten ports first, and foundation reports that walk running out in words only.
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

// certOptions describes the certificate trellisd generates. listen and
// install-ca --for-user share it: a pair generated with anything else would be
// replaced on the daemon's next start, leaving a trusted certificate it no
// longer serves.
//
// Both read TRELLIS_ADDR from their own environment, so install-ca run for a
// daemon bound to a specific address needs the same TRELLIS_ADDR, or it
// refuses the daemon's certificate as naming an address this host never asked
// for.
func certOptions() httpserver.CertOptions {
	return httpserver.CertOptions{
		CommonName: "trellisd",
		// The surveyor reaches the daemon by whatever address their tablet
		// can route to. When TRELLIS_ADDR names one, the certificate covers
		// it; otherwise it names the host alongside the loopback SANs
		// foundation always adds, and is expected to be trusted out of band.
		DNSNames:    certDNSNames(),
		IPAddresses: certIPAddresses(os.Getenv(envAddr)),
	}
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

// certDNSNames returns the names the generated certificate must cover. A host
// with no resolvable name yields just "localhost" rather than an empty SAN,
// which no certificate can be verified against.
func certDNSNames() []string {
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

// servedFingerprint is the SHA-256 fingerprint of the certificate at path,
// the one listen serves. /__version reports it, and install-ca prints the same
// digest, so an operator can check that the certificate they trusted is the
// one the daemon serves.
func servedFingerprint(path string) (string, error) {
	fp, err := httpserver.FingerprintFile(path)
	if err != nil {
		return "", fmt.Errorf("fingerprint the served certificate %s: %w", path, err)
	}
	return fp, nil
}
