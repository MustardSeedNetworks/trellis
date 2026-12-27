// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"database/sql"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// changeSurveys does to the surveys what a later Trellis would: a copy, a
// change of the schema, and a survey saved since.
func changeSurveys(t *testing.T, dataDir string) (kept string) {
	t.Helper()
	path := filepath.Join(dataDir, survey.DatabaseName)
	kept = path + ".before-upgrade-1-to-2-20261224T120000Z.db"
	if err := survey.Snapshot(t.Context(), path, kept); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	for _, statement := range []string{
		"UPDATE surveys SET name = 'Since the update'",
		"ALTER TABLE surveys RENAME COLUMN name TO title",
		"INSERT INTO goose_db_version (version_id, is_applied) SELECT max(version_id) + 1, 1 FROM goose_db_version",
	} {
		if _, err = conn.ExecContext(t.Context(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	return kept
}

// The whole way back: the older daemon refuses, names the copy, and starts
// once that is restored, with the account and the certificate as they were.
func TestGoingBackFromSurveysALaterVersionChanged(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	kept := changeSurveys(t, dataDir)
	before := tree(t, dataDir)

	out, code := runDaemon(t, dataDir, buildDaemon(t))
	if code != exitNeedsOperator || !strings.Contains(out, "A later version of Trellis has changed your surveys") {
		t.Fatalf("exit code %d, output:\n%s\nwant 78 and why", code, out)
	}
	if !strings.Contains(out, filepath.Base(kept)) {
		t.Errorf("the output does not name the copy:\n%s", out)
	}
	if tree(t, dataDir)[survey.DatabaseName] != before[survey.DatabaseName] {
		t.Error("the refused start changed the surveys")
	}

	note := survey.DatabaseName + survey.UpgradingSuffix
	writeFile(t, dataDir, note, filepath.Base(kept))
	t.Setenv("TRELLIS_DATA_DIR", dataDir)
	var stdout, stderr strings.Builder
	if code = restoreCommand(t.Context(), []string{kept}, &stdout, &stderr); code != exitOK {
		t.Fatalf("restore the copy: exit code %d: %s", code, stderr.String())
	}
	for _, want := range []string{"restored " + survey.DatabaseName, "removed " + note, "install it before you start Trellis"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("restore said %q, want %q in it", stdout.String(), want)
		}
	}
	if got := surveyNames(t, dataDir); !slices.Equal(got, []string{"Lobby"}) {
		t.Errorf("surveys = %q, want the ones from before the update", got)
	}
	replaced, err := filepath.Glob(filepath.Join(dataDir, "surveys-replaced-*.db"))
	if err != nil || len(replaced) != 1 {
		t.Fatalf("replaced surveys = %q, %v; want the newer ones kept", replaced, err)
	}
	after := tree(t, dataDir)
	if after[filepath.Base(replaced[0])] != before[survey.DatabaseName] {
		t.Error("the kept surveys are not the ones that were replaced")
	}
	for name := range maps.Keys(before) {
		if managed(name) && name != survey.DatabaseName && after[name] != before[name] {
			t.Errorf("going back changed %s", name)
		}
	}
}

func TestRestoreRefusesADatabaseThatWasInUse(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	copied := filepath.Join(t.TempDir(), "surveys.db")
	if err := survey.Snapshot(t.Context(), filepath.Join(dataDir, survey.DatabaseName), copied); err != nil {
		t.Fatal(err)
	}
	before := tree(t, dataDir)
	t.Setenv("TRELLIS_DATA_DIR", dataDir)
	for _, suffix := range []string{"-wal", "-journal"} {
		writeFile(t, filepath.Dir(copied), "surveys.db"+suffix, "x")
		var stdout, stderr strings.Builder
		if code := restoreCommand(t.Context(), []string{copied}, &stdout, &stderr); code != exitFailure ||
			!strings.Contains(stderr.String(), "surveys.db"+suffix+" beside it") {
			t.Errorf("restore with %s = %d, %q; want a refusal that names it", suffix, code, stderr.String())
		}
		if err := os.Remove(copied + suffix); err != nil {
			t.Fatal(err)
		}
	}
	if !maps.Equal(before, tree(t, dataDir)) {
		t.Error("a refused restore changed the data")
	}
}

// interruptWrite leaves the surveys as a power failure in the middle of a write
// does: half-changed, with the journal that undoes it beside them.
func interruptWrite(t *testing.T, dataDir string) {
	t.Helper()
	path := filepath.Join(dataDir, survey.DatabaseName)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	committed := tree(t, dataDir)[survey.DatabaseName]
	for _, statement := range []string{
		"PRAGMA cache_size = 1",
		"BEGIN IMMEDIATE",
		"UPDATE surveys SET name = 'Never saved'",
		"CREATE TABLE ballast AS WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 500) SELECT randomblob(4000) AS b FROM n",
	} {
		if _, err = conn.ExecContext(t.Context(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	halfway := map[string][]byte{}
	for _, name := range []string{path, path + "-journal"} {
		if halfway[name], err = os.ReadFile(name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = conn.ExecContext(t.Context(), "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if err = errors.Join(conn.Close(), db.Close()); err != nil {
		t.Fatal(err)
	}
	for name, content := range halfway {
		if err = os.WriteFile(name, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if tree(t, dataDir)[survey.DatabaseName] == committed {
		t.Fatal("the write had not reached the database; the test proves nothing")
	}
}

func TestGoingBackKeepsSurveysAnUncleanStopLeft(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	path := filepath.Join(dataDir, survey.DatabaseName)
	earlier := filepath.Join(t.TempDir(), "earlier.db")
	if err := survey.Snapshot(t.Context(), path, earlier); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.ExecContext(t.Context(), "UPDATE surveys SET name = 'Since the update'")
	if err = errors.Join(err, conn.Close()); err != nil {
		t.Fatal(err)
	}
	interruptWrite(t, dataDir)

	t.Setenv("TRELLIS_DATA_DIR", dataDir)
	restore := func(name, want string) {
		t.Helper()
		var stdout, stderr strings.Builder
		if code := restoreCommand(t.Context(), []string{name}, &stdout, &stderr); code != exitOK {
			t.Fatalf("restore %s: exit code %d: %s", filepath.Base(name), code, stderr.String())
		}
		if got := surveyNames(t, dataDir); !slices.Equal(got, []string{want}) {
			t.Fatalf("surveys = %q, want %q", got, want)
		}
	}
	restore(earlier, "Lobby")
	replaced, err := filepath.Glob(filepath.Join(dataDir, "surveys-replaced-*"))
	if err != nil || len(replaced) != 1 {
		t.Fatalf("replaced surveys = %q, %v; want one whole file", replaced, err)
	}
	restore(replaced[0], "Since the update")
}

// leaveLog makes the surveys those of a later Trellis that stopped uncleanly: the
// change of the schema is only in the write-ahead log beside the database.
func leaveLog(t *testing.T, dataDir string) {
	t.Helper()
	path := filepath.Join(dataDir, survey.DatabaseName)
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err = db.ExecContext(t.Context(),
		"INSERT INTO goose_db_version (version_id, is_applied) SELECT max(version_id) + 1, 1 FROM goose_db_version"); err != nil {
		t.Fatal(err)
	}
	left := map[string][]byte{}
	for _, name := range []string{path, path + "-wal"} {
		if left[name], err = os.ReadFile(name); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	for name, content := range left {
		if err = os.WriteFile(name, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestALaterVersionsLogIsLeftAsItIs(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	leaveLog(t, dataDir)
	before := tree(t, dataDir)

	_, openErr := survey.NewManager(dataDir, nil, nil, nil, nil)
	_, countErr := survey.Count(t.Context(), filepath.Join(dataDir, survey.DatabaseName))
	for step, err := range map[string]error{
		"open": openErr, "count": countErr,
		"backup": backupState(t.Context(), dataDir, io.Discard, archiveLimits()),
	} {
		if _, newer := errors.AsType[*survey.NewerError](err); !newer {
			t.Errorf("%s = %v, want a NewerError", step, err)
		}
	}
	after := tree(t, dataDir)
	for name := range maps.Keys(after) {
		if after[name] != before[name] {
			t.Errorf("%s was changed or created", name)
		}
	}
	if len(after) != len(before) {
		t.Errorf("files = %d, want the same %d", len(after), len(before))
	}
}

// Going back after a later version stopped uncleanly keeps its surveys as one
// whole file, which that version's restore takes.
func TestGoingBackMergesALaterVersionsLog(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	path := filepath.Join(dataDir, survey.DatabaseName)
	earlier := filepath.Join(t.TempDir(), "earlier.db")
	if err := survey.Snapshot(t.Context(), path, earlier); err != nil {
		t.Fatal(err)
	}
	leaveLog(t, dataDir)
	before := tree(t, dataDir)
	t.Setenv("TRELLIS_DATA_DIR", dataDir)

	// A database that cannot be written cannot take its log in.
	if os.Geteuid() != 0 {
		if err := os.Chmod(path, 0o400); err != nil {
			t.Fatal(err)
		}
		var stderr strings.Builder
		code := restoreCommand(t.Context(), []string{earlier}, io.Discard, &stderr)
		if code != exitFailure || !strings.Contains(stderr.String(), path+"-wal") {
			t.Errorf("restore = %d, %q; want a refusal that names both files", code, stderr.String())
		}
		if !maps.Equal(before, tree(t, dataDir)) {
			t.Error("the refused restore changed the data")
		}
		if err := os.Chmod(path, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var stderr strings.Builder
	if code := restoreCommand(t.Context(), []string{earlier}, io.Discard, &stderr); code != exitOK {
		t.Fatalf("restore: exit code %d: %s", code, stderr.String())
	}
	kept, err := filepath.Glob(filepath.Join(dataDir, "surveys-replaced-*"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("replaced surveys = %q, %v; want one whole file", kept, err)
	}
	if err = refuseSideFiles(kept[0]); err != nil {
		t.Errorf("a restore would refuse the kept surveys: %v", err)
	}
	if err = survey.Verify(t.Context(), kept[0]); err == nil || !strings.Contains(err.Error(), "later Trellis") {
		t.Errorf("Verify = %v, want the later version's change in the file", err)
	}
	if got := surveyNames(t, dataDir); !slices.Equal(got, []string{"Lobby"}) {
		t.Errorf("surveys = %q, want the restored ones", got)
	}
}

// A restore that fails after the log was merged leaves the later version's
// surveys whole in the one file.
func TestARestoreCutAfterTheMergeLosesNothing(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	path := filepath.Join(dataDir, survey.DatabaseName)
	earlier := filepath.Join(t.TempDir(), "earlier.db")
	if err := survey.Snapshot(t.Context(), path, earlier); err != nil {
		t.Fatal(err)
	}
	leaveLog(t, dataDir)
	// The restore removes the note of an upgrade, and refuses one that is no file.
	writeFile(t, dataDir, survey.DatabaseName+survey.UpgradingSuffix+"/in-the-way", "x")

	t.Setenv("TRELLIS_DATA_DIR", dataDir)
	if code := restoreCommand(t.Context(), []string{earlier}, io.Discard, io.Discard); code != exitFailure {
		t.Fatalf("restore: exit code %d, want a failure after the merge", code)
	}
	if err := refuseSideFiles(path); err != nil {
		t.Errorf("the log was not merged, so the test proves nothing: %v", err)
	}
	if _, newer := errors.AsType[*survey.NewerError](survey.Verify(t.Context(), path)); !newer {
		t.Error("the later version's change is not in the surveys any more")
	}
	if kept, err := filepath.Glob(filepath.Join(dataDir, "surveys-replaced-*")); err != nil || len(kept) != 0 {
		t.Errorf("second names left = %q, %v", kept, err)
	}
}

func TestALogWithoutItsDatabaseIsANewStart(t *testing.T) {
	dataDir := t.TempDir()
	writeFile(t, dataDir, survey.DatabaseName+"-wal", "of a database that is gone")
	manager, err := survey.NewManager(dataDir, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if err = manager.Close(); err != nil {
		t.Fatal(err)
	}
}
