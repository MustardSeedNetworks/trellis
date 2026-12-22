// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/datamigrate"
)

const migrateUsage = `Usage: trellisd migrate-data [--from DIR]

Copies an operator's survey database from the store the old user unit kept in
their home into the service's data directory, owned by the trellis account
(ADR-0015). The account, certificate and setup state are not copied; the
service is claimed with its setup code. The package runs it at install; run
it as root with --from to migrate a store it did not find, such as one under
a custom XDG_DATA_HOME. It copies only into a data directory with no survey
database and leaves the source in place. A trellisd its operator still runs on
the old store is asked to stop first: the service replaces it. Stop the service
yourself: systemctl stop trellisd.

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
	if err := migrateData(*from, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd migrate-data: %v\n", err)
		return exitFailure
	}
	return exitOK
}

func migrateData(from string, out io.Writer) error {
	to, err := apppaths.DataDir()
	if err != nil {
		return err
	}
	if datamigrate.HasSurveys(to) {
		if from != "" {
			return fmt.Errorf("%s: %w", to, datamigrate.ErrTargetInUse)
		}
		return nil
	}
	if from == "" {
		passwd, err := os.Open("/etc/passwd")
		if err != nil {
			return err
		}
		found, err := datamigrate.Candidates(passwd)
		_ = passwd.Close()
		if err != nil {
			return err
		}
		switch len(found) {
		case 0:
			return nil
		case 1:
			from = found[0]
		default:
			_, _ = fmt.Fprintf(out, "Trellis found surveys in more than one home and migrated none: %v.\n"+
				"Choose one with: trellisd migrate-data --from DIR\n", found)
			return nil
		}
	}

	stopped, err := stopOldDaemon(from)
	if err != nil {
		return err
	}
	if stopped {
		_, _ = fmt.Fprintf(out, "Trellis stopped the trellisd still running on %s; the trellisd service replaces it.\n", from)
	}

	account, err := user.Lookup(serviceUser)
	if err != nil {
		return err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return err
	}
	if err := datamigrate.Copy(from, to, uid, gid); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "Trellis copied the surveys in %s to %s; the original was left in place.\n"+
		"The operator account was not copied: claim the service with its setup code.\n", from, to)
	return nil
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
