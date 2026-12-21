// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"context"

	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// captureBackend is this process's own radios and consent: the macOS app
// holds the Location consent itself, and Linux has none (ADR-0015).
func captureBackend(context.Context, func()) (captureadapter.Host, func(context.Context) capture.Consent, func(), error) {
	return captureHost(), func(context.Context) capture.Consent { return capture.LocationConsent() }, func() {}, nil
}
