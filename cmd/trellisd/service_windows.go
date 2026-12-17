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

	"github.com/MustardSeedNetworks/foundation/pkg/winservice"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	serviceName        = "Trellis"
	serviceDisplayName = "Trellis Wi-Fi Survey Daemon"
	serviceDescription = "Serves the Trellis survey API on loopback. Live Wi-Fi scanning needs an interactive user session; run trellisd in one for surveys."

	// serviceAccount is the service's virtual account: a per-service identity
	// with no password and no rights of its own, so the data directory can be
	// granted to this service alone rather than to every LocalService process.
	// Not LocalSystem: the daemon serves a browser on a plain-HTTP, credential-
	// less loopback port (ADR-0007), and anything that reaches it through that
	// port must not land in a machine account.
	serviceAccount = `NT SERVICE\` + serviceName

	// serviceRestartDelay matches RestartSec in the Linux user unit.
	serviceRestartDelay = 5 * time.Second
	// serviceFailureWindow is how long before the SCM forgets earlier failures.
	serviceFailureWindow = 24 * time.Hour
)

// installDirName is the folder under %ProgramFiles% the service's binary must
// live in. install.ps1 copies trellisd.exe there, and foundation refuses to
// register any other: a binary an unprivileged user can replace would run as
// the service's account.
const installDirName = "Trellis"

// trellisService is the service as the SCM registers it. Manual start: the
// service is the operator's opt-in, as `systemctl --user enable` is on Linux
// (ADR-0007). `sc config Trellis start= auto` makes it start with the machine.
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
		Account:     serviceAccount,
		StartType:   winservice.StartManual,
		// Restart every failure, five seconds apart; a failed bind exits
		// non-zero without crashing, and foundation counts that as a failure.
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

// runService is what the Service Control Manager executes. The logger is
// installed here because handleArgs returns before main reaches it.
func runService() error {
	service, err := trellisService(nil)
	if err != nil {
		return err
	}
	closeLog, err := installLogger()
	if err != nil {
		return err
	}
	defer func() { _ = closeLog() }()

	err = service.Run(func() (func(context.Context) error, error) {
		if err := checkDataDir(); err != nil {
			// foundation reports a refusal to the Application event log; the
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
		return errors.New(envDataDir + " is not set in the service environment; reinstall the service")
	}
	trust, err := serviceTrust()
	if err != nil {
		return err
	}
	verified, err := verifyDataDir(dataDir, trust)
	if err != nil {
		return fmt.Errorf("data directory %s: %w", dataDir, err)
	}
	return os.Setenv(envDataDir, verified)
}

// installService registers the service, or repoints an existing registration
// at this binary with every setting reapplied, so install.ps1 runs it on every
// upgrade. A registration an earlier release made for a binary elsewhere moves
// to the install directory this way. Its environment carries over: a setting
// the installing shell does not name keeps the value the service had.
func installService(out io.Writer) error {
	programData, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return fmt.Errorf("resolve ProgramData: %w", err)
	}
	existing, err := registeredEnvironment()
	if err != nil {
		return err
	}
	lookup := keepRegistered(os.Getenv, existing)
	if err := validateServiceInstall(lookup); err != nil {
		return err
	}

	env := serviceEnvironment(lookup, programData)
	service, err := trellisService(env)
	if err != nil {
		return err
	}
	created, err := service.Install()
	if errors.Is(err, winservice.ErrOutsideInstallDir) {
		return fmt.Errorf("%w: the service runs only %s; install with install.ps1, which copies trellisd.exe there",
			err, filepath.Join(service.InstallDir, "trellisd.exe"))
	}
	if err != nil {
		return err
	}

	verb := "installed"
	if !created {
		verb = "updated"
	}
	_, _ = fmt.Fprintf(out, "Service %s %s (manual start, as %s).\n  data dir: %s\n",
		serviceName, verb, serviceAccount, strings.TrimPrefix(env[0], envDataDir+"="))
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
