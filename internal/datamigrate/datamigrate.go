// SPDX-License-Identifier: BUSL-1.1

// Package datamigrate copies an operator's surveys from their home, where the
// old user unit kept them, into the service's data directory (ADR-0015 #4).
//
// Only the survey database moves. The operator account, the certificate, the
// setup and recovery state and the adapter approvals stay behind: they sit in
// a directory the user could write, and adopting them would let whoever
// planted them there skip the setup code and own a service that holds
// CAP_NET_ADMIN. The service creates its own, and the operator claims it with
// the setup code as on any fresh install.
//
// The package postinstall runs this as root over files a user owns, so it
// reads them through an [os.Root] and refuses anything but a regular file.
package datamigrate

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
)

// LegacyDir is where the user unit's daemon kept a user's store, relative to
// their home, when XDG_DATA_HOME was unset.
var LegacyDir = filepath.Join(".local", "share", "trellis")

// SurveyDB is the survey database; the journal files beside it go with it.
const SurveyDB = "surveys.db"

// surveyFiles is everything that moves, the database first.
var surveyFiles = []string{SurveyDB, SurveyDB + "-wal", SurveyDB + "-shm"}

// firstUserUID is the lowest UID useradd gives a person rather than a system
// account; nobody (65534) is excluded separately.
const (
	firstUserUID = 1000
	nobodyUID    = 65534
)

var (
	// ErrTargetInUse means the service's data directory already has surveys.
	ErrTargetInUse = errors.New("the service's data directory already has a survey database")
	// ErrInUse means a trellisd holds the directory's instance lock: a copy of
	// a database being written is not a consistent one.
	ErrInUse = errors.New("a running trellisd holds this directory; stop it first")
	// ErrNoSurveys means the source has no survey database.
	ErrNoSurveys = errors.New("no survey database to migrate")
)

// Candidates lists the legacy stores in the homes of the people passwd names:
// accounts at or above UID 1000, nobody excepted, whose store holds a survey
// database. Root cannot read another user's XDG_DATA_HOME, so only the default
// location is looked at.
func Candidates(passwd io.Reader) ([]string, error) {
	var found []string
	scanner := bufio.NewScanner(passwd)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), ":")
		if len(fields) < 7 {
			continue
		}
		uid, err := strconv.Atoi(fields[2])
		if err != nil || uid < firstUserUID || uid == nobodyUID || !filepath.IsAbs(fields[5]) {
			continue
		}
		dir := filepath.Join(fields[5], LegacyDir)
		if HasSurveys(dir) {
			found = append(found, dir)
		}
	}
	return found, scanner.Err()
}

// HasSurveys reports whether dir holds a survey database as a regular file,
// reached without following a link.
func HasSurveys(dir string) bool {
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return false
	}
	info, err := os.Lstat(filepath.Join(dir, SurveyDB))
	return err == nil && info.Mode().IsRegular()
}

// Copy copies the survey database in from into to, owned by uid:gid and
// readable by them alone. Neither directory may be held by a running
// trellisd, and to may not have a survey database yet. A failed copy removes
// what it wrote.
func Copy(from, to string, uid, gid int) (err error) {
	for _, dir := range []string{from, to} {
		if _, held, err := instance.Probe(dir); err != nil {
			return err
		} else if held {
			return fmt.Errorf("%s: %w", dir, ErrInUse)
		}
	}
	if _, err := os.Lstat(filepath.Join(to, SurveyDB)); err == nil {
		return fmt.Errorf("%s: %w", to, ErrTargetInUse)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	src, err := os.OpenRoot(from)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	dst, err := os.OpenRoot(to)
	if err != nil {
		return err
	}
	defer func() { _ = dst.Close() }()

	var copied []string
	defer func() {
		if err != nil {
			for _, name := range copied {
				_ = dst.Remove(name)
			}
		}
	}()
	for _, name := range surveyFiles {
		info, err := src.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			if name == SurveyDB {
				return fmt.Errorf("%s: %w", from, ErrNoSurveys)
			}
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is %v, not a file; refusing to migrate", filepath.Join(from, name), info.Mode().Type())
		}
		copied = append(copied, name)
		if err := copyFile(src, dst, name, uid, gid); err != nil {
			return fmt.Errorf("copy %s: %w", name, err)
		}
	}
	return nil
}

func copyFile(src, dst *os.Root, name string, uid, gid int) error {
	in, err := src.OpenFile(name, os.O_RDONLY|noFollow, 0)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	// It was a regular file when checked; check the handle actually read.
	if info, err := in.Stat(); err != nil {
		return err
	} else if !info.Mode().IsRegular() {
		return fmt.Errorf("%s changed while being migrated", name)
	}
	out, err := dst.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Chown(uid, gid); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
