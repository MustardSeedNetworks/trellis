// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
	"github.com/MustardSeedNetworks/trellis/internal/scanhelper"
)

// captureBackend is where this process's scans come from. trellisd run in a
// user's own session scans itself. The service cannot, because Windows ties
// scanning to the signed-in user's Location consent, so it starts the scan
// helper's socket and scans through whichever helper the console user runs
// (ADR-0015 #7). connected runs each time a helper connects, so the radio is
// checked again once there is someone to scan with. closeBackend closes the
// socket before the service exits, which deletes scan.sock: Windows Installer
// cannot delete a socket, so only a crash leaves one behind.
func captureBackend(ctx context.Context, connected func()) (host captureadapter.Host, consent func(context.Context) capture.Consent, closeBackend func(), err error) {
	if !apppaths.UnderService() {
		return captureHost(), func(context.Context) capture.Consent { return capture.LocationConsent() }, func() {}, nil
	}
	path, err := scanhelper.SocketPath()
	if err != nil {
		return nil, nil, nil, err
	}
	ln, err := scanhelper.Listen(ctx, path)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("listen for the scan helper on %s: %w", path, err)
	}
	srv := scanhelper.NewServer(scanhelper.VerifyHelper, connected)
	go func() {
		if err := srv.Serve(ctx, ln); err != nil {
			slog.Error("the scan helper socket failed; this service can no longer scan", "error", err)
		}
	}()
	return helperRadios{srv}, srv.Consent, func() { _ = ln.Close() }, nil
}

// helperRadios lists the host's adapters itself, which needs no consent, and
// scans them through the helper.
type helperRadios struct{ srv *scanhelper.Server }

func (helperRadios) Adapters() ([]capture.Adapter, error) { return capture.Adapters() }

func (helperRadios) RequireCapabilities(capture.Mode) error { return nil }

// Open checks the adapter exists here, then scans it through the helper; a
// helper that is not connected yet fails the scan, not the choice.
func (h helperRadios) Open(name string, mode capture.Mode) (survey.Scanner, error) {
	if mode != capture.ModeScan {
		return nil, errors.New("capture: Windows reads adapters in scan mode only")
	}
	if _, err := capture.New(name); err != nil {
		return nil, err
	}
	return helperScanner{srv: h.srv, adapter: name}, nil
}

type helperScanner struct {
	srv     *scanhelper.Server
	adapter string
}

func (s helperScanner) Scan(ctx context.Context) ([]wifi.ScannedNetwork, error) {
	return s.srv.Scan(ctx, s.adapter)
}
