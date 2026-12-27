// SPDX-License-Identifier: BUSL-1.1

package survey

// db.go opens and migrates the survey store.
//
// modernc.org/sqlite is the pure-Go driver — no cgo, so Trellis keeps building
// for every target with the plain toolchain, which matters for a field tool
// that ships as one binary. It is the same driver and the same goose migration
// discipline seed runs, so the two repos fail the same way and are debugged the
// same way.

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// DatabaseName is the survey database in the data directory.
const DatabaseName = "surveys.db"

// openDB opens the survey database at path and brings the schema up to date.
// A database a later Trellis has changed is a [NewerError], and an existing one
// is copied before its schema changes.
//
// The DSN turns foreign keys ON for every pooled connection. SQLite defaults
// them OFF per connection, so a schema full of REFERENCES clauses enforces
// nothing unless this is set — the cascade from a deleted survey down to its
// samples is the whole reason the schema is shaped this way.
func openDB(path string) (*sql.DB, error) {
	embedded, err := embeddedMigrations()
	if err != nil {
		return nil, err
	}
	return openWith(path, embedded, newUpgradeCopier(path))
}

// Prepare brings the survey database in storagePath up to date, as opening it
// does, and tells progress what takes long. It is for a daemon that somebody
// is waiting for, before [NewManager]. mayGrow is asked first when the schema
// changes, with how many bytes more the data may then take, the copy included;
// on an error nothing is changed.
func Prepare(storagePath string, progress Progress, mayGrow func(bytes uint64) error) error {
	embedded, err := embeddedMigrations()
	if err != nil {
		return err
	}
	path := filepath.Join(storagePath, DatabaseName)
	copier := newUpgradeCopier(path)
	copier.progress, copier.mayGrow = progress, mayGrow
	conn, err := openWith(path, embedded, copier)
	if err != nil {
		return err
	}
	return conn.Close()
}

func embeddedMigrations() (fs.FS, error) {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("migrations fs: %w", err)
	}
	return sub, nil
}

func openWith(path string, migrations fs.FS, copier upgradeCopier) (*sql.DB, error) {
	if err := refuseNewerLog(context.Background(), path, migrations); err != nil {
		if newer, ok := errors.AsType[*NewerError](err); ok {
			newer.Copy = copier.copyFor(newer.Known)
		}
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_txlock=immediate&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open survey db: %w", err)
	}
	if err := migrate(context.Background(), conn, migrations, copier); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

// migrate applies the migrations the database lacks.
func migrate(ctx context.Context, conn *sql.DB, migrations fs.FS, copier upgradeCopier) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}
	current, known, err := schemaVersions(ctx, provider)
	if err != nil {
		if newer, ok := errors.AsType[*NewerError](err); ok {
			newer.Copy = copier.copyFor(known)
		}
		return err
	}
	if current == known {
		return copier.finished()
	}
	if err = copier.askToGrow(); err != nil {
		return err
	}
	kept := ""
	if current > 0 {
		if kept, err = copier.copyBefore(ctx, migrations, current, known); err != nil {
			return err
		}
	}
	err = copier.during("updating the surveys", written(copier.path, copier.path+"-journal"), func() error {
		_, upErr := provider.Up(ctx)
		return upErr
	})
	if err != nil {
		if kept != "" {
			return fmt.Errorf("apply survey migrations: %w (%s holds the surveys from before this update)", err, kept)
		}
		return fmt.Errorf("apply survey migrations: %w", err)
	}
	return copier.finished()
}

// VersionScratch begins the name of the directory that [refuseNewerLog] makes
// beside the database. rand.Text follows. One that is left after a kill holds
// second names of the database and its log.
const VersionScratch = ".surveys-version-"

// refuseNewerLog refuses a database of a later Trellis that has a write-ahead log
// beside it, which this version never writes. Opening the database for use would
// move the log into it. No file is changed: SQLite reads both through second names
// in a directory of their own, where it also puts its index of the log.
func refuseNewerLog(ctx context.Context, path string, migrations fs.FS) (err error) {
	const log = "-wal"
	if _, err = os.Lstat(path + log); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if _, err = os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil // a log without its database says nothing
	}
	dir := filepath.Join(filepath.Dir(path), VersionScratch+rand.Text())
	if err = os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("read the survey database version: %w", err)
	}
	defer func() {
		if gone := os.RemoveAll(dir); gone != nil {
			slog.WarnContext(ctx, "could not remove a temporary directory; the next start does", "path", dir, "error", gone)
		}
	}()
	beside := filepath.Join(dir, DatabaseName)
	for _, suffix := range []string{"", log} {
		if err = os.Link(path+suffix, beside+suffix); err != nil {
			return fmt.Errorf("read the survey database version, for which the disk has to support hard links: %w", err)
		}
	}
	conn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=ro", beside))
	if err != nil {
		return fmt.Errorf("open survey db: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations)
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}
	_, _, err = schemaVersions(ctx, provider)
	return err
}

// schemaVersions returns the version the database is at, 0 for a new one, and
// the newest this build knows. It is a [NewerError] when the database is ahead.
func schemaVersions(ctx context.Context, provider *goose.Provider) (current, known int64, err error) {
	current, known, err = provider.GetVersions(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("read the survey database version: %w", err)
	}
	if current > known {
		return current, known, &NewerError{Schema: current, Known: known}
	}
	return current, known, nil
}
