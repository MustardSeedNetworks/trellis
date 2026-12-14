// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"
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
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := truststore.NewDownload(certPath, certOptions(), r.URL.Query().Get("format"), "Trellis")
		if err != nil {
			apierr.Write(w, r, slog.Default(), certificateError(err))
			return
		}
		d.Write(w)
	})
}

func certificateError(err error) error {
	switch {
	case errors.Is(err, truststore.ErrDownloadFormat):
		return apierr.Wrap(err, apierr.InvalidInput, "Choose which download you want.",
			"Ask for format=macos (a profile for macOS) or format=crt (a certificate for Windows and Linux).").
			WithField("format")
	case errors.Is(err, httpserver.ErrNotTrustable):
		return apierr.Wrap(err, apierr.Precondition,
			"This Trellis serves a certificate it did not generate, so there is nothing for this download to trust.",
			"Trust the authority that issued that certificate instead; your browser already does if it is a public one.")
	}
	return apierr.Wrap(err, apierr.Internal, "Trellis could not read the certificate it serves.",
		"Check the trellisd log for the line with this request ID.")
}
