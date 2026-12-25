// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// Going back to the schema before receivers and forward again keeps every
// point and its networks, and loses only which adapter took them.
func TestTheSchemaGoesBackFromReceiversWithPointsInIt(t *testing.T) {
	t.Parallel()
	const beforeReceivers = 7
	embedded, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "trellis.db")
	db, err := openWith(path, embedded, newUpgradeCopier(path))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mgr := &Manager{db: db, surveys: map[string]*Survey{}}
	walk, err := mgr.CreateSurvey("Walk", "", "", TypePassive)
	if err != nil {
		t.Fatal(err)
	}
	if err = mgr.StartSurvey(walk.ID); err != nil {
		t.Fatal(err)
	}
	receivers := []*wifi.Receiver{{Name: "wlan0", Firmware: "98"}, {Name: "wlan0", Firmware: "99"}, nil}
	for x, receiver := range receivers {
		sample := passiveSample([]wifi.ScannedNetwork{{SSID: "lab", BSSID: "aa:bb:cc:00:00:01", Signal: -50 - x}})
		if err = mgr.addReading(walk.ID, x, 0, sample, receiver); err != nil {
			t.Fatal(err)
		}
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, embedded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.DownTo(t.Context(), beforeReceivers); err != nil {
		t.Fatalf("go back: %v", err)
	}
	var left int
	if err = db.QueryRowContext(t.Context(), `
		SELECT (SELECT count(*) FROM sqlite_schema WHERE name = 'receivers' OR tbl_name = 'survey_points' AND sql LIKE '%receiver_id%')
			+ (SELECT count(*) FROM pragma_foreign_key_check)`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d traces of receivers, or broken references, are left", left)
	}
	if _, err = provider.Up(t.Context()); err != nil {
		t.Fatalf("go forward again: %v", err)
	}

	reopened := &Manager{db: db, surveys: map[string]*Survey{}}
	if err = reopened.LoadSurveys(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := reopened.GetSurvey(walk.ID)
	if err != nil {
		t.Fatal(err)
	}
	points := reloaded.GetActiveFloor().Samples
	if len(points) != len(receivers) {
		t.Fatalf("%d points, want %d", len(points), len(receivers))
	}
	for x, point := range points {
		networks := getPassiveSampleFromPoint(point).Networks
		if point.X != x || len(networks) != 1 || networks[0].Signal != -50-x || point.Receiver != nil {
			t.Errorf("point %d came back as %+v with %d networks", x, point, len(networks))
		}
	}
}
