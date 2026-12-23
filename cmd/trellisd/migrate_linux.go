// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/datamigrate"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

const migrateUsage = `Usage: trellisd migrate-data [--from DIR]

Copies an operator's survey database from the store the old user unit kept in
their home into the service's data directory, owned by the trellis account
(ADR-0015). The account, certificate and setup state are not copied; the
service is claimed with its setup code. The package runs it at install. Run it
yourself, with --from, when the package found surveys in more than one home,
could not copy them, or did not find them, such as under a custom
XDG_DATA_HOME:

  sudo systemctl stop trellisd
  sudo trellisd migrate-data --from DIR
  sudo systemctl start trellisd

It never replaces surveys. A service database that holds none is replaced, and
kept beside the new one. The source is left in place. A trellisd its operator
still runs on the old store is asked to stop first: the service replaces it.

Flags:
`

// migrateDataCommand runs `trellisd migrate-data` and returns the exit code.
// Finding nothing to migrate is success: the postinstall runs it on every
// install and upgrade.
func migrateDataCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trellisd migrate-data", flag.ContinueOnError)
	fs.SetOutput(stderr)
	from := fs.String("from", "", "the store to migrate (default: the one legacy store found in a user's home)")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), migrateUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(stdout)
			fs.Usage()
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd migrate-data: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	if os.Geteuid() != 0 {
		_, _ = fmt.Fprintln(stderr, "trellisd migrate-data: run as root; it writes the trellis account's data directory")
		return exitFailure
	}
	if err := migrateData(context.Background(), *from, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd migrate-data: %v\n", err)
		return exitFailure
	}
	return exitOK
}

func migrateData(ctx context.Context, from string, out io.Writer) error {
	to, err := apppaths.DataDir()
	if err != nil {
		return err
	}
	if from == "" {
		passwd, err := os.Open("/etc/passwd")
		if err != nil {
			return err
		}
		found, err := datamigrate.Candidates(passwd)
		_ = passwd.Close()
		if err != nil || len(found) == 0 {
			return err
		}
		if datamigrate.HasDatabase(to) {
			return remindOfSurveys(ctx, found, to, out)
		}
		if len(found) > 1 {
			_, _ = fmt.Fprintf(out, "Trellis found surveys in more than one home and copied none.\n%s", migrateSteps(found))
			return nil
		}
		from = found[0]
	}

	kept, err := migrateFrom(ctx, from, to, out)
	switch {
	case errors.Is(err, datamigrate.ErrTargetInUse):
		return fmt.Errorf("%w; only a database with no surveys is replaced. To use the surveys in %s instead, "+
			"run trellisd backup, delete the surveys in Trellis, then run this again", err, from)
	case err != nil:
		return fmt.Errorf("%w\nNo surveys were changed. Once that is fixed:\n%s", err, migrateSteps([]string{from}))
	}
	_, _ = fmt.Fprintf(out, "Trellis copied the surveys in %s to %s; the original was left in place.\n"+
		"The operator account was not copied: claim the service with its setup code.\n", from, to)
	if kept != "" {
		_, _ = fmt.Fprintf(out, "The empty database it replaced is kept as %s.\n", filepath.Join(to, kept))
	}
	return nil
}

func migrateFrom(ctx context.Context, from, to string, out io.Writer) (kept string, err error) {
	// Finishing a cut-off update would replace what is copied here. Only
	// half-replaced data is refused, not every unfinished update: the package runs
	// this while it is installed, and an update that installs it is under way then.
	// Nothing can be lost, since the original stays where it is.
	if err := update.CheckState(updatepolicy.Product(), to); err != nil {
		return "", err
	}
	// Before the operator's own daemon is stopped for nothing.
	if _, held, err := instance.Probe(to); err != nil {
		return "", err
	} else if held {
		return "", fmt.Errorf("%s: %w", to, datamigrate.ErrInUse)
	}
	stopped, err := stopOldDaemon(from)
	if err != nil {
		return "", err
	}
	if stopped {
		_, _ = fmt.Fprintf(out, "Trellis stopped the trellisd still running on %s; the trellisd service replaces it.\n", from)
	}
	// Only root can read the operator's files, and only the service account
	// may write the service's.
	src, err := datamigrate.OpenSource(from)
	if err != nil {
		return "", err
	}
	defer src.Close()
	if err := becomeServiceAccount(to); err != nil {
		return "", err
	}
	return src.CopyInto(ctx, to)
}

// remindOfSurveys names the surveys still waiting in found when the service
// has started without them: the message of the install that could not choose,
// or could not copy, has scrolled away by the next upgrade. It copies nothing,
// because an operator may have deleted the service's surveys on purpose.
func remindOfSurveys(ctx context.Context, found []string, to string, out io.Writer) error {
	if err := becomeServiceAccount(to); err != nil {
		return err
	}
	count, err := survey.Count(ctx, filepath.Join(to, datamigrate.SurveyDB))
	if err != nil || count > 0 {
		return err
	}
	_, _ = fmt.Fprintf(out, "Trellis has no surveys yet, and a home directory does.\n%s", migrateSteps(found))
	return nil
}

// migrateSteps is what an operator runs to copy one of the stores in found.
func migrateSteps(found []string) string {
	var steps strings.Builder
	from := found[0]
	if len(found) > 1 {
		from = "DIR"
		steps.WriteString("Choose one of these as DIR:\n")
		for _, dir := range found {
			steps.WriteString("  " + dir + "\n")
		}
	}
	steps.WriteString("To copy it, run:\n" +
		"  sudo systemctl stop trellisd\n" +
		"  sudo trellisd migrate-data --from " + from + "\n" +
		"  sudo systemctl start trellisd\n")
	return steps.String()
}

// oldDaemonStopTimeout covers the daemon's own shutdown grace.
const oldDaemonStopTimeout = 30 * time.Second

// stopOldDaemon asks the trellisd still serving the operator's store in dir to
// finish, and waits for it to let go. An upgrade from the user unit finds it
// running: left alone it would keep the port, the service would start with no
// surveys, and that empty database would then block every later migration.
//
// Root signals here on the word of a lock file the operator can write, so the
// process it names must be a trellisd that belongs to the store's own owner.
func stopOldDaemon(dir string) (stopped bool, err error) {
	holder, held, err := instance.Probe(dir)
	if err != nil || !held {
		return false, err
	}
	// The handle is opened before the process is checked, so the PID cannot
	// be reused between the check and the signal.
	process, err := os.FindProcess(holder.PID)
	if err != nil {
		return false, err
	}
	defer func() { _ = process.Release() }()
	if err := checkOldDaemon(holder.PID, dir); err != nil {
		return false, fmt.Errorf("%s: %w: %w", dir, datamigrate.ErrInUse, err)
	}
	if err := process.Signal(syscall.SIGTERM); err != nil {
		return false, fmt.Errorf("stop the trellisd on %s (pid %d): %w", dir, holder.PID, err)
	}
	for deadline := time.Now().Add(oldDaemonStopTimeout); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if _, held, err = instance.Probe(dir); err != nil || !held {
			return err == nil, err
		}
	}
	return false, fmt.Errorf("the trellisd on %s (pid %d) did not stop within %s", dir, holder.PID, oldDaemonStopTimeout)
}

// checkOldDaemon refuses a PID that is not a trellisd run by dir's owner.
func checkOldDaemon(pid int, dir string) error {
	// 0 and 1 are the caller's own process group and init.
	if pid <= 1 {
		return errors.New("its lock names no process")
	}
	proc := filepath.Join("/proc", strconv.Itoa(pid))
	exe, err := os.Readlink(filepath.Join(proc, "exe"))
	if err != nil {
		return err
	}
	// The package manager has replaced the running binary by now.
	if name := filepath.Base(strings.TrimSuffix(exe, " (deleted)")); name != "trellisd" {
		return fmt.Errorf("its lock names pid %d, which is %s", pid, name)
	}
	storeOwner, err := ownerUID(dir)
	if err != nil {
		return err
	}
	processOwner, err := ownerUID(proc)
	if err != nil {
		return err
	}
	if processOwner != storeOwner {
		return fmt.Errorf("its lock names pid %d, which belongs to uid %d, not the store's owner", pid, processOwner)
	}
	return nil
}

func ownerUID(path string) (uint32, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("%s has no owner", path)
	}
	return stat.Uid, nil
}
