// SPDX-License-Identifier: BUSL-1.1

//go:build !e2e

package main

import (
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// hostRadios is the machine's own Wi-Fi adapters. The e2e build tag replaces
// them with scripted ones; see scanner_e2e.go.
type hostRadios struct{}

func captureHost() captureadapter.Host { return hostRadios{} }

func (hostRadios) Adapters() ([]capture.Adapter, error) { return capture.Adapters() }

func (hostRadios) RequireCapabilities(mode capture.Mode) error {
	return capture.RequireCapabilities(mode)
}

// Open returns the adapter as the survey engine's capture backend.
// capture.Scanner and survey.Scanner are deliberately the same shape
// (ADR-0006), so the backend is consumed directly with no adapter in between.
func (hostRadios) Open(name string, mode capture.Mode) (survey.Scanner, error) {
	scanner, err := capture.Open(name, mode)
	if err != nil {
		return nil, err
	}
	return scanner, nil
}
