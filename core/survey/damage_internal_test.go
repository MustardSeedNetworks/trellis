// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const databasePage = 4096

// plainCheck is SQLite's check through its own file access, worded as verify's.
func plainCheck(t *testing.T, path string) string {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	var verdict string
	if err = conn.QueryRowContext(t.Context(), "PRAGMA quick_check(1)").Scan(&verdict); err != nil {
		return "check survey db: " + err.Error()
	}
	if verdict != "ok" {
		return "the survey database is damaged: " + verdict
	}
	return ""
}

// Reading in pieces must not hide damage from the check. Whatever SQLite finds
// through its own file access, verify has to find, in the same words.
func TestTheCheckOfTheCopyFindsWhatSQLiteFinds(t *testing.T) {
	path := oneSurvey(t)
	for _, statement := range []string{
		`INSERT INTO floors (id, survey_id, name, level, created_at, updated_at)
			SELECT 'ground', id, 'Ground', 9, created_at, created_at FROM surveys`,
		`INSERT INTO survey_points (floor_id, survey_id, x, y, recorded_at, sample_kind)
			SELECT 'ground', id, 1, 1, created_at, 'passive' FROM surveys`,
		`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 600)
			INSERT INTO samples (survey_id, point_id, ssid, bssid, signal_dbm, channel, frequency_mhz,
				security, channel_width, noise_dbm, snr, ht_mode, last_seen)
			SELECT survey_id, survey_points.id, 'Office', printf('ap-%04d', i), -50, 36, 5180,
				'WPA2', 80, 0, 0, 'HE80', recorded_at FROM n, survey_points`,
	} {
		execute(t, path, statement)
	}
	whole, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := plainCheck(t, path); got != "" {
		t.Fatalf("the database is damaged from the start: %s", got)
	}
	migrations, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	damaged := filepath.Join(dir.Name(), "damaged.db")
	// check has both look at one file and returns what they say.
	check := func(t *testing.T, content []byte) string {
		t.Helper()
		if err := dir.WriteFile("damaged.db", content, 0o600); err != nil {
			t.Fatal(err)
		}
		plain, got := plainCheck(t, damaged), ""
		if err := verify(t.Context(), damaged, migrations, new(atomic.Int64)); err != nil {
			got = err.Error()
		}
		// With nothing found, verify goes on to what the tables hold.
		if got != plain && (plain != "" || strings.HasPrefix(got, "the survey database is damaged")) {
			t.Errorf("SQLite says %q, the check of the copy %q", plain, got)
		}
		return plain
	}
	change := func(at int, to ...byte) []byte {
		content := bytes.Clone(whole)
		copy(content[at:], to)
		return content
	}
	// entry is where the text of a reading is in a page of a kind.
	entry := func(kind byte) int {
		for from := databasePage; from < len(whole); from += databasePage {
			if at := bytes.Index(whole[from:from+databasePage], []byte("ap-0300")); at >= 0 && whole[from] == kind {
				return from + at
			}
		}
		t.Fatalf("no page of kind %#x has the reading", kind)
		return 0
	}
	const tableLeaf, indexLeaf = 0x0d, 0x0a
	reading, inIndex := entry(tableLeaf), entry(indexLeaf)
	page := reading - reading%databasePage

	for name, damage := range map[string]struct {
		content []byte
		found   bool
	}{
		"cut short":                   {whole[:len(whole)/2], true},
		"a page of zeros":             {change(page, make([]byte, databasePage)...), true},
		"a page of another":           {change(page, whole[databasePage:2*databasePage]...), true},
		"a table's page header":       {change(page+3, 0xff, 0xff), true},
		"an index's page header":      {change(inIndex-inIndex%databasePage+3, 0xff, 0xff), true},
		"where a row is in its page":  {change(page+8, 0xff, 0xff), true},
		"a letter in a reading":       {change(reading, 'X'), false},
		"a letter in an index's copy": {change(inIndex, 'X'), false},
	} {
		t.Run(name, func(t *testing.T) {
			if says := check(t, damage.content); (says != "") != damage.found {
				t.Errorf("SQLite says %q, want damage found: %t", says, damage.found)
			}
		})
	}
	t.Run("a point without its floor", func(t *testing.T) {
		orphan := filepath.Join(dir.Name(), "orphan.db")
		if err := dir.WriteFile("orphan.db", whole, 0o600); err != nil {
			t.Fatal(err)
		}
		execute(t, orphan, "DELETE FROM floors WHERE id = 'ground'")
		content, err := os.ReadFile(orphan)
		if err != nil {
			t.Fatal(err)
		}
		if says := check(t, content); says != "" {
			t.Errorf("SQLite says %q of a missing parent", says)
		}
	})
	t.Run("every page", func(t *testing.T) {
		found, tried := 0, 0
		places := []int{0, databasePage / 2, databasePage - 16}
		for from := 0; from < len(whole); from += databasePage {
			at := from + places[tried%len(places)]
			tried++
			if check(t, change(at, bytes.Repeat([]byte{0xa5}, 16)...)) != "" {
				found++
			}
		}
		if found < tried/3 {
			t.Errorf("only %d of %d damaged files were found to be damaged", found, tried)
		}
		t.Logf("%d of %d damaged files were found to be damaged", found, tried)
	})
}
