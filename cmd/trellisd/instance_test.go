// SPDX-License-Identifier: BUSL-1.1

package main

// instance_test.go pins D-TRL-6's second half: a second trellisd on a data
// directory another instance already holds must refuse to start and say who
// holds it, rather than walking the port fallback onto a neighbouring port and
// opening the same SQLite file underneath the first one (roots#46).
//
// The holder here is the test process rather than a first daemon. That is the
// same lock through the same package, and it removes the race that makes the
// two-daemon version flaky: the port only reaches the lock file after the
// holder has bound a listener, so a second daemon started too early would read
// a truthful "unknown" port and the assertion would be a coin flip. Holding it
// from the test means the PID and port asserted on are known exactly.
//
// It still discriminates: a trellisd that does not take the lock starts and
// serves instead of exiting, which is the failure this test exists to catch.

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

// heldPort is the port the fake holder publishes. Any value will do; it is
// asserted on verbatim, so it must not be one trellisd could bind by accident.
const heldPort = 18999

// daemonRefusalTimeout bounds the refusal. It is generous: the build is done
// before the clock starts, so this measures only start-up to exit.
const daemonRefusalTimeout = 30 * time.Second

func TestSecondDaemonRefusesAHeldDataDir(t *testing.T) {
	dataDir := t.TempDir()

	lock, err := instance.Acquire(dataDir)
	if err != nil {
		t.Fatalf("acquire the lock the daemon must lose: %v", err)
	}
	t.Cleanup(func() { _ = lock.Release() })
	if err := lock.Publish(netip.AddrPortFrom(netip.IPv6Unspecified(), heldPort), ""); err != nil {
		t.Fatalf("publish the holder's port: %v", err)
	}

	out, exitCode := runDaemon(t, dataDir, buildDaemon(t))

	if exitCode != 1 {
		t.Errorf("second trellisd exit code = %d, want 1\noutput:\n%s", exitCode, out)
	}
	if pid := strconv.Itoa(os.Getpid()); !strings.Contains(out, pid) {
		t.Errorf("refusal does not name the holder's pid %s\noutput:\n%s", pid, out)
	}
	if port := strconv.Itoa(heldPort); !strings.Contains(out, port) {
		t.Errorf("refusal does not name the holder's port %s\noutput:\n%s", port, out)
	}
}

// TestSecondDaemonNamesTheFirstDaemonsPort is the row's acceptance with a real
// first daemon, which is what makes it the acceptance: the test above holds the
// lock itself and so publishes the port itself, and passes on a trellisd that
// takes the lock and never calls Publish. Only a first daemon can prove the
// port a second one reads was published by the first.
//
// The cost is a race the test above does not have -- the port only reaches the
// lock file after the fallback has settled -- so the second daemon is not
// started until the first has logged the address it bound, and that address is
// what the refusal is checked against.
func TestSecondDaemonNamesTheFirstDaemonsPort(t *testing.T) {
	dataDir := t.TempDir()
	bin := buildDaemon(t)

	first := exec.CommandContext(t.Context(), bin)
	first.Env = daemonEnv(dataDir)
	stdout, err := first.StdoutPipe()
	if err != nil {
		t.Fatalf("pipe the first daemon's output: %v", err)
	}
	first.Stderr = first.Stdout
	if err := first.Start(); err != nil {
		t.Fatalf("start the first daemon: %v", err)
	}
	t.Cleanup(func() {
		_ = first.Process.Kill()
		_ = first.Wait()
	})

	port := waitForListeningPort(t, stdout)

	out, exitCode := runDaemon(t, dataDir, bin)
	if exitCode != 1 {
		t.Errorf("second trellisd exit code = %d, want 1\noutput:\n%s", exitCode, out)
	}
	if pid := strconv.Itoa(first.Process.Pid); !strings.Contains(out, pid) {
		t.Errorf("refusal does not name the first daemon's pid %s\noutput:\n%s", pid, out)
	}
	if !strings.Contains(out, port) {
		t.Errorf("refusal does not name the port the first daemon bound (%s)\noutput:\n%s", port, out)
	}
}

// waitForListeningPort reads the first daemon's log until it says what it bound.
func waitForListeningPort(t *testing.T, out io.Reader) string {
	t.Helper()

	scanner := bufio.NewScanner(out)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, "trellisd listening") {
			continue
		}
		_, addr, found := strings.Cut(line, "addr=")
		if !found {
			t.Fatalf("the listening line names no address: %s", line)
		}
		addr, _, _ = strings.Cut(addr, " ")
		_, port, err := net.SplitHostPort(addr)
		if err != nil {
			t.Fatalf("parse the bound address %q: %v", addr, err)
		}
		return port
	}
	t.Fatalf("the first daemon never logged an address: %v", scanner.Err())
	return ""
}

// buildDaemon builds trellisd once per test. Go's build cache makes the second
// call cheap; building in-test is what keeps the binary under test the one the
// package's own source produces.
func buildDaemon(t *testing.T) string {
	t.Helper()

	// The suffix is not decoration on Windows: exec resolves an extensionless
	// file through %PATHEXT% and does not find it, so the build lands somewhere
	// the test cannot run.
	name := "trellisd"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build trellisd: %v\n%s", err, out)
	}
	return bin
}

// daemonEnv runs a daemon against dataDir on an ephemeral port, so a daemon that
// wrongly gets as far as binding cannot collide with anything on the host.
func daemonEnv(dataDir string) []string {
	return append(os.Environ(),
		"TRELLIS_DATA_DIR="+dataDir,
		"TRELLIS_ADDR=127.0.0.1:0",
	)
}

// runDaemon builds trellisd and runs it against dataDir, returning everything
// it wrote and its exit code. A daemon that does not exit on its own is killed
// and the test fails naming that: starting successfully is the defect.
func runDaemon(t *testing.T, dataDir, bin string) (output string, exitCode int) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), daemonRefusalTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Env = daemonEnv(dataDir)

	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("trellisd was still running after %s on a data dir another instance holds\noutput:\n%s",
			daemonRefusalTimeout, out)
	}
	if err == nil {
		return string(out), 0
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("run trellisd: %v\n%s", err, out)
	}
	return string(out), exit.ExitCode()
}

// An update cut off by a power failure can leave the data of two versions, with
// entries missing. A start or a setup would read that as a new install.
func TestNothingOpensHalfReplacedData(t *testing.T) {
	dataDir := t.TempDir()
	writeFile(t, dataDir, update.MixedName, "{}")
	t.Setenv(envDataDir, dataDir)
	finish := "`sudo trellisd update`"
	if runtime.GOOS == "windows" {
		finish = "`trellisd update` in PowerShell as administrator"
	}

	out, exitCode := runDaemon(t, dataDir, buildDaemon(t))
	if exitCode != exitNeedsOperator || !strings.Contains(out, finish) {
		t.Errorf("start: exit code %d, output:\n%s\nwant 78 and the command that finishes the update", exitCode, out)
	}
	if _, _, err := writeBackup(t.Context(), filepath.Join(t.TempDir(), "b.tar.gz")); !errors.Is(err, update.ErrStateMixed) {
		t.Errorf("backup = %v, want ErrStateMixed", err)
	}
	code, _, stderr := runSetup(t, "", "--generate-password", "--updates", "off")
	if code != exitFailure || !strings.Contains(stderr, finish) {
		t.Errorf("setup: exit code %d, %q; want the refusal", code, stderr)
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the refused commands left %v in the data directory (%v)", entries, err)
	}
}

// While a release has not answered, an update that was cut off may replace its data
// without a copy. So the release takes the updater's mark back before it serves or
// starts anything that saves something, and serves nobody if it cannot.
func TestTheMarkIsTakenBackBeforeAnythingStarts(t *testing.T) {
	const mark, taken = "update-unanswered.json", "update-answered.json"
	bin := buildDaemon(t)
	marked := func(t *testing.T) string {
		dataDir := t.TempDir()
		writeFile(t, dataDir, mark, `{"version":"0.0.0"}`)
		writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
		// Opening the adapters says that there is none by this name.
		writeFile(t, dataDir, captureadapter.SelectionFile, `{"format":1,"name":"no-such-adapter","mode":"scan"}`)
		return dataDir
	}

	t.Run("gone once it answers", func(t *testing.T) {
		dataDir := marked(t)
		daemon := exec.CommandContext(t.Context(), bin)
		daemon.Env = daemonEnv(dataDir)
		out, err := daemon.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		daemon.Stderr = daemon.Stdout
		if err = daemon.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = daemon.Process.Kill()
			_ = daemon.Wait()
		})
		scanner := bufio.NewScanner(out)
		for scanner.Scan() && !strings.Contains(scanner.Text(), "no-such-adapter") {
		}
		if err = scanner.Err(); err != nil || !strings.Contains(scanner.Text(), "no-such-adapter") {
			t.Fatalf("the daemon never opened the adapters: %v", err)
		}
		for _, name := range []string{mark, taken} {
			if _, err = os.Lstat(filepath.Join(dataDir, name)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s is there when the adapters are opened: %v", name, err)
			}
		}
	})

	t.Run("nothing starts while it stays", func(t *testing.T) {
		dataDir := marked(t)
		// The mark cannot be given a name that a directory has.
		if err := os.MkdirAll(filepath.Join(dataDir, taken, "full"), 0o700); err != nil {
			t.Fatal(err)
		}
		out, exitCode := runDaemon(t, dataDir, bin)
		if exitCode == 0 || !strings.Contains(out, "has not answered yet") {
			t.Errorf("exit code %d, output:\n%s\nwant a start that fails over the mark", exitCode, out)
		}
		if strings.Contains(out, "no-such-adapter") {
			t.Errorf("the adapters were opened although the mark stayed:\n%s", out)
		}
		if _, err := os.Lstat(filepath.Join(dataDir, mark)); err != nil {
			t.Errorf("the mark is gone: %v", err)
		}
	})
}

// A release that has to change the surveys, and could then not be undone, changes
// nothing and tells the updater what it needs.
func TestAnUpgradeThatCouldNotBeUndoneIsRefused(t *testing.T) {
	bin := buildDaemon(t)
	built, err := exec.CommandContext(t.Context(), bin, "version", "--json").Output()
	if err != nil {
		t.Fatal(err)
	}
	var running struct {
		Version string `json:"version"`
	}
	if err = json.Unmarshal(built, &running); err != nil || running.Version == "" {
		t.Fatalf("version = %s (%v)", built, err)
	}
	dataDir := t.TempDir()
	// An earlier release's surveys: the newest migration is not in them yet.
	if err = survey.Prepare(dataDir, nil, nil); err != nil {
		t.Fatal(err)
	}
	database := filepath.Join(dataDir, survey.DatabaseName)
	conn, err := sql.Open("sqlite", "file:"+database)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(t.Context(), `DELETE FROM goose_db_version
		WHERE version_id = (SELECT MAX(version_id) FROM goose_db_version)`); err != nil {
		t.Fatal(err)
	}
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(database)
	if err != nil {
		t.Fatal(err)
	}
	// The updater's word: a copy larger than any disk has to be made ready again.
	writeFile(t, dataDir, "update-undo-room.json", fmt.Sprintf(`{"version":%q,"place":%q,"copy":%d}`,
		strings.TrimPrefix(running.Version, "v"), t.TempDir(), uint64(1)<<60))

	out, exitCode := runDaemon(t, dataDir, bin)
	if exitCode == 0 || !strings.Contains(out, "MB more") || !strings.Contains(out, "Your surveys are unchanged") {
		t.Errorf("exit code %d, output:\n%s\nwant a start that is refused for want of room", exitCode, out)
	}
	if after, readErr := os.ReadFile(database); readErr != nil || !bytes.Equal(after, before) {
		t.Errorf("the surveys were changed (%v)", readErr)
	}
	if said, readErr := os.ReadFile(filepath.Join(dataDir, "update-no-room.json")); readErr != nil ||
		!strings.Contains(string(said), `"need"`) {
		t.Errorf("the updater was told %q (%v)", said, readErr)
	}
}

// Finishing a cut-off update can put the older state back, over what a command
// did in the meantime.
func TestCommandsRefuseAnUnfinishedUpdate(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
	t.Setenv(envDataDir, dataDir)
	archive := filepath.Join(t.TempDir(), "b.tar.gz")
	if _, _, err := writeBackup(t.Context(), archive); err != nil {
		t.Fatal(err)
	}
	staging := filepath.Join(filepath.Dir(dataDir), ".trellisd-update-TEST")
	if err := os.Mkdir(staging, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "attempt.json"), []byte(`{"from":"0.30.0","to":"0.31.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, _, err := readBackup(t.Context(), archive); !errors.Is(err, updatepolicy.ErrUnfinished) {
		t.Errorf("restore = %v, want ErrUnfinished", err)
	}
	code, _, stderr := runSetup(t, "", "--generate-password", "--updates", "off")
	if code != exitFailure || !strings.Contains(stderr, "trellisd update`") {
		t.Errorf("setup: exit code %d, %q; want the refusal", code, stderr)
	}
}

// Undoing an update must not undo who may sign in, or which adapter Trellis may
// use. The names are the daemon's own, so one that moves is noticed here.
func TestUndoingAnUpdateKeepsWhatWasTakenAway(t *testing.T) {
	dataDir := t.TempDir()
	paths := auth.PathsFor(dataDir)
	for _, path := range []string{
		paths.Store, paths.Setup, paths.Recovery,
		captureadapter.Open(dataDir).Path(), filepath.Join(dataDir, captureadapter.SelectionFile),
	} {
		if name := filepath.Base(path); !slices.Contains(updatepolicy.Product().KeepOnRollback, name) {
			t.Errorf("%s goes back to an older state when an update is undone", name)
		}
	}
}

// systemd must not start a daemon again and again that refuses to start.
func TestTheUnitDoesNotRestartARefusedStart(t *testing.T) {
	unit, err := os.ReadFile("../../deploy/linux/trellisd.service")
	if err != nil {
		t.Fatal(err)
	}
	want := "RestartPreventExitStatus=" + strconv.Itoa(exitNeedsOperator)
	if !slices.Contains(strings.Fields(string(unit)), want) {
		t.Errorf("trellisd.service has no %q", want)
	}
}
