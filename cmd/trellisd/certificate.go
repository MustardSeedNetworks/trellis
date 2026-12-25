// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
)

// certificatePath is the route the browser downloads trellisd's certificate
// from, to install on the computer it runs on.
const certificatePath = "/certificate"

// certificateHandler is Trust this certificate: the browser downloads the
// certificate trellisd generated for this host, as a macOS configuration
// profile (?format=macos) or a .crt (?format=crt), and the browser's own
// operating system installs it with the person approving there. Nothing runs
// on the daemon's host, so it needs no privilege and works from a remote
// browser.
//
// It is outside the gate like /__version: the certificate is what every TLS
// handshake already sends, and the warning it clears comes before sign-in.
// A certificate trellisd did not generate (TRELLIS_TLS_CERT) is refused:
// it is trusted through the authority that issued it, and making its leaf a
// root would trust the wrong thing.
func certificateHandler(certPath string) http.Handler {
	route := truststore.DownloadRoute{
		Product:  "Trellis",
		CertPath: func() string { return certPath },
		WriteError: func(w http.ResponseWriter, r *http.Request, err error) {
			apierr.Write(w, r, slog.Default(), err)
		},
		LogHint: "Check the trellisd log for the line with this request ID.",
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := route
		route.Options = certOptions()
		// Read on every request, like the certificate itself. One that cannot be
		// read is reported by the download.
		if cert, err := truststore.ValidateCertFile(certPath); err == nil {
			route.Options = trustOptions(cert)
			if namesEarlierHost(cert) {
				route.WriteError = writeEarlierHost
			}
		}
		truststore.DownloadHandler(route).ServeHTTP(w, r)
	})
}

// writeEarlierHost is certificateHandler's refusal of a certificate that names
// an earlier host name: Trellis did generate it, and a restart keeps it.
func writeEarlierHost(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, httpserver.ErrNotTrustable) {
		err = apierr.Wrap(err, apierr.Precondition,
			"Trellis's certificate names another host name than this computer has now, so it cannot be newly trusted.",
			"On the computer Trellis runs on, "+replaceCertificate()+".")
	}
	apierr.Write(w, r, slog.Default(), err)
}
