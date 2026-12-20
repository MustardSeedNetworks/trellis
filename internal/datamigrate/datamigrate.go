// SPDX-License-Identifier: BUSL-1.1

// Package datamigrate copies an operator's survey store from their home, where
// the old user unit kept it, into the service's data directory (ADR-0015 #4).
//
// The package postinstall runs it as root over a tree a user owns, so it reads
// that tree through an [os.Root]: nothing it opens can resolve outside it, and
// a link anywhere in it refuses the whole copy rather than being followed.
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

// firstUserUID is the lowest UID useradd gives a person rather than a system
// account; nobody (65534) is excluded separately.
const (
	firstUserUID = 1000
	nobodyUID    = 65534
)

// ErrTargetInUse means the service's data directory already holds something,
// so nothing is copied over it.
var ErrTargetInUse = errors.New("the target already holds data")

// ErrInUse means a trellisd still holds the source's instance lock: a copy of
// a store being written is not a consistent one.
var ErrInUse = errors.New("a running trellisd holds this store; stop it first")

// Candidates lists the legacy stores in the homes of the people passwd names:
// accounts at or above UID 1000, nobody excepted. An empty directory holds no
// store and is not one. Root cannot read another user's XDG_DATA_HOME, so only
// the default location is looked at.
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
		if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
			continue
		}
		if empty, err := Empty(dir); err == nil && !empty {
			found = append(found, dir)
		}
	}
	return found, scanner.Err()
}

// Empty reports whether dir holds nothing a migration could overwrite. A
// filesystem's lost+found does not count.
func Empty(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.Name() != "lost+found" {
			return false, nil
		}
	}
	return true, nil
}

// Copy copies the store in from into the empty directory to, every file and
// directory then owned by uid:gid with its mode kept. The instance lock is
// left behind, since it belongs to the process that holds it. A link or
// anything but a regular file or directory refuses the copy before anything
// is written, and a failed copy removes what it wrote.
func Copy(from, to string, uid, gid int) (err error) {
	if empty, err := Empty(to); err != nil {
		return err
	} else if !empty {
		return fmt.Errorf("%s: %w", to, ErrTargetInUse)
	}
	if _, held, err := instance.Probe(from); err != nil {
		return err
	} else if held {
		return fmt.Errorf("%s: %w", from, ErrInUse)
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

	entries, err := walk(src)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			removeCopied(dst, entries)
		}
	}()
	for _, e := range entries {
		if err := copyEntry(src, dst, e, uid, gid); err != nil {
			return fmt.Errorf("copy %s: %w", e.path, err)
		}
	}
	return nil
}

type entry struct {
	path string
	mode fs.FileMode
}

// walk lists the tree, parents before children, refusing anything Copy would
// not reproduce faithfully.
func walk(src *os.Root) ([]entry, error) {
	var entries []entry
	err := fs.WalkDir(src.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." || path == instance.LockFileName {
			return nil
		}
		info, err := src.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return fmt.Errorf("%s is %v, not a file or directory; refusing to migrate", path, info.Mode().Type())
		}
		entries = append(entries, entry{path: path, mode: info.Mode()})
		return nil
	})
	return entries, err
}

func copyEntry(src, dst *os.Root, e entry, uid, gid int) error {
	perm := e.mode.Perm()
	if e.mode.IsDir() {
		if err := dst.Mkdir(e.path, perm); err != nil {
			return err
		}
	} else if err := copyFile(src, dst, e.path, perm); err != nil {
		return err
	}
	if err := dst.Lchown(e.path, uid, gid); err != nil {
		return err
	}
	// Mkdir and OpenFile apply the umask; the source's mode is the intent.
	return dst.Chmod(e.path, perm)
}

func copyFile(src, dst *os.Root, path string, perm fs.FileMode) error {
	in, err := src.OpenFile(path, os.O_RDONLY|noFollow, 0)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	// The file was a regular one when walked; check the handle actually read.
	if info, err := in.Stat(); err != nil {
		return err
	} else if !info.Mode().IsRegular() {
		return fmt.Errorf("%s changed while being migrated", path)
	}
	out, err := dst.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// removeCopied undoes a partial copy, children before parents, into a target
// that was empty when Copy began.
func removeCopied(dst *os.Root, entries []entry) {
	for i := len(entries) - 1; i >= 0; i-- {
		_ = dst.Remove(entries[i].path)
	}
}
