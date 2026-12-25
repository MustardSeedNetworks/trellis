// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/winservice"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	serviceName        = "Trellis"
	serviceDisplayName = "Trellis Wi-Fi Survey Daemon"
	serviceDescription = "Serves the Trellis survey API on loopback. It scans Wi-Fi through the scan helper of the user signed in at the console."

	// serviceRestartDelay matches RestartSec in the Linux unit.
	serviceRestartDelay = 5 * time.Second
	// serviceFailureWindow is how long before the SCM forgets earlier failures.
	serviceFailureWindow = 24 * time.Hour
)

// installDirName is the folder under %ProgramFiles% the service's binary must
// live in. The MSI installs trellisd.exe there, and roots refuses to
// register any other: a binary an unprivileged user can replace would run as
// the service's account.
const installDirName = "Trellis"

// trellisService is the service as the SCM registers it: LocalSystem, so the
// adapter approvals it writes are SYSTEM's and roots' ifpolicy trusts them,
// and automatic, so it is running whenever a user signs in and their scan
// helper connects (ADR-0015). Every request it serves is signed in over TLS
// (ADR-0012).
func trellisService(env []string) (winservice.Service, error) {
	programFiles, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return winservice.Service{}, fmt.Errorf("resolve Program Files: %w", err)
	}
	return winservice.Service{
		Name:        serviceName,
		DisplayName: serviceDisplayName,
		Description: serviceDescription,
		Args:        []string{"service", string(actionRun)},
		InstallDir:  filepath.Join(programFiles, installDirName),
		StartType:   winservice.StartAutomatic,
		// Restart every failure, five seconds apart; a failed bind exits
		// non-zero without crashing, and roots counts that as a failure.
		Recovery:    winservice.Recovery{RestartDelay: serviceRestartDelay, ResetPeriod: serviceFailureWindow},
		Environment: env,
	}, nil
}

// serviceCommand runs `trellisd service <action>` and returns the exit code.
func serviceCommand(args []string, stdout, stderr io.Writer) int {
	action, err := parseServiceAction(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd service: %v\n", err)
		return exitUsage
	}

	switch action {
	case actionInstall:
		err = installService(stdout)
	case actionRun:
		err = runService()
	default:
		err = controlService(action, stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd service %s: %v\n", action, err)
		return 1
	}
	return 0
}

// runService is what the Service Control Manager executes. The log is opened
// here because handleArgs returns before main does it, and inside the function
// that roots runs, so that a refusal reaches the Application event log.
func runService() error {
	service, err := trellisService(nil)
	if err != nil {
		return err
	}
	closeLog := func() error { return nil }
	defer func() { _ = closeLog() }()

	err = service.Run(func() (func(context.Context) error, error) {
		closeIt, err := openServiceLog()
		if err != nil {
			return nil, err
		}
		closeLog = closeIt
		if err = checkDataDir(); err != nil {
			// roots reports a refusal to the Application event log; the
			// daemon's own log is where an operator reads why it will not start.
			slog.Error("trellisd service refused to start", "error", err)
			return nil, err
		}
		return func(ctx context.Context) error {
			err := runRestartable(ctx)
			if err != nil {
				slog.Error("trellisd service stopped with error", "error", err)
			}
			return err
		}, nil
	})
	if errors.Is(err, winservice.ErrNotService) {
		return errors.New("only the Service Control Manager runs this; use `trellisd service start`")
	}
	return err
}

// checkDataDir refuses to start on a data directory the service cannot trust,
// and pins the daemon to the canonical path it verified.
func checkDataDir() error {
	dataDir := os.Getenv(envDataDir)
	if dataDir == "" {
		var err error
		if dataDir, err = apppaths.DataDir(); err != nil {
			return err
		}
	}
	verified, err := verifyDataDir(dataDir, serviceTrust)
	if err != nil {
		return fmt.Errorf("data directory %s: %w", dataDir, err)
	}
	return os.Setenv(envDataDir, verified)
}

// installService registers the service, or repoints an existing registration
// at this binary with every setting reapplied. It is how an operator gives the
// service the MSI registered its settings: a setting the shell does not name
// keeps the value the service had.
func installService(out io.Writer) error {
	existing, err := registeredEnvironment()
	if err != nil {
		return err
	}
	lookup := keepRegistered(os.Getenv, existing)
	if err := validateServiceInstall(lookup); err != nil {
		return err
	}

	dataDir := lookup(envDataDir)
	if dataDir == "" {
		if dataDir, err = apppaths.DataDir(); err != nil {
			return err
		}
	}
	service, err := trellisService(serviceEnvironment(lookup))
	if err != nil {
		return err
	}
	created, err := service.Install()
	if errors.Is(err, winservice.ErrOutsideInstallDir) {
		return fmt.Errorf("%w: the service runs only %s; install the MSI, which puts trellisd.exe there",
			err, filepath.Join(service.InstallDir, "trellisd.exe"))
	}
	if err != nil {
		return err
	}

	verb := "installed"
	if !created {
		verb = "updated"
	}
	_, _ = fmt.Fprintf(out, "Service %s %s (automatic start, as LocalSystem).\n  data dir: %s\n",
		serviceName, verb, dataDir)
	_, _ = fmt.Fprintln(out, "Start it with: trellisd service start")
	return nil
}

// registeredEnvironment is the environment an installed service already has,
// or nil when none is installed.
func registeredEnvironment() ([]string, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Services\`+serviceName, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the installed service (run from an elevated prompt): %w", err)
	}
	defer func() { _ = key.Close() }()
	env, _, err := key.GetStringsValue("Environment")
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the installed service's environment: %w", err)
	}
	return env, nil
}

// serviceDataDir is the TRELLIS_DATA_DIR the installed service was registered
// with, or "" when it has none. The update task runs without the service's
// environment, so it reads the service's choice here.
func serviceDataDir() (string, error) {
	env, err := registeredEnvironment()
	if err != nil {
		return "", err
	}
	for _, kv := range env {
		if dir, ok := strings.CutPrefix(kv, envDataDir+"="); ok {
			return dir, nil
		}
	}
	return "", nil
}

// controlService runs start, stop, status and uninstall.
func controlService(action serviceAction, out io.Writer) error {
	service, err := trellisService(nil)
	if err != nil {
		return err
	}
	switch action {
	case actionStart:
		err = service.Start()
	case actionStop:
		err = service.Stop()
	case actionStatus:
		var state winservice.State
		if state, err = service.Status(); err == nil {
			_, _ = fmt.Fprintf(out, "Service: %s\nStatus:  %s\n", serviceDisplayName, state)
			return nil
		}
	case actionUninstall:
		err = service.Uninstall()
	}
	if errors.Is(err, winservice.ErrNotInstalled) {
		return fmt.Errorf("service %s is not installed: %w", serviceName, err)
	}
	if err != nil {
		return err
	}
	switch action {
	case actionStart:
		_, _ = fmt.Fprintf(out, "Service %s started.\n", serviceName)
	case actionStop:
		_, _ = fmt.Fprintf(out, "Service %s stopped.\n", serviceName)
	case actionUninstall:
		_, _ = fmt.Fprintf(out, "Service %s removed. Surveys in its data directory were left in place.\n", serviceName)
	}
	return nil
}
