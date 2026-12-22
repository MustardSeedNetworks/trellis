// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/trellis/internal/datamigrate"
)

// startOldDaemon runs a real trellisd on dataDir, and removes its binary, as
// the package manager has by the time an upgrade migrates.
func startOldDaemon(t *testing.T, dataDir string) *exec.Cmd {
	t.Helper()
	bin := buildDaemon(t)
	old := exec.CommandContext(t.Context(), bin)
	old.Env = daemonEnv(dataDir)
	stdout, err := old.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	old.Stderr = old.Stdout
	if err = old.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = old.Process.Kill() })
	waitForListeningPort(t, stdout)
	if err = os.Remove(bin); err != nil {
		t.Fatal(err)
	}
	return old
}

// An upgrade from the user unit finds the operator's daemon running. It has to
// finish properly, because its surveys are copied the moment it lets go.
func TestStopOldDaemonEndsTheOperatorsTrellisd(t *testing.T) {
	dataDir := t.TempDir()
	old := startOldDaemon(t, dataDir)

	if stopped, err := stopOldDaemon(dataDir); err != nil || !stopped {
		t.Fatalf("stopOldDaemon = %v, %v; want it stopped", stopped, err)
	}
	if err := old.Wait(); err != nil {
		t.Errorf("the old daemon exited with %v, want a clean shutdown", err)
	}
	if stopped, err := stopOldDaemon(dataDir); err != nil || stopped {
		t.Errorf("stopOldDaemon with nothing running = %v, %v; want false, nil", stopped, err)
	}
}

// The lock file is the operator's to write, and root acts on it: a PID that is
// not a trellisd is never signalled. This process holds the lock, so a signal
// would end the test run.
func TestStopOldDaemonSignalsOnlyATrellisd(t *testing.T) {
	dataDir := t.TempDir()
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Release() })

	if stopped, stopErr := stopOldDaemon(dataDir); stopped || !errors.Is(stopErr, datamigrate.ErrInUse) {
		t.Fatalf("stopOldDaemon = %v, %v; want it refused as in use", stopped, stopErr)
	}
}

func TestCheckOldDaemonRefusesAnotherAccountsProcess(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root owns / and this process alike")
	}
	dataDir := t.TempDir()
	pid := startOldDaemon(t, dataDir).Process.Pid
	if err := checkOldDaemon(pid, dataDir); err != nil {
		t.Errorf("checkOldDaemon for the store's own trellisd = %v, want nil", err)
	}
	if err := checkOldDaemon(pid, "/"); err == nil {
		t.Error("a trellisd of another account than the store's was accepted")
	}
	for _, reserved := range []int{0, 1} {
		if err := checkOldDaemon(reserved, "/"); err == nil {
			t.Errorf("pid %d was accepted", reserved)
		}
	}
}
