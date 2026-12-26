// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/pressly/goose/v3"
)

const (
	addsAColumn    = `ALTER TABLE surveys ADD COLUMN site TEXT NOT NULL DEFAULT '';`
	renamesAColumn = `ALTER TABLE surveys RENAME COLUMN name TO title;`
)

// thisSchema is the newest schema this build knows.
func thisSchema(t *testing.T) int64 {
	t.Helper()
	embedded, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, new(sql.DB), embedded)
	if err != nil {
		t.Fatal(err)
	}
	sources := provider.ListSources()
	return sources[len(sources)-1].Version
}

// laterRelease is the migrations of a Trellis after this one, whose own run
// the statements in changes, in order.
func laterRelease(t *testing.T, changes ...string) fs.FS {
	t.Helper()
	embedded, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{}
	entries, err := fs.ReadDir(embedded, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, readErr := fs.ReadFile(embedded, entry.Name())
		if readErr != nil {
			t.Fatal(readErr)
		}
		files[entry.Name()] = &fstest.MapFile{Data: data}
	}
	next := thisSchema(t)
	for _, change := range changes {
		next++
		files[fmt.Sprintf("%05d_later.sql", next)] = &fstest.MapFile{Data: []byte("-- +goose Up\n" + change + "\n")}
	}
	return files
}

// madeBy reports whether the copy is the one of an upgrade between schemas.
func madeBy(name string, from, to int64) bool {
	return strings.Contains(name, fmt.Sprintf("%s%d-to-%d-", copyMark, from, to))
}

func open(t *testing.T, path string, migrations fs.FS) {
	t.Helper()
	conn, err := openWith(path, migrations, newUpgradeCopier(path))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
}

// oneSurvey makes a database this build wrote, holding the survey "Lobby".
func oneSurvey(t *testing.T) (path string) {
	t.Helper()
	dir := t.TempDir()
	manager, err := NewManager(dir, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manager.CreateSurvey("Lobby", "", "", TypePassive); err != nil {
		t.Fatal(err)
	}
	if err = manager.Close(); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "surveys.db")
}

func surveyName(t *testing.T, path, column string) string {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	var name string
	if err = conn.QueryRowContext(t.Context(), "SELECT "+column+" FROM surveys").Scan(&name); err != nil {
		t.Fatalf("read the survey in %s: %v", path, err)
	}
	return name
}

func content(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))
		if readErr != nil {
			t.Fatal(readErr)
		}
		files[entry.Name()] = string(data)
	}
	return files
}

func copiesOf(t *testing.T, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + copyMark + "*")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestAnOlderTrellisLeavesALaterDatabaseAlone(t *testing.T) {
	for name, tc := range map[string]struct{ change, column string }{
		"a column was added":   {addsAColumn, "name"},
		"a column was renamed": {renamesAColumn, "title"},
	} {
		t.Run(name, func(t *testing.T) {
			known := thisSchema(t)
			path := oneSurvey(t)
			later := laterRelease(t, tc.change)
			open(t, path, later)
			before := content(t, filepath.Dir(path))

			manager, err := NewManager(filepath.Dir(path), nil, nil, nil, nil)
			if err == nil {
				_ = manager.Close()
			}
			newer, ok := errors.AsType[*NewerError](err)
			if !ok {
				t.Fatalf("NewManager = %v, want a NewerError", err)
			}
			if newer.Schema != known+1 || newer.Known != known {
				t.Errorf("schema %d, known %d; want %d and %d", newer.Schema, newer.Known, known+1, known)
			}
			if copies := copiesOf(t, path); len(copies) != 1 || newer.Copy != copies[0] {
				t.Errorf("named copy %q, want the one of %q", newer.Copy, copies)
			}
			for file, data := range content(t, filepath.Dir(path)) {
				if before[file] != data {
					t.Errorf("the refusal changed or made %s", file)
				}
			}

			open(t, path, later)
			if got := surveyName(t, path, tc.column); got != "Lobby" {
				t.Errorf("the later version reads %q, want Lobby", got)
			}
		})
	}
}

func TestTheCopyBeforeAChangeIsTheOldDatabase(t *testing.T) {
	known := thisSchema(t)
	path := oneSurvey(t)
	if copies := copiesOf(t, path); len(copies) != 0 {
		t.Fatalf("a new database was copied: %q", copies)
	}
	open(t, path, laterRelease(t))
	if copies := copiesOf(t, path); len(copies) != 0 {
		t.Fatalf("a database with nothing to change was copied: %q", copies)
	}

	open(t, path, laterRelease(t, renamesAColumn))
	copies := copiesOf(t, path)
	if len(copies) != 1 || !madeBy(copies[0], known, known+1) {
		t.Fatalf("copies = %q, want one from %d to %d", copies, known, known+1)
	}
	if err := Verify(t.Context(), copies[0]); err != nil {
		t.Errorf("this version does not take the copy: %v", err)
	}
	if got := surveyName(t, copies[0], "name"); got != "Lobby" {
		t.Errorf("the copy holds %q, want Lobby", got)
	}
	info, err := os.Stat(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the copy's mode is %v, want 0600", info.Mode().Perm())
	}

	// The next change keeps its own copy only.
	open(t, path, laterRelease(t, renamesAColumn, addsAColumn))
	if next := copiesOf(t, path); len(next) != 1 || !madeBy(next[0], known+1, known+2) {
		t.Errorf("copies = %q, want one from %d to %d", next, known+1, known+2)
	}
}

func TestAnUpgradeCutOffPartWayKeepsTheCopyFromBeforeIt(t *testing.T) {
	path := oneSurvey(t)
	_, err := openWith(path, laterRelease(t, renamesAColumn, "NOT SQL;"), newUpgradeCopier(path))
	copies := copiesOf(t, path)
	if err == nil || len(copies) != 1 || !strings.Contains(err.Error(), copies[0]) {
		t.Fatalf("open = %v with copies %q, want a failure that names the copy", err, copies)
	}
	if got := surveyName(t, path, "title"); got != "Lobby" {
		t.Fatalf("the first change was not kept: %q; the test proves nothing", got)
	}

	if _, err = os.Stat(path + UpgradingSuffix); err != nil {
		t.Errorf("nothing notes that the upgrade is under way: %v", err)
	}
	open(t, path, laterRelease(t, renamesAColumn, addsAColumn))
	if after := copiesOf(t, path); !slices.Equal(after, copies) {
		t.Errorf("copies = %q, want %q kept", after, copies)
	}
	if got := surveyName(t, copies[0], "name"); got != "Lobby" {
		t.Errorf("the copy holds %q, want Lobby as it was", got)
	}
}

// neverAsked fails the test if a start with nothing to change asks for room.
func neverAsked(t *testing.T) func(uint64) error {
	return func(bytes uint64) error {
		t.Errorf("asked for %d bytes with nothing to change", bytes)
		return nil
	}
}

func TestAnUpgradeAsksBeforeTheDataGrows(t *testing.T) {
	path := oneSurvey(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	before := content(t, filepath.Dir(path))
	refused := errors.New("no room to undo it")
	var asked uint64
	asking := newUpgradeCopier(path)
	asking.mayGrow = func(bytes uint64) error { asked = bytes; return refused }

	if _, err = openWith(path, laterRelease(t, addsAColumn), asking); !errors.Is(err, refused) {
		t.Fatalf("open = %v, want the refusal", err)
	}
	if want := 2 * uint64(max(info.Size(), 0)); asked != want {
		t.Errorf("asked for %d bytes, want %d: the copy and the rewritten rows", asked, want)
	}
	if after := content(t, filepath.Dir(path)); !maps.Equal(after, before) {
		t.Error("a refused upgrade changed the data directory")
	}
}

func TestNoRoomForTheCopyChangesNothing(t *testing.T) {
	path := oneSurvey(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	need := uint64(max(info.Size(), 0))*(changeSizes+1) + roomReserve
	before := content(t, filepath.Dir(path))
	full := newUpgradeCopier(path)
	full.free = func(string) (uint64, error) { return need - 1, nil }

	_, err = openWith(path, laterRelease(t, addsAColumn), full)
	room, ok := errors.AsType[*RoomError](err)
	if !ok || room.Need != need {
		t.Fatalf("open = %v, want a RoomError for %d bytes", err, need)
	}
	after := content(t, filepath.Dir(path))
	if len(after) != len(before) || after["surveys.db"] != before["surveys.db"] {
		t.Error("an upgrade without room changed the data directory")
	}

	full.free = func(string) (uint64, error) { return need, nil }
	conn, err := openWith(path, laterRelease(t, addsAColumn), full)
	if err != nil {
		t.Fatalf("open with exactly enough room: %v", err)
	}
	_ = conn.Close()
}

// A backup made between the two schemas of an earlier upgrade was restored, and
// worked with for weeks. The copy of that upgrade is not the way back to it.
func TestACopyOfAnEarlierUpgradeIsNotTakenForThisOne(t *testing.T) {
	known := thisSchema(t)
	between := oneSurvey(t)
	open(t, between, laterRelease(t, renamesAColumn))
	later := laterRelease(t, renamesAColumn, addsAColumn)

	path := oneSurvey(t)
	open(t, path, later)
	if copies := copiesOf(t, path); len(copies) != 1 || !madeBy(copies[0], known, known+2) {
		t.Fatalf("copies = %q, want one from %d to %d", copies, known, known+2)
	}
	if _, err := os.Stat(path + UpgradingSuffix); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the finished upgrade is still noted as under way: %v", err)
	}
	if err := os.Rename(between, path); err != nil {
		t.Fatal(err)
	}
	execute(t, path, "UPDATE surveys SET title = 'Weeks later'")

	open(t, path, later)
	copies := copiesOf(t, path)
	if len(copies) != 1 || !madeBy(copies[0], known+1, known+2) {
		t.Fatalf("copies = %q, want one from %d to %d", copies, known+1, known+2)
	}
	if got := surveyName(t, copies[0], "title"); got != "Weeks later" {
		t.Errorf("the copy holds %q, want the surveys from just before the change", got)
	}
}

// A release with the schema an upgrade was cut off at is installed and worked
// with: from then on that upgrade is not under way any more.
func TestAReleaseOfTheSchemaBetweenEndsTheUpgrade(t *testing.T) {
	path := oneSurvey(t)
	if _, err := openWith(path, laterRelease(t, renamesAColumn, "NOT SQL;"), newUpgradeCopier(path)); err == nil {
		t.Fatal("the upgrade was not cut off; the test proves nothing")
	}
	open(t, path, laterRelease(t, renamesAColumn))
	execute(t, path, "UPDATE surveys SET title = 'Weeks later'")
	open(t, path, laterRelease(t, renamesAColumn, addsAColumn))
	copies := copiesOf(t, path)
	if len(copies) != 1 || surveyName(t, copies[0], "title") != "Weeks later" {
		t.Errorf("copies = %q, want one that holds the surveys from just before the change", copies)
	}
}

func execute(t *testing.T, path, statement string) {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err = conn.ExecContext(t.Context(), statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

type heard struct {
	steps    []string
	advances atomic.Int64
}

func (h *heard) SetStarting(step string) error { h.steps = append(h.steps, step); return nil }
func (h *heard) Advance()                      { h.advances.Add(1) }

func TestAnUpgradeSaysWhatItIsDoing(t *testing.T) {
	path := oneSurvey(t)
	progress := &heard{}
	saying := newUpgradeCopier(path)
	saying.progress = progress
	conn, err := openWith(path, laterRelease(t, addsAColumn), saying)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	want := []string{"copying the surveys", "checking the copy of the surveys", "updating the surveys"}
	if !slices.Equal(progress.steps, want) {
		t.Errorf("steps = %q, want %q", progress.steps, want)
	}

	progress.steps = nil
	if err = Prepare(filepath.Dir(oneSurvey(t)), progress, neverAsked(t)); err != nil || len(progress.steps) != 0 {
		t.Errorf("Prepare = %v with steps %q, want a start with nothing to change to be silent", err, progress.steps)
	}
}

// Only a step that writes gets on: one that hangs must look like it.
func TestALongStepGetsOnOnlyWhileItWrites(t *testing.T) {
	regular := watchEvery
	watchEvery = 5 * time.Millisecond
	defer func() { watchEvery = regular }()
	part := filepath.Join(t.TempDir(), "part")
	progress := &heard{}
	c := upgradeCopier{progress: progress}

	if err := c.during("hanging", written(part), func() error { time.Sleep(20 * watchEvery); return nil }); err != nil {
		t.Fatal(err)
	}
	if got := progress.advances.Load(); got != 0 {
		t.Errorf("a step that writes nothing got on %d times", got)
	}
	file, err := os.Create(part)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	err = c.during("copying", written(part), func() error {
		for size := 1; progress.advances.Load() < 3; size++ {
			if size > 1000 {
				return errors.New("a step that keeps writing never got on")
			}
			// Held open, as SQLite does: Windows shows the size by name only later.
			if _, err := file.Write(make([]byte, 4096)); err != nil {
				return err
			}
			time.Sleep(watchEvery)
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}

// The check of the copy writes nothing. What it reads is what shows that it
// gets on. SQLite asks for every page, some twice; one read for each would take
// minutes a gigabyte from a slow disk.
func TestTheCheckOfTheCopyCountsWhatItReads(t *testing.T) {
	path := oneSurvey(t)
	execute(t, path, "CREATE TABLE ballast AS WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 5000) SELECT randomblob(4000) AS b FROM n")
	migrations, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int64
	if err = verify(t.Context(), path, migrations, &reads); err != nil {
		t.Fatal(err)
	}
	pieces := info.Size() / pieceSize
	if got := reads.Load(); got < pieces || got > 3*pieces {
		t.Errorf("the check of %d pieces took %d reads", pieces, got)
	}
}

func TestAPieceFileReadsWhatTheFileHolds(t *testing.T) {
	const size = (piecesKept+2)*pieceSize + 1000
	content := make([]byte, size)
	if _, err := rand.Read(content); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	opened, err := pieceFiles{FS: os.DirFS(dir), reads: new(atomic.Int64)}.Open("file")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = opened.Close() }()
	file, ok := opened.(io.ReadSeeker)
	if !ok {
		t.Fatal("the driver cannot seek in it")
	}
	for i := range 500 {
		// Prime steps: back and forth over every piece, past the end too.
		at, length := i*999_983%(size+5000), 1+i*7919%9000
		if _, err = file.Seek(int64(at), io.SeekStart); err != nil {
			t.Fatal(err)
		}
		got := make([]byte, length)
		n, err := io.ReadFull(file, got)
		want := content[min(at, size):min(at+length, size)]
		if !bytes.Equal(got[:n], want) {
			t.Fatalf("%d bytes at %d are not the file's", length, at)
		}
		if n < length && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("a read past the end = %v", err)
		}
	}
}
