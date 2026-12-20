// SPDX-License-Identifier: BUSL-1.1

//go:build windows

// Command trellis-scanhelper scans Wi-Fi for the Trellis service as the user
// signed in at the console (ADR-0015 #7).
//
// Windows grants WLAN scanning to a user's Location consent, which a service
// never holds, so this runs in that user's session, started at sign-in from
// the machine-wide Run key, and connects to the service. It is built for the
// GUI subsystem so no console window opens, and it logs to the user's local
// application data.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/scanhelper"
)

// retry is how long the helper waits before reconnecting to a service that is
// not running or went away.
const retry = 5 * time.Second

// instanceMutex keeps one helper per session: two would replace each other's
// connection every retry.
const instanceMutex = `Local\TrellisScanHelper`

func main() {
	mutex, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(instanceMutex))
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return
	}
	if err != nil {
		os.Exit(1)
	}
	defer func() { _ = windows.CloseHandle(mutex) }()

	closeLog := installLogger()
	defer closeLog()

	slog.Info("trellis scan helper starting", "consent", capture.LocationConsent())
	scanhelper.Run(context.Background(), scanhelper.Dial, scanhelper.VerifyService, scanner{}, retry)
}

// installLogger logs to %LocalAppData%\Trellis\scanhelper.log, started fresh
// at each sign-in, or nowhere when that cannot be opened.
func installLogger() func() {
	dir, err := os.UserCacheDir()
	if err != nil {
		return func() {}
	}
	dir = filepath.Join(dir, "Trellis")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return func() {}
	}
	f, err := os.Create(filepath.Join(dir, "scanhelper.log"))
	if err != nil {
		return func() {}
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(f, nil)))
	return func() { _ = f.Close() }
}

// scanner answers the service with this user's own scans.
type scanner struct{}

func (scanner) Scan(ctx context.Context, adapter string) ([]wifi.ScannedNetwork, error) {
	backend, err := capture.New(adapter)
	if err != nil {
		return nil, err
	}
	return backend.Scan(ctx)
}

func (scanner) Consent() capture.Consent { return capture.LocationConsent() }
