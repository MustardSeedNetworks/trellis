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
// it is, and a missing one is an error rather than an empty store. A failed
// copy is removed.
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

	if err := vacuumInto(ctx, src, dst); err != nil {
		_ = os.Remove(dst)
		return err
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
