// SPDX-License-Identifier: BUSL-1.1

package survey

// upgrade.go decides what happens when the database's schema is not this
// build's: a later one is refused untouched, and an earlier one is copied
// before it is changed, so that the version that wrote it can have it back.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// NewerError is a survey database whose schema a later Trellis has changed.
// This build cannot know what changed, so it does not use the database at all.
type NewerError struct {
	Schema, Known int64
	// Copy is the copy made before that change, "" when this build cannot open
	// it either or there is none.
	Copy string
}

func (e *NewerError) Error() string {
	return fmt.Sprintf("the survey database is from a later Trellis (schema %d, this version knows %d)",
		e.Schema, e.Known)
}

// RoomError is a disk without room for the copy of the database and the change
// that follows it.
type RoomError struct {
	Dir        string
	Need, Free uint64
}

func (e *RoomError) Error() string {
	return fmt.Sprintf("updating the survey database needs %d MB free in %s, and %d MB is free",
		megabytes(e.Need), e.Dir, e.Free/megabyte)
}

const (
	megabyte = 1 << 20
	// roomReserve is left free beside what the upgrade itself takes.
	roomReserve = 64 * megabyte
	// changeSizes is what a migration that rewrites every table can write, in
	// sizes of the database: the old pages to the rollback journal, and the new
	// rows to the database.
	changeSizes = 2

	copyMark   = ".before-upgrade-"
	copySuffix = ".db"
	copyPart   = copyMark + "part"
)

// UpgradingSuffix names the file beside the database that holds the name of the
// copy while an upgrade is under way. Whoever puts another database in its
// place removes it: the copy is not that one's.
const UpgradingSuffix = ".upgrading"

// watchEvery is how often a long step is looked at.
var watchEvery = time.Second

// Progress hears what an upgrade is doing. An update waits for a release that
// is still at it, and takes a silent one for one that hangs. *instance.Lock is
// one.
type Progress interface {
	// SetStarting names the next step.
	SetStarting(step string) error
	// Advance says that the step gets on.
	Advance()
}

// megabytes rounds up, so freeing the amount named is enough.
func megabytes(n uint64) uint64 { return (n + megabyte - 1) / megabyte }

// upgradeCopier copies the database at path before migrations change it. The
// copy lies beside it as surveys.db.before-upgrade-<from>-to-<to>-<time>.db.
type upgradeCopier struct {
	path string
	free func(dir string) (uint64, error)
	now  func() time.Time
	// progress and mayGrow are optional.
	progress Progress
	mayGrow  func(bytes uint64) error
}

func newUpgradeCopier(path string) upgradeCopier {
	return upgradeCopier{path: path, free: freeSpace, now: time.Now}
}

// during runs work as a step that gets on while what state returns changes.
func (c upgradeCopier) during(step string, state func() []int64, work func() error) error {
	if c.progress == nil {
		return work()
	}
	if err := c.progress.SetStarting(step); err != nil {
		slog.Warn("could not say what the start is doing", "step", step, "error", err)
	}
	done := make(chan struct{})
	var watching sync.WaitGroup
	watching.Go(func() {
		tick := time.NewTicker(watchEvery)
		defer tick.Stop()
		for seen := state(); ; {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			if now := state(); !slices.Equal(now, seen) {
				seen = now
				c.progress.Advance()
			}
		}
	})
	defer watching.Wait()
	defer close(done)
	return work()
}

// written is the size and the time of the last write of each file, for a step
// that writes them.
func written(files ...string) func() []int64 {
	return func() []int64 {
		var state []int64
		for _, name := range files {
			if size, at, err := lastWrite(name); err == nil {
				state = append(state, size, at)
			}
		}
		return state
	}
}

// copyBefore keeps the database as it is at schema from and returns the copy's
// path. One copy is kept, the newest, except that an upgrade that was cut off
// part way keeps the one from before it: no release has the schema between.
// The versions in a copy's name do not tell which that is, since a backup from
// between them may have been restored, so a file says it while it is under way.
func (c upgradeCopier) copyBefore(ctx context.Context, migrations fs.FS, from, to int64) (string, error) {
	earlier, err := c.copies()
	if err != nil {
		return "", err
	}
	if name, underWay := c.underWay(earlier); underWay {
		return name, c.requireRoom(changeSizes)
	}
	if err = c.requireRoom(changeSizes + 1); err != nil {
		return "", err
	}

	part := c.path + copyPart
	if err = os.Remove(part); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("remove an unfinished copy: %w", err)
	}
	if err = c.during("copying the surveys", written(part), func() error { return copyTo(ctx, c.path, part) }); err != nil {
		return "", err
	}
	// It writes nothing, and from a busy disk it can outlast the updater's wait.
	var reads atomic.Int64
	err = c.during("checking the copy of the surveys", func() []int64 { return []int64{reads.Load()} },
		func() error { return verify(ctx, part, migrations, &reads) })
	if err != nil {
		_ = os.Remove(part)
		return "", err
	}
	name := fmt.Sprintf("%s%s%d-to-%d-%s%s",
		c.path, copyMark, from, to, c.now().UTC().Format("20060102T150405Z"), copySuffix)
	if err = settle(part, name); err != nil {
		_ = os.Remove(part)
		return "", fmt.Errorf("keep the survey database copy: %w", err)
	}
	if err = c.begin(name); err != nil {
		return "", fmt.Errorf("note the survey database copy: %w", err)
	}
	slog.InfoContext(ctx, "copied the survey database before upgrading it", "copy", name)

	for _, old := range earlier {
		if old == name {
			continue
		}
		if err = os.Remove(old); err != nil {
			slog.WarnContext(ctx, "could not remove an older copy of the survey database", "copy", old, "error", err)
		}
	}
	return name, nil
}

// begin notes that the upgrade that the copy name was made for is under way.
func (c upgradeCopier) begin(name string) error {
	file, err := os.OpenFile(c.path+UpgradingSuffix, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(filepath.Base(name))
	if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	return syncDir(filepath.Dir(name))
}

// underWay is the copy of an upgrade that was cut off, one of copies.
func (c upgradeCopier) underWay(copies []string) (string, bool) {
	noted, err := os.ReadFile(c.path + UpgradingSuffix)
	if err != nil {
		return "", false
	}
	name := filepath.Join(filepath.Dir(c.path), string(noted))
	return name, slices.Contains(copies, name)
}

// finished forgets the upgrade that begin noted.
func (c upgradeCopier) finished() error {
	if err := os.Remove(c.path + UpgradingSuffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("finish the survey database upgrade: %w", err)
	}
	return nil
}

// copyFor is the copy that a build knowing schema known can go back to.
func (c upgradeCopier) copyFor(known int64) string {
	names, err := c.copies()
	if err != nil {
		return ""
	}
	for _, name := range names {
		if from, _, _ := c.versions(name); from <= known {
			return name
		}
	}
	return ""
}

// copies lists the finished copies beside the database.
func (c upgradeCopier) copies() ([]string, error) {
	entries, err := os.ReadDir(filepath.Dir(c.path))
	if err != nil {
		return nil, fmt.Errorf("look for earlier copies: %w", err)
	}
	var names []string
	for _, entry := range entries {
		name := filepath.Join(filepath.Dir(c.path), entry.Name())
		if _, _, ok := c.versions(name); ok && entry.Type().IsRegular() {
			names = append(names, name)
		}
	}
	return names, nil
}

// versions reads the schema versions out of a copy's name.
func (c upgradeCopier) versions(name string) (from, to int64, ok bool) {
	rest, marked := strings.CutPrefix(filepath.Base(name), filepath.Base(c.path)+copyMark)
	rest, finished := strings.CutSuffix(rest, copySuffix)
	fields := strings.Split(rest, "-") // from, "to", to, time
	if !marked || !finished || len(fields) != 4 || fields[1] != "to" {
		return 0, 0, false
	}
	from, fromErr := strconv.ParseInt(fields[0], 10, 64)
	to, toErr := strconv.ParseInt(fields[2], 10, 64)
	return from, to, fromErr == nil && toErr == nil
}

// askToGrow asks mayGrow about the copy and the change: the database is there
// twice afterwards, and a migration that rewrites its tables leaves the pages of
// the old rows in it.
func (c upgradeCopier) askToGrow() error {
	if c.mayGrow == nil {
		return nil
	}
	info, err := os.Stat(c.path)
	if err != nil {
		return fmt.Errorf("measure the survey database: %w", err)
	}
	return c.mayGrow(uint64(max(info.Size(), 0)) * (1 + changeSizes/2))
}

// requireRoom refuses unless sizes times the database fit beside it.
func (c upgradeCopier) requireRoom(sizes uint64) error {
	info, err := os.Stat(c.path)
	if err != nil {
		return fmt.Errorf("measure the survey database: %w", err)
	}
	dir := filepath.Dir(c.path)
	free, err := c.free(dir)
	if err != nil {
		return fmt.Errorf("read the free space: %w", err)
	}
	if need := uint64(max(info.Size(), 0))*sizes + roomReserve; free < need {
		return &RoomError{Dir: dir, Need: need, Free: free}
	}
	return nil
}

// settle gives part its final name once its content is on the disk, so a copy
// under that name is always a whole one.
func settle(part, name string) error {
	file, err := os.OpenFile(part, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err = errors.Join(file.Sync(), file.Close()); err != nil {
		return err
	}
	if err = os.Rename(part, name); err != nil {
		return err
	}
	return syncDir(filepath.Dir(name))
}

// syncDir puts the names in dir on the disk.
func syncDir(path string) error {
	if runtime.GOOS == "windows" { // which has no such call for a directory
		return nil
	}
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}
