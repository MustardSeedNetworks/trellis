// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"golang.org/x/sys/windows"
)

// serviceTrust is SYSTEM and Administrators, securedir's default: only they
// may own or write the service's data directory (ADR-0015).
var serviceTrust = securedir.Options{}

// errNotElevated is what every verb that opens the default data directory
// reports from a prompt that is not elevated.
var errNotElevated = errors.New("run trellisd in a terminal opened as administrator")

// prepareDefaultDataDir makes the default data directory usable by an
// elevated CLI verb. It belongs to SYSTEM and Administrators with no access for
// Users (it holds the TLS key and the credential store), so only an elevated
// process may use it. A missing one, and the service's log directory beside
// it, is created with that complete protected descriptor in one step, so
// neither ever exists under an inherited ACL: this is how the fleet MSI's
// `setup reset` makes them before the service starts. An existing directory is
// never repaired, only verified.
func prepareDefaultDataDir(dir string) error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return fmt.Errorf("the data directory %s is for Administrators only: %w", dir, errNotElevated)
	}
	logDir, err := apppaths.ServiceLogDir()
	if err != nil {
		return err
	}
	return prepareDirs(dir, logDir, serviceTrust)
}

// prepareDirs creates whichever of dataDir and logDir is missing, always for
// SYSTEM and Administrators, then verifies dataDir under trust.
func prepareDirs(dir, logDir string, trust securedir.Options) error {
	for _, path := range []string{dir, logDir} {
		if err := ensureMissing(path); err != nil {
			return err
		}
	}
	if _, err := verifyDataDir(dir, trust); err != nil {
		return fmt.Errorf("data directory %s: %w", dir, err)
	}
	return nil
}

// ensureMissing creates path for SYSTEM and Administrators when it does not
// exist, and leaves an existing one untouched.
func ensureMissing(path string) error {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		err = securedir.Ensure(path, serviceTrust)
	}
	if advice := linkAdvice(err, path); advice != "" {
		return fmt.Errorf("create %s: %w; %s", path, err, advice)
	}
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	return nil
}

// linkAdvice is the fix when err refuses dir because the folder of Trellis above it
// is a link: somebody moved the data to another disk. It is empty for any other err.
// It does not vouch for where the link leads: a link in %ProgramData% inherits
// rights with which every user can turn it elsewhere.
//
// The copy needs /B: only SYSTEM may read the certificate's key, and any other copy
// leaves it out. Without the access lists of the source, the files take the folder's.
func linkAdvice(err error, dir string) string {
	folder := filepath.Dir(dir)
	if !errors.Is(err, securedir.ErrReparsePoint) || !isLink(folder) {
		return ""
	}
	return fmt.Sprintf("%s is a link, and Trellis needs a real folder there. "+
		"As Administrator, remove the link with `cmd /c rmdir \"%s\"`, which leaves what it leads to alone, "+
		"and repair Trellis with its installer, which makes the folder anew. "+
		"If Windows asks for a restart then, it can wait. "+
		"If you moved the data yourself, run `trellisd service stop`, copy it back with "+
		"`robocopy \"<where you put it>\" \"%s\" /E /B /R:1 /W:1`, "+
		"and run `trellisd service start`. Copy nothing from a place you do not know",
		folder, folder, folder)
}

// isLink reports whether path itself is a symbolic link, a junction or another
// reparse point.
func isLink(path string) bool {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attributes, err := windows.GetFileAttributes(name)
	return err == nil && attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// verifyDataDir fails closed on the data directory and returns its canonical
// path under trust; the service passes serviceTrust. It never repairs, only
// removes what a killed trellisd left, and the
// service never creates the directory: a missing or loosened one is refused
// for an administrator to inspect or for an installer to make.
func verifyDataDir(dir string, trust securedir.Options) (string, error) {
	canonical, err := securedir.Canonical(dir, trust)
	if err == nil {
		err = securedir.VerifyDir(canonical, trust)
	}
	if err == nil {
		// Verify refuses the second names of the surveys that can be among them.
		if _, running, probeErr := instance.Probe(canonical); probeErr == nil && !running {
			if root, openErr := openDataDir(canonical); openErr == nil {
				removeLeftovers(root)
				_ = root.Close()
			}
		}
		err = securedir.Verify(canonical, trust)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("does not exist; run `trellisd setup reset` as Administrator, or reinstall")
	}
	if err != nil {
		return "", refusedDataDir(err)
	}
	return canonical, nil
}

// refusedDataDir names the fix for a directory that is not SYSTEM's and
// Administrators' alone. Trellis never takes one over: it may hold files
// someone else planted.
func refusedDataDir(err error) error {
	if advice := securedir.RepairAdvice(err); advice != "" {
		return fmt.Errorf("%w\n%s", err, advice)
	}
	if untrustedPath(err) {
		return fmt.Errorf("%w; inspect it and remove it, then run `trellisd setup reset` as Administrator", err)
	}
	return err
}

// untrustedPath reports whether securedir refused a path because someone else
// could have made or changed it.
func untrustedPath(err error) bool {
	return errors.Is(err, securedir.ErrUntrustedOwner) || errors.Is(err, securedir.ErrUnsafeAccess) ||
		errors.Is(err, securedir.ErrReparsePoint)
}
