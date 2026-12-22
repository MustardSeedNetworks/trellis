// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"context"
	"database/sql"
	"fmt"
	"os"
)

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
	// VACUUM INTO accepts an empty file, so the copy is created here, with
	// O_EXCL and owner-only, rather than by SQLite with its default mode.
	file, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create survey snapshot: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("create survey snapshot: %w", err)
	}

	err = vacuumInto(ctx, src, dst)
	if err == nil {
		err = Verify(ctx, dst)
	}
	if err != nil {
		_ = os.Remove(dst)
		return err
	}
	return nil
}

// Verify reports whether the file at path is an undamaged survey database that
// this build can open: SQLite finds no fault in it, and no later Trellis has
// moved its schema past the migrations this build knows. It reads the file as
// immutable, so it writes nothing, not even SQLite's side files.
func Verify(ctx context.Context, path string) error {
	conn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=ro&immutable=1", path))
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
	provider, err := migrations(conn)
	if err != nil {
		return err
	}
	current, known, err := provider.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("read the survey database version: %w", err)
	}
	if current > known {
		return fmt.Errorf("the survey database is from a later Trellis (schema %d, this version knows %d)", current, known)
	}
	return nil
}

// Count returns how many surveys the database at path holds. A database with no
// surveys table, which is what a first start that failed leaves, holds none.
// Any journal beside it is settled first, as opening it for use would.
func Count(ctx context.Context, path string) (int, error) {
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
