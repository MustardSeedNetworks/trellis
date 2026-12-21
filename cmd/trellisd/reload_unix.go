// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
)

// notifyHangup takes SIGHUP away from its default action, which ends the
// process. run calls it first, so `systemctl reload trellisd` during startup
// is held for the listener rather than stopping a daemon systemd would not
// restart (it counts SIGHUP as a clean exit). stop releases the signal.
func notifyHangup() (hangups <-chan os.Signal, stop func()) {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	return hup, func() { signal.Stop(hup) }
}

// reloadOnHangup re-reads the TLS certificate on each SIGHUP, so a renewer
// can swap it without a restart. The listener also notices the files changing
// on its own poll; the signal makes it happen now. A pair that does not load
// is logged by the listener and the old one keeps serving.
func reloadOnHangup(ctx context.Context, hangups <-chan os.Signal, ln *httpserver.Listener) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-hangups:
				if err := ln.Reload(); err == nil {
					slog.Info("reloaded the TLS certificate", "fingerprint", ln.Fingerprint())
				}
			}
		}
	}()
}
