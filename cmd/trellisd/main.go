// SPDX-License-Identifier: BUSL-1.1

// Command trellisd serves Trellis's measured-survey API over Connect/gRPC.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MustardSeedNetworks/foundation/pkg/instance"
	"github.com/MustardSeedNetworks/foundation/pkg/supervise"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

const (
	// defaultAddr binds loopback: the desktop app of ADR-0007, one operator's
	// browser on the same machine. A TRELLIS_ADDR that would put the API on a
	// network is refused by requireBindAllowed until the operator account is
	// set up (#439, the feature #160 gated; ADR-0012).
	defaultAddr         = "127.0.0.1:8446"
	shutdownGracePeriod = 10 * time.Second
	readHeaderTimeout   = 5 * time.Second
	readTimeout         = 30 * time.Second
	// writeTimeout is generous: report generation and heatmap rendering can
	// take a few seconds on large surveys.
	writeTimeout = 120 * time.Second
	idleTimeout  = 60 * time.Second
	// captureReadinessRestarts is how many times a panicking readiness scan is
	// retried. It is a single scan against a driver that may fault once, not a
	// loop, so one retry is the whole of the recovery worth attempting.
	captureReadinessRestarts = 1
	// readinessStopGrace is how long shutdown waits for the readiness scan, and
	// it is deliberately not shutdownGracePeriod. The scan asks the OS for
	// capture permission through a call that ignores its context and takes
	// several seconds on macOS, and it writes nothing durable -- before it was
	// supervised, shutdown abandoned it outright. Waiting the server's grace
	// period on it would add most of that to every stop for nothing.
	readinessStopGrace = time.Second
	// maxUploadBytes bounds a single Connect request message so an oversized
	// AirMapper upload can't exhaust memory. 64 MiB comfortably covers a
	// floor-plan-bearing .amp while capping the blast radius.
	maxUploadBytes = 64 << 20

	envAddr    = "TRELLIS_ADDR"
	envDataDir = "TRELLIS_DATA_DIR"
)

func main() {
	if code, done := handleArgs(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); done {
		os.Exit(code)
	}

	closeLog, err := installLogger()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = closeLog() }()

	if err := run(context.Background()); err != nil {
		reportExit(err, os.Stderr)
		os.Exit(1)
	}
}

// run serves until ctx is cancelled or the process is signalled. The Windows
// service passes a context its Stop request cancels; everything else passes
// context.Background and stops on a signal.
func run(parent context.Context) error {
	dataDir, err := resolveDataDir()
	if err != nil {
		return err
	}

	addr := os.Getenv(envAddr)
	explicitAddr := addr != ""
	if !explicitAddr {
		addr = defaultAddr
	}

	// One daemon per data directory, taken before anything under it is opened.
	// The +1..+9 port fallback means a second trellisd does not collide on the
	// port: it binds a neighbour and opens the same SQLite file and the same
	// config underneath the first one (foundation#46). It is also what keeps
	// `trellisd setup` from claiming the store under a running daemon.
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()

	// The operator account is what lifts the loopback gate. Read it before
	// the survey store, the radio or the listener is opened, so an
	// unclaimed routable bind fails with none of them touched. An unreadable
	// store is fatal, never "unclaimed".
	trust, err := auth.Trust()
	if err != nil {
		return err
	}
	store, err := auth.OpenStore(dataDir, trust)
	if err != nil {
		return err
	}
	claimed, err := auth.Claimed(store)
	if err != nil {
		return err
	}
	if err := requireBindAllowed(addr, claimed); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Capture is linked in rather than run as a helper process (ADR-0006), and
	// the survey engine consumes it directly rather than through an adapter:
	// capture.Scanner and survey.Scanner are deliberately the same shape. A
	// host with no backend still serves imported surveys, so a missing backend
	// is reported and not fatal.
	scanner, scannerErr := newScanner()
	if scannerErr != nil {
		slog.Warn("no Wi-Fi capture backend on this host; imported surveys only", "error", scannerErr)
	}

	manager, err := survey.NewManager(dataDir, scanner, nil, newThroughputMeter(), nil)
	if err != nil {
		return fmt.Errorf("open survey store %s: %w", dataDir, err)
	}
	defer func() { _ = manager.Close() }()
	if err := manager.LoadSurveys(); err != nil {
		return err
	}
	slog.Info("loaded surveys", "count", len(manager.ListSurveys()), "data_dir", dataDir)

	// What this host can measure, said once here from what building the
	// scanner reported, and again by the readiness scan below when it learns
	// something the constructor could not — a permission the OS has not
	// granted, for instance.
	surveyHandler := api.NewSurveyServiceHandler(manager)
	var readiness *supervise.Group
	if scannerErr != nil {
		surveyHandler.SetCaptureCapability(api.CaptureCapability{Reason: scannerErr.Error()})
	} else {
		readiness = superviseCaptureReadiness(ctx, scanner, surveyHandler)
		defer func() {
			stopCtx, cancel := context.WithTimeout(context.Background(), readinessStopGrace)
			defer cancel()
			if err := readiness.Stop(stopCtx); err != nil {
				slog.Debug("readiness scan outlived its stop grace", "error", err)
			}
		}()
	}

	// Every RPC is authenticated and CSRF-checked, loopback included: there
	// is no default credential and no unauthenticated mode (ADR-0012). An
	// unclaimed daemon serves the setup surface and logs where its setup
	// code is. A fault on the auth routes names the log that holds its cause.
	logFile, err := apppaths.LogFile()
	if err != nil {
		return err
	}
	gate, err := auth.NewGate(dataDir, store, trust, logFile)
	if err != nil {
		return err
	}
	defer gate.Close()

	// HTTP/2 is negotiated over TLS by ALPN; HTTP/1.1 stays for connect-web.
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetHTTP2(true)

	ln, err := listen(ctx, listenConfig{addr: addr, explicit: explicitAddr, dataDir: dataDir})
	if err != nil {
		return err
	}
	boundAddr := ln.Addr().String()
	uiHandler, err := api.UIHandler()
	if err != nil {
		return err
	}
	daemonHandler := api.NewDaemonServiceHandler(api.DaemonConfig{
		ListenAddr:  boundAddr,
		DataDir:     dataDir,
		CaptureMode: captureModeName(scannerErr),
		LogFile:     logFile,
	})
	certPath := servedCertPath(dataDir)
	tlsFingerprint, err := servedFingerprint(certPath)
	if err != nil {
		return err
	}
	mux := newMux(muxDeps{
		survey: surveyHandler, daemon: daemonHandler, gate: gate, ui: uiHandler,
		tlsFingerprint: tlsFingerprint, certPath: certPath,
	})

	// Published now rather than at Acquire: the port is not known until the
	// fallback has settled, and a second daemon can only name it once it is.
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
		if err := lock.SetPort(tcp.Port); err != nil {
			return err
		}
	}

	srv := &http.Server{
		Addr:              boundAddr,
		Handler:           mux,
		Protocols:         &protocols,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("trellisd listening", "addr", boundAddr, "scheme", "https", "claimed", claimed)
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	// After Serve has the listener, so the page the browser asks for is served.
	if exe, err := os.Executable(); err == nil {
		if target, ok := bundleLaunchURL(exe, ln.Addr()); ok {
			if err := openBrowser(ctx, target); err != nil {
				slog.Warn("could not open the browser; open the address by hand", "url", target, "error", err)
			}
		}
	}

	select {
	case <-ctx.Done():
		slog.Info("shutting down trellisd")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return stoppedError{err}
		}
		if err := <-serveErr; err != nil {
			return stoppedError{err}
		}
		return nil
	case err := <-serveErr:
		if err != nil {
			return stoppedError{err}
		}
		return nil
	}
}

// resolveDataDir is TRELLIS_DATA_DIR, or the platform's per-user data
// directory. The daemon and `trellisd setup` must agree on it, or setup would
// claim a store the daemon never opens.
func resolveDataDir() (string, error) {
	if dir := os.Getenv(envDataDir); dir != "" {
		return dir, nil
	}
	return apppaths.DataDir()
}
