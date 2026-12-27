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
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/fleet"
	"github.com/MustardSeedNetworks/roots/pkg/hostservice"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/reexec"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/roots/pkg/winservice"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
	"github.com/MustardSeedNetworks/trellis/internal/macapp"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
	"github.com/MustardSeedNetworks/trellis/internal/version"
)

const (
	// defaultAddr binds loopback: the desktop app of ADR-0007, one operator's
	// browser on the same machine. A TRELLIS_ADDR that would put the API on a
	// network is refused by requireBindAllowed until the operator account is
	// set up (#439, the feature #160 gated; ADR-0012).
	defaultAddr = "127.0.0.1:8446"
	// defaultPort is defaultAddr's port, the one the first-run link names.
	defaultPort         uint16 = 8446
	shutdownGracePeriod        = 10 * time.Second
	readHeaderTimeout          = 5 * time.Second
	readTimeout                = 30 * time.Second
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
	// envPublicOrigin is the HTTPS origin operators browse to when it is not
	// https://localhost on the bound port, for passkeys (a reverse proxy's
	// name, say). Passkeys work on that one origin only.
	envPublicOrigin = "TRELLIS_PUBLIC_ORIGIN"
	// envRestarted marks a process image that a restart the operator asked
	// for started (reexec keeps the environment), so a bundle launch does not
	// open a second browser tab on the page the operator already has.
	envRestarted = "TRELLIS_RESTARTED"
)

func main() {
	// An administrator's command works on files the Windows service opens, and
	// the service refuses one that belongs to their own account.
	if err := securedir.OwnFilesAsAdministrators(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := followService(os.Args[1:], winservice.InstalledEnvironment, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "trellisd: %v\n", err)
		os.Exit(exitFailure)
	}
	if code, done := handleArgs(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); done {
		os.Exit(code)
	}

	closeLog, err := installLogger()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = closeLog() }()

	if err := serveMain(context.Background()); err != nil {
		reportExit(err, os.Stderr)
		os.Exit(exitCode(err))
	}
}

// exitNeedsOperator is sysexits' EX_CONFIG: starting again would end the same way
// until something else has happened. trellisd.service does not restart after it.
const exitNeedsOperator = 78

// exitCode is what a failed daemon exits with. Data that an update left half
// replaced is refused until the update is finished, which starts the service,
// surveys a later Trellis has changed until that version is back or they are
// restored, and a data directory of the service's own until someone removes that
// setting.
func exitCode(err error) int {
	_, newer := errors.AsType[*survey.NewerError](err)
	if newer || errors.Is(err, update.ErrStateMixed) || errors.Is(err, hostservice.ErrMovedData) {
		return exitNeedsOperator
	}
	return exitFailure
}

// serveMain runs the daemon the way it was started: as Trellis.app from the
// Finder, where opening the app again opens the page again, or as a plain
// process.
func serveMain(ctx context.Context) error {
	serve := func() error { return runRestartable(ctx) }
	exe, err := os.Executable()
	if err != nil || !inAppBundle(exe) {
		return serve()
	}
	return macapp.Run(serve, func() { openLaunchURL(ctx) })
}

// runRestartable runs the daemon until it stops for good. A restart the operator asks
// for from the UI ends a run gracefully with reexec.ErrRestart; reexec then
// starts the same executable again in place (same PID, so launchd and systemd
// count no restart), or, on Windows, runs it again inside the service.
func runRestartable(ctx context.Context) error {
	return reexec.Run(os.Args[1:], func() error { return run(ctx) })
}

// run serves until ctx is cancelled, the process is signalled, or the
// operator asks for a restart, which it reports as reexec.ErrRestart once it
// has shut down and released the port, the instance lock and the store. The
// Windows service passes a context its Stop request cancels; everything else
// passes context.Background and stops on a signal.
func run(parent context.Context) error {
	runStart := time.Now()
	hangups, stopHangups := notifyHangup()
	defer stopHangups()
	// Before anything in the directory is opened or made: a release that starts
	// there converts the surveys, and an update would restore the wrong ones.
	if err := checkServiceDataDir(); err != nil {
		return err
	}
	if err := checkStartedByHand(); err != nil {
		return err
	}
	dataDir, err := resolveDataDir()
	if err != nil {
		return err
	}

	publicOrigin := os.Getenv(envPublicOrigin)
	if publicOrigin != "" {
		if err := auth.ValidatePublicOrigin(publicOrigin); err != nil {
			return fmt.Errorf("%s=%q: %w", envPublicOrigin, publicOrigin, err)
		}
	}

	addr := os.Getenv(envAddr)
	explicitAddr := addr != ""
	if !explicitAddr {
		addr = defaultAddr
	}

	// An update that was cut off can leave entries missing here, which would read
	// as a new install. Before the lock, so that a refusal leaves nothing there.
	if err := update.CheckState(updatepolicy.Product(), dataDir); err != nil {
		return err
	}
	// One daemon per data directory, taken before anything under it is opened.
	// The +1..+9 port fallback means a second trellisd does not collide on the
	// port: it binds a neighbour and opens the same SQLite file and the same
	// config underneath the first one (roots#46). It is also what keeps
	// `trellisd setup` from claiming the store under a running daemon.
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	// Again under the lock: an updater replaces the data only while nobody holds it,
	// and would not see a start that is still before it.
	if err := update.CheckState(updatepolicy.Product(), dataDir); err != nil {
		return err
	}

	root, err := openDataDir(dataDir)
	if err != nil {
		return err
	}
	removeLeftovers(root)
	_ = root.Close()

	// The operator account is what lifts the loopback gate. Read it before
	// the survey store, the radio or the listener is opened, so an
	// unclaimed routable bind fails with none of them touched. An unreadable
	// store is fatal, never "unclaimed".
	trust, err := keyTrust(dataDir)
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

	signalled, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, requestRestart := context.WithCancelCause(signalled)
	defer requestRestart(nil)
	startedAt := buildinfo.StartedAt(runStart)

	// Copying and changing a large database can take longer than an update waits
	// for a release that says nothing.
	if err := survey.Prepare(dataDir, lock, func(bytes uint64) error { return checkUndoRoom(dataDir, bytes) }); err != nil {
		return fmt.Errorf("open survey store %s: %w", dataDir, err)
	}
	manager, err := survey.NewManager(dataDir, nil, nil, newThroughputMeter(), nil)
	if err != nil {
		return fmt.Errorf("open survey store %s: %w", dataDir, err)
	}
	defer func() { _ = manager.Close() }()
	if err := manager.LoadSurveys(); err != nil {
		return err
	}
	slog.Info("loaded surveys", "count", len(manager.ListSurveys()), "data_dir", dataDir)

	// Capture is linked in rather than run as a helper process (ADR-0006),
	// except in the Windows service, which scans through the signed-in
	// user's scan helper (ADR-0015).
	// The adapter it reads is the operator's choice and changes without a
	// restart (ADR-0014): each choice swaps the survey engine's backend and
	// checks the new radio, saying once what this host can measure and again
	// when the readiness scan learns something opening it could not — a
	// permission the OS has not granted, for instance. A host with no backend
	// still serves imported surveys, so a missing backend is reported and not
	// fatal.
	// The update checker looks for a newer release only once setup is
	// complete and while the operator's mode lets it call out; a walk holds
	// the run lock, so an install waits for it to end.
	checker, err := update.NewChecker(updatepolicy.Product(), dataDir, version.Build().Version,
		func() (bool, error) { return auth.Claimed(store) })
	if err != nil {
		return fmt.Errorf("update checker: %w", err)
	}
	updates := api.NewUpdates(api.UpdatesConfig{
		DataDir:          dataDir,
		Running:          version.Build().Version,
		Checker:          checker,
		InstallSupported: updatepolicy.InstallSupported(runtime.GOOS),
		Requests: update.NewRequests(dataDir, strings.TrimPrefix(version.Build().Version, "v"),
			update.NewStarter(updatepolicy.Product(), slog.Default()), slog.Default()),
	})
	manager.SetRunHold(updates.HoldRun)

	surveyHandler := api.NewSurveyServiceHandler(manager)
	readiness := &captureReadiness{ctx: ctx, radio: manager, handler: surveyHandler}
	defer readiness.stop()
	// A helper that connects reinstalls the adapter, so its readiness scan
	// runs again with someone to scan as. One that connects before the
	// controller exists is seen by the controller's first Start.
	var started atomic.Pointer[captureadapter.Controller]
	host, consent, closeBackend, err := captureBackend(ctx, func() {
		if c := started.Load(); c != nil {
			c.Start()
		}
	})
	if err != nil {
		return err
	}
	defer closeBackend()
	surveyHandler.SetLocationConsent(consent)
	adapters := captureadapter.NewController(captureadapter.Open(dataDir), host,
		func(scanner survey.Scanner, err error) {
			manager.SetScanner(scanner)
			readiness.use(err)
		})
	surveyHandler.SetPendingAdapter(adapters.Pending)

	// Every RPC is authenticated and CSRF-checked, loopback included: there
	// is no default credential and no unauthenticated mode (ADR-0012). An
	// unclaimed daemon serves the setup surface and logs where its setup
	// code is.
	logFile, err := apppaths.LogFile()
	if err != nil {
		return err
	}
	gate, err := auth.NewGate(dataDir, store, trust)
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
	// The default relying party names the port the fallback settled on.
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
		if err := gate.EnablePasskeys(publicOrigin, tcp.Port); err != nil {
			return fmt.Errorf("enable passkeys: %w", err)
		}
	}
	uiHandler, err := api.UIHandler()
	if err != nil {
		return err
	}
	daemonHandler := api.NewDaemonServiceHandler(api.DaemonConfig{
		ListenAddr: boundAddr,
		DataDir:    dataDir,
		LogFile:    logFile,
		StartedAt:  startedAt,
		Restart:    func() { requestRestart(reexec.ErrRestart) },
	}, adapters, updates)
	reloadOnHangup(ctx, hangups, ln)
	siblings, err := fleet.NewDirectory(fleet.Trellis)
	if err != nil {
		return err
	}
	mux := newMux(muxDeps{
		survey: surveyHandler, daemon: daemonHandler, gate: gate, ui: uiHandler,
		tlsFingerprint: ln.Fingerprint, certPath: servedCertPath(dataDir), startedAt: startedAt,
		siblings: siblings, readiness: surveyHandler.ReadinessHandler(),
		health: api.NewHealth(version.Build, runStart, healthChecks(manager, store)...),
	})

	// Published now rather than at Acquire: the port is not known until the
	// fallback has settled, and a second daemon can only name it once it is.
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
		if err := lock.Publish(tcp.AddrPort(), ln.Fingerprint()); err != nil {
			slog.Warn("could not record the listen address in the instance lock", "error", err)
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

	slog.Info("trellisd listening", "addr", boundAddr, "scheme", "https", "claimed", claimed)
	serving, err := httpserver.Start(srv, ln)
	if err != nil {
		return err
	}
	// What can save something starts only now. Until Start has returned, an update
	// that was cut off may replace the data without a copy.
	go checker.Run(ctx)
	started.Store(adapters)
	adapters.Start()

	// After Serve has the listener, so the page the browser asks for is served.
	// Not after a restart: the operator's page is open and waiting for it.
	if exe, err := os.Executable(); err == nil {
		if target, ok := bundleLaunchURL(exe, ln.Addr()); ok {
			launchURL.Store(&target)
			if os.Getenv(envRestarted) == "" {
				openLaunchURL(ctx)
			}
		}
	}

	select {
	case <-ctx.Done():
		restarting := errors.Is(context.Cause(ctx), reexec.ErrRestart)
		slog.Info("shutting down trellisd", "restart", restarting)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
		defer cancel()
		if err := serving.Drain(shutdownCtx); err != nil {
			if !restarting || !errors.Is(err, context.DeadlineExceeded) {
				return stoppedError{err}
			}
			// A walk's stream outlived the grace period and Drain closed it.
			// The operator was told every session ends, so that is not a
			// failed exit.
			slog.Warn("closed connections still open after the restart grace period", "error", err)
		}
		if restarting {
			if err := os.Setenv(envRestarted, "1"); err != nil {
				return stoppedError{err}
			}
			return reexec.ErrRestart
		}
		return nil
	case err := <-serving.Err():
		if err != nil {
			return stoppedError{err}
		}
		return nil
	}
}

// checkUndoRoom refuses to change the surveys when an update to this version
// could then not be undone, and tells the updater so.
func checkUndoRoom(dataDir string, grows uint64) error {
	running := version.Build().Version
	err := updatepolicy.Product().CheckUndoRoom(dataDir, running, grows)
	if refused, ok := errors.AsType[*update.NoRoomError](err); ok {
		return errors.Join(err, update.RefuseForRoom(dataDir, running, refused))
	}
	return err
}

// resolveDataDir is TRELLIS_DATA_DIR, or the platform's default, made ready
// for this process. The daemon and every CLI verb must agree on it, or setup
// would claim a store the daemon never opens.
func resolveDataDir() (string, error) {
	dir, isDefault, err := dataDirPath()
	if err != nil || !isDefault {
		return dir, err
	}
	if err := prepareDefaultDataDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// checkServiceDataDir refuses a TRELLIS_DATA_DIR that the installed service was
// given for itself on Linux.
func checkServiceDataDir() error {
	dir, isDefault, err := dataDirPath()
	if err != nil || isDefault {
		return err
	}
	err = packagedService().CheckDataDir(dir)
	if err != nil {
		return apierr.Wrap(err, apierr.ConfigInvalid, "Trellis could not start: "+err.Error()+".",
			"Remove "+envDataDir+" from the service with: sudo systemctl edit trellisd")
	}
	return nil
}

// checkStartedByHand refuses a data directory of the installed Windows service to a
// trellisd that is not that service: it would leave files there that the service
// then refuses.
func checkStartedByHand() error {
	dir, _, err := dataDirPath()
	if err != nil {
		return err
	}
	err = packagedService().CheckByHand(hostservice.ByHand{
		Service: serviceDirs(), Used: []string{dir}, Own: `$env:` + envDataDir + ` = "C:\folder"; trellisd`,
	})
	if err != nil {
		return apierr.Wrap(err, apierr.ConfigInvalid, "Trellis could not start: "+err.Error(), "")
	}
	return nil
}

// serviceDirs are the directories the installed Windows service verifies when it
// starts.
func serviceDirs() []string {
	dir, err := serviceDataDir()
	if err != nil || dir == "" {
		// Its settings are for administrators to read. Its package gives it the default.
		if dir, err = apppaths.DataDir(); err != nil {
			return nil
		}
	}
	dirs, err := serviceDirsOn(dir)
	if err != nil {
		return nil
	}
	return dirs
}

func packagedService() hostservice.Service {
	return hostservice.Service{
		Unit: "trellisd.service", Name: updatepolicy.Product().WindowsService, DataDir: apppaths.ServiceDataDir,
	}
}

// dataDirPath is the directory resolveDataDir settles on, and whether it is
// the platform default, without touching anything: a verb that only reads,
// like support-bundle, must not create the service's directory.
func dataDirPath() (dir string, isDefault bool, err error) {
	if dir := os.Getenv(envDataDir); dir != "" {
		return dir, false, nil
	}
	dir, err = apppaths.DataDir()
	return dir, err == nil, err
}
