// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"

	"github.com/pressly/goose/v3"
	"modernc.org/sqlite/vfs"
)

var errNoSurveys = errors.New("the file is not a Trellis survey database")

// Snapshot writes a consistent copy of the survey database at src to dst, a
// new file it creates owner-only. The copy is made by SQLite itself, so a
// write-ahead log or hot journal an unclean stop left beside src is folded in
// rather than lost, and the copy stands alone with no journal of its own.
//
// It neither migrates nor creates src: a backup must record the database as
// it is, and a missing one is an error rather than an empty store. The copy is
// checked with [Verify], so a damaged store is reported when it is backed up
// rather than when the backup is needed. A failed copy is removed.
func Snapshot(ctx context.Context, src, dst string) error {
	embedded, err := embeddedMigrations()
	if err != nil {
		return err
	}
	if err := refuseNewerLog(ctx, src, embedded); err != nil {
		return err
	}
	if err := copyTo(ctx, src, dst); err != nil {
		return err
	}
	if err := Verify(ctx, dst); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return nil
}

// copyTo is Snapshot without the check.
func copyTo(ctx context.Context, src, dst string) error {
	// VACUUM INTO accepts an empty file, so the copy is created here, with
	// O_EXCL and owner-only, rather than by SQLite with its default mode.
	file, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create survey snapshot: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("create survey snapshot: %w", err)
	}

	if err = vacuumInto(ctx, src, dst); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return nil
}

// Verify reports whether the file at path is an undamaged survey database that
// this build can open: SQLite finds no fault in it, it has the tables of one,
// and no later Trellis has moved its schema past the migrations this build
// knows. It reads the file as immutable, so it writes nothing, not even
// SQLite's side files.
func Verify(ctx context.Context, path string) error {
	embedded, err := embeddedMigrations()
	if err != nil {
		return err
	}
	return verify(ctx, path, embedded, new(atomic.Int64))
}

// SQLite's check reads a page at a time, much of it from the back of the file
// to the front, which no system reads ahead for. It goes back and forth between
// a few places, so a few pieces are kept.
const (
	pieceSize  = 256 << 10
	piecesKept = 4
)

// pieceFiles reads the files in it in large pieces, and counts those.
type pieceFiles struct {
	fs.FS

	reads *atomic.Int64
}

func (p pieceFiles) Open(name string) (fs.File, error) {
	file, err := p.FS.Open(name)
	if err != nil {
		return nil, err
	}
	content, ok := file.(io.ReaderAt)
	if !ok {
		return nil, errors.Join(&fs.PathError{Op: "read", Path: name, Err: errors.ErrUnsupported}, file.Close())
	}
	return &pieceFile{File: file, content: content, reads: p.reads}, nil
}

type pieceFile struct {
	fs.File

	content io.ReaderAt
	reads   *atomic.Int64
	at      int64
	// pieces has the one used last at its end.
	pieces []piece
}

type piece struct {
	start int64
	data  []byte
}

// Seek goes to an offset from the start, the only kind the driver asks for.
func (f *pieceFile) Seek(offset int64, whence int) (int64, error) {
	if whence != io.SeekStart || offset < 0 {
		return 0, errors.ErrUnsupported
	}
	f.at = offset
	return offset, nil
}

func (f *pieceFile) Read(p []byte) (int, error) {
	from, err := f.piece(f.at - f.at%pieceSize)
	if err != nil {
		return 0, err
	}
	within := f.at - from.start
	if within >= int64(len(from.data)) {
		return 0, io.EOF
	}
	n := copy(p, from.data[within:])
	f.at += int64(n)
	return n, nil
}

func (f *pieceFile) piece(start int64) (piece, error) {
	var next piece
	i := slices.IndexFunc(f.pieces, func(p piece) bool { return p.start == start })
	switch {
	case i >= 0:
		next = f.pieces[i]
		f.pieces = slices.Delete(f.pieces, i, i+1)
	case len(f.pieces) == piecesKept:
		next.data = f.pieces[0].data
		f.pieces = slices.Delete(f.pieces, 0, 1)
	default:
		next.data = make([]byte, pieceSize)
	}
	if i < 0 {
		n, err := f.content.ReadAt(next.data[:pieceSize], start)
		if err != nil && !errors.Is(err, io.EOF) {
			return piece{}, err
		}
		f.reads.Add(1)
		next.start, next.data = start, next.data[:n]
	}
	f.pieces = append(f.pieces, next)
	return next, nil
}

// verify is Verify against migrations. It counts what it reads in reads: SQLite
// checks a whole table in one statement, and nearly all is in one table.
func verify(ctx context.Context, path string, migrations fs.FS, reads *atomic.Int64) (err error) {
	vfsName, files, err := vfs.New(pieceFiles{FS: os.DirFS(filepath.Dir(path)), reads: reads})
	if err != nil {
		return fmt.Errorf("open survey db: %w", err)
	}
	defer func() { err = errors.Join(err, files.Close()) }()
	conn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=ro&immutable=1&vfs=%s", filepath.Base(path), vfsName))
	if err != nil {
		return fmt.Errorf("open survey db: %w", err)
	}
	defer func() { _ = conn.Close() }()

	var verdict string
	if err = conn.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&verdict); err != nil {
		return fmt.Errorf("check survey db: %w", err)
	}
	if verdict != "ok" {
		return fmt.Errorf("the survey database is damaged: %s", verdict)
	}
	var tables int
	if err = conn.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master
		WHERE type = 'table' AND name IN ('surveys', 'goose_db_version')`).Scan(&tables); err != nil {
		return fmt.Errorf("check survey db: %w", err)
	}
	if tables != 2 {
		return errNoSurveys
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}
	current, _, err := schemaVersions(ctx, provider)
	if err == nil && current == 0 {
		return errNoSurveys
	}
	return err
}

// Count returns how many surveys the database at path holds. A database with no
// surveys table, which is what a first start that failed leaves, holds none.
// Any journal beside it is settled first, as opening it for use would, unless it
// is from a later Trellis: that is a [NewerError], and nothing is changed.
func Count(ctx context.Context, path string) (int, error) {
	embedded, err := embeddedMigrations()
	if err != nil {
		return 0, err
	}
	if err = refuseNewerLog(ctx, path, embedded); err != nil {
		return 0, err
	}
	conn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=rw&_pragma=busy_timeout(5000)", path))
	if err != nil {
		return 0, fmt.Errorf("open survey db: %w", err)
	}
	defer func() { _ = conn.Close() }()

	var tables, surveys int
	err = conn.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'surveys'").Scan(&tables)
	if err == nil && tables > 0 {
		err = conn.QueryRowContext(ctx, "SELECT count(*) FROM surveys").Scan(&surveys)
	}
	if err != nil {
		return 0, fmt.Errorf("count surveys: %w", err)
	}
	return surveys, nil
}

// MergeLog moves the write-ahead log beside the database at path into it, and
// changes nothing else. It is for a database of a later Trellis that is about to
// be replaced: [Count] and [Snapshot] leave that one alone.
func MergeLog(ctx context.Context, path string) (err error) {
	index := path + "-shm"
	if _, statErr := os.Lstat(index); errors.Is(statErr, fs.ErrNotExist) {
		// SQLite makes it, and leaves it there when it cannot merge. After a merge
		// it says nothing any more, so one that stays is no failure.
		defer func() {
			if gone := os.Remove(index); err != nil && !errors.Is(gone, fs.ErrNotExist) {
				err = errors.Join(err, gone)
			}
		}()
	}
	conn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=rw&_pragma=busy_timeout(5000)", path))
	if err != nil {
		return fmt.Errorf("open survey db: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	var busy, pages, merged int
	if err = conn.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &pages, &merged); err != nil {
		return fmt.Errorf("merge the survey database log: %w", err)
	}
	if busy != 0 {
		return errors.New("merge the survey database log: another program has the database open")
	}
	return nil
}

func vacuumInto(ctx context.Context, src, dst string) error {
	dsn := fmt.Sprintf("file:%s?mode=rw&_pragma=busy_timeout(5000)", src)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open survey db: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, "VACUUM INTO ?", dst); err != nil {
		return fmt.Errorf("snapshot survey db: %w", err)
	}
	return nil
}
