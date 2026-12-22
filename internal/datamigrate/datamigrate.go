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
// The package postinstall runs this as root over files a user owns, so
// [OpenSource] reads them through an [os.Root] and refuses anything but a
// regular file. [Source.CopyInto] then runs as the service account, so what it
// writes is the service's.
package datamigrate

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// LegacyDir is where the user unit's daemon kept a user's store, relative to
// their home, when XDG_DATA_HOME was unset.
var LegacyDir = filepath.Join(".local", "share", "trellis")

// SurveyDB is the survey database.
const SurveyDB = "surveys.db"

// journals are the suffixes of the files SQLite leaves beside a database that
// was not closed cleanly. Each can hold writes the database file lacks.
var journals = []string{"-wal", "-journal"}

// firstUserUID is the lowest UID useradd gives a person rather than a system
// account; nobody (65534) is excluded separately.
const (
	firstUserUID = 1000
	nobodyUID    = 65534
)

var (
	// ErrTargetInUse means the service already has surveys of its own.
	ErrTargetInUse = errors.New("the service already has surveys")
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
		if HasDatabase(dir) {
			found = append(found, dir)
		}
	}
	return found, scanner.Err()
}

// HasDatabase reports whether dir holds a survey database as a regular file,
// reached without following a link. The database may hold no surveys.
func HasDatabase(dir string) bool {
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return false
	}
	info, err := os.Lstat(filepath.Join(dir, SurveyDB))
	return err == nil && info.Mode().IsRegular()
}

// Source is a legacy store's survey database, opened for reading.
type Source struct {
	dir string
	// files is keyed by suffix: "" is the database, the rest its journals.
	files map[string]*os.File
}

// OpenSource opens the survey database in dir and its journals. It refuses a
// store a running trellisd holds, and anything that is not a regular file.
func OpenSource(dir string) (_ *Source, err error) {
	if _, held, err := instance.Probe(dir); err != nil {
		return nil, err
	} else if held {
		return nil, fmt.Errorf("%s: %w", dir, ErrInUse)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	src := &Source{dir: dir, files: make(map[string]*os.File)}
	defer func() {
		if err != nil {
			src.Close()
		}
	}()
	for _, suffix := range append([]string{""}, journals...) {
		file, err := openRegular(root, SurveyDB+suffix)
		if errors.Is(err, fs.ErrNotExist) {
			if suffix == "" {
				return nil, fmt.Errorf("%s: %w", dir, ErrNoSurveys)
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		src.files[suffix] = file
	}
	return src, nil
}

// Close closes the source's files.
func (s *Source) Close() {
	for _, file := range s.files {
		_ = file.Close()
	}
}

// CopyInto makes the source's surveys the ones in the data directory to. A
// database already there is replaced only when it holds no surveys, which is
// what the service creates when it starts before a migration has succeeded, and
// it is kept beside the new one under the name returned as kept. Nothing in to
// changes until the copy is complete and SQLite has read it as a database this
// build can open.
func (s *Source) CopyInto(ctx context.Context, to string) (kept string, err error) {
	lock, err := instance.Acquire(to)
	if err != nil {
		if _, held := errors.AsType[*instance.HeldError](err); held {
			return "", fmt.Errorf("%s: %w", to, ErrInUse)
		}
		return "", err
	}
	defer func() { _ = lock.Release() }()
	root, err := os.OpenRoot(to)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()

	replacing, err := replaceable(ctx, root)
	if err != nil {
		return "", err
	}

	// SQLite makes the final copy, so a journal the old daemon left behind is
	// folded in rather than carried along.
	raw := ".surveys-migrate-" + rand.Text()
	staged := ".surveys-migrate-" + rand.Text()
	defer func() {
		_ = root.Remove(staged)
		// SQLite may leave any of its side files if the snapshot fails.
		for _, suffix := range append([]string{"", "-shm"}, journals...) {
			_ = root.Remove(raw + suffix)
		}
	}()
	for suffix, file := range s.files {
		if err := copyFile(root, raw+suffix, file); err != nil {
			return "", fmt.Errorf("copy %s: %w", SurveyDB+suffix, err)
		}
	}
	if err := survey.Snapshot(ctx, filepath.Join(to, raw), filepath.Join(to, staged)); err != nil {
		return "", fmt.Errorf("%s: %w", filepath.Join(s.dir, SurveyDB), err)
	}

	if replacing {
		kept = "surveys-replaced-" + time.Now().UTC().Format("20060102T150405.000Z") + ".db"
		if err := root.Rename(SurveyDB, kept); err != nil {
			return "", fmt.Errorf("keep the empty %s: %w", SurveyDB, err)
		}
	}
	if err := root.Rename(staged, SurveyDB); err != nil {
		if replacing {
			err = errors.Join(err, root.Rename(kept, SurveyDB))
		}
		return "", err
	}
	return kept, nil
}

// replaceable reports whether root already has a survey database, and fails
// unless that database holds no surveys. Reading it settles any journal beside
// it; one that is still there belongs to nothing readable, and SQLite would
// apply it to whatever database is put in its place.
func replaceable(ctx context.Context, root *os.Root) (exists bool, err error) {
	info, err := root.Lstat(SurveyDB)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return false, err
	case !info.Mode().IsRegular():
		return false, fmt.Errorf("%s is %v, not a file", filepath.Join(root.Name(), SurveyDB), info.Mode().Type())
	default:
		exists = true
		count, err := survey.Count(ctx, filepath.Join(root.Name(), SurveyDB))
		if err != nil {
			return true, fmt.Errorf("%s: %w", filepath.Join(root.Name(), SurveyDB), err)
		}
		if count > 0 {
			return true, fmt.Errorf("%s: %w (%d)", root.Name(), ErrTargetInUse, count)
		}
	}
	for _, suffix := range journals {
		if _, err := root.Lstat(SurveyDB + suffix); err == nil {
			return exists, fmt.Errorf("%s may hold surveys that were never written to %s; move it aside first",
				filepath.Join(root.Name(), SurveyDB+suffix), SurveyDB)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return exists, err
		}
	}
	return exists, nil
}

func openRegular(root *os.Root, name string) (*os.File, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is %v, not a file; refusing to migrate", filepath.Join(root.Name(), name), info.Mode().Type())
	}
	file, err := root.OpenFile(name, os.O_RDONLY|noFollow, 0)
	if err != nil {
		return nil, err
	}
	// It was a regular file when checked; check the handle actually read.
	if info, err = file.Stat(); err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%s changed while being migrated", name)
	}
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

func copyFile(dst *os.Root, name string, in io.Reader) error {
	out, err := dst.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
