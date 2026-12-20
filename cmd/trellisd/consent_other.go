// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"context"

	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

// locationConsent is read in this process: the macOS app holds the consent
// itself, and Linux has none.
func locationConsent(context.Context) capture.Consent { return capture.LocationConsent() }
