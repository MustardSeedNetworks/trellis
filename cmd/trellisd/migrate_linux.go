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
	"strconv"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/datamigrate"
)

// serviceUser is the account trellisd.service runs as.
const serviceUser = "trellis"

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
	if empty, err := datamigrate.Empty(to); err != nil {
		return err
	} else if !empty {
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

	if empty, err := datamigrate.Empty(from); err != nil {
		return err
	} else if empty {
		_, _ = fmt.Fprintf(out, "%s holds nothing to migrate.\n", from)
		return nil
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
	_, _ = fmt.Fprintf(out, "Trellis copied the surveys in %s to %s; the original was left in place.\n", from, to)
	return nil
}
