// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// serviceAction is one verb of `trellisd service`.
type serviceAction string

const (
	actionInstall   serviceAction = "install"
	actionStart     serviceAction = "start"
	actionStop      serviceAction = "stop"
	actionStatus    serviceAction = "status"
	actionUninstall serviceAction = "uninstall"
	// actionRun is what the Service Control Manager executes; operators never
	// type it.
	actionRun serviceAction = "run"
)

// parseServiceAction reads the arguments after `trellisd service`. Like the
// rest of the command line it refuses anything it does not recognise, so a
// typo cannot fall through to starting a daemon.
func parseServiceAction(args []string) (serviceAction, error) {
	if len(args) == 0 {
		return "", errors.New("missing action: want one of install, start, stop, status, uninstall")
	}
	if len(args) > 1 {
		return "", fmt.Errorf("unexpected argument %q", args[1])
	}
	switch action := serviceAction(args[0]); action {
	case actionInstall, actionStart, actionStop, actionStatus, actionUninstall, actionRun:
		return action, nil
	}
	return "", fmt.Errorf("unknown action %q: want one of install, start, stop, status, uninstall", args[0])
}

// validateServiceInstall refuses an installing shell whose settings the
// service could not honour. A routable TRELLIS_ADDR is refused here, one step
// earlier than the bind gate would refuse it at start: a fresh service is
// unclaimed, an unclaimed daemon binds loopback only (ADR-0012), and a service
// that cannot start cannot be claimed through its setup page either.
func validateServiceInstall(lookup func(string) string) error {
	if addr := lookup(envAddr); addr != "" {
		if err := requireBindAllowed(addr, false); err != nil {
			return fmt.Errorf("%s for the service: %w", envAddr, err)
		}
	}
	return nil
}

// serviceEnvNames are the settings `service install` copies from the
// installing shell into the service's environment. None is a secret: a
// service's Environment lives in the registry under HKLM, which every local
// user can read, and the operator account is in the sealed credential store.
var serviceEnvNames = []string{envAddr, envTLSCert, envTLSKey}

// serviceEnvironment builds the service's environment block. The data
// directory is always explicit: the service runs as a virtual account whose
// profile is not where an operator expects surveys, and the default
// apppaths.DataDir resolves under it. Without a TRELLIS_DATA_DIR in the
// installing shell it is %ProgramData%\Trellis\data.
func serviceEnvironment(lookup func(string) string, programData string) []string {
	dataDir := lookup(envDataDir)
	if dataDir == "" {
		dataDir = filepath.Join(programData, "Trellis", "data")
	}

	env := []string{envDataDir + "=" + dataDir}
	for _, name := range serviceEnvNames {
		if value := lookup(name); value != "" {
			env = append(env, name+"="+value)
		}
	}
	return env
}

// keepRegistered is the settings lookup a reinstall uses: the installing
// shell's value where it names one, else the value the installed service
// already has, so an upgrade from a plain shell does not drop the operator's
// TRELLIS_ADDR or data directory.
func keepRegistered(shell func(string) string, registered []string) func(string) string {
	kept := make(map[string]string, len(registered))
	for _, entry := range registered {
		if name, value, ok := strings.Cut(entry, "="); ok {
			kept[name] = value
		}
	}
	return func(name string) string {
		if value := shell(name); value != "" {
			return value
		}
		return kept[name]
	}
}
