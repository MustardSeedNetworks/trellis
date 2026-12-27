// SPDX-License-Identifier: BUSL-1.1

package survey

// store.go persists surveys in SQLite.
//
// It replaces one indented-JSON file per survey. That shape read and rewrote a
// whole survey for every change, and a survey is not small: the twelve real
// AirMapper captures in the reference corpus carry 1,045 walk points and
// 113,551 BSS observations, the largest single one 29,278 observations.
//
// The JSON *format* stays — it is how surveys are imported and exported. What
// is gone is JSON as the database. There is no reader for the old files: this
// is pre-alpha, and a compatibility path for throwaway data is exactly the kind
// of legacy burden the project refuses.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

const rfc3339Nano = time.RFC3339Nano

// persistSurvey writes a survey and all of its children.
//
// THE CALLER MUST HOLD m.mu. Every mutating method on Manager takes the lock
// and then calls this, so it must not take it again — sync.RWMutex is not
// reentrant and doing so deadlocks on the first save. The previous pair of
// saveSurvey / saveSurveyUnlocked implied one of them locked; neither did, and
// the naming was a trap. One function, one rule, stated here.
//
// The write is a delete-and-reinsert of the survey's children inside one
// transaction. A survey is edited as a whole document by every caller above
// this layer, so a diffing writer would be a lot of machinery to reproduce what
// the caller already handed us — and a partial write is the one outcome that
// must not be reachable, which the transaction guarantees.
func (m *Manager) persistSurvey(survey *Survey) error {
	ctx := context.Background()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin survey write: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := upsertSurvey(ctx, tx, survey); err != nil {
		return err
	}
	// ON DELETE CASCADE clears floors with their points, samples and
	// placements.
	if _, err := tx.ExecContext(ctx, `DELETE FROM floors WHERE survey_id = ?`, survey.ID); err != nil {
		return fmt.Errorf("clear floors: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM pass_fail_criteria WHERE survey_id = ?`, survey.ID); err != nil {
		return fmt.Errorf("clear criteria: %w", err)
	}
	points, err := newPointWriter(ctx, tx, survey.ID)
	if err != nil {
		return err
	}
	defer points.close()
	for _, floor := range survey.Floors {
		if err := insertFloor(ctx, tx, points, floor); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM combined_map_walks
		WHERE survey_id = ?1 AND floor_id NOT IN (SELECT id FROM floors WHERE survey_id = ?1)`, survey.ID); err != nil {
		return fmt.Errorf("clear combined map walks: %w", err)
	}
	for _, c := range survey.PassFailCriteria {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO pass_fail_criteria (survey_id, option, name, limit_val, suffix,
				enabled, mode, ap_count, imported)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			survey.ID, c.Option, c.Name, c.Limit, c.Suffix, boolToInt(c.Enabled), c.Mode,
			c.APCount, boolToInt(c.Imported),
		); err != nil {
			return fmt.Errorf("insert criteria: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit survey write: %w", err)
	}
	return nil
}

func upsertSurvey(ctx context.Context, tx *sql.Tx, s *Survey) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO surveys (id, name, description, survey_type, status, active_floor_id,
			interface, iperf_server, test_duration, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name, description = excluded.description,
			survey_type = excluded.survey_type, status = excluded.status,
			active_floor_id = excluded.active_floor_id, interface = excluded.interface,
			iperf_server = excluded.iperf_server, test_duration = excluded.test_duration,
			updated_at = excluded.updated_at`,
		s.ID, s.Name, s.Description, string(s.SurveyType), string(s.Status),
		nullIfEmpty(s.ActiveFloorID), s.Interface, s.IperfServer, s.TestDuration,
		s.CreatedAt.UTC().Format(rfc3339Nano), s.UpdatedAt.UTC().Format(rfc3339Nano),
	)
	if err != nil {
		return fmt.Errorf("upsert survey: %w", err)
	}
	return nil
}

func insertFloor(ctx context.Context, tx *sql.Tx, points *pointWriter, f *Floor) error {
	var w, h any
	var scale, img any
	if f.FloorPlan != nil {
		w, h, scale, img = f.FloorPlan.Width, f.FloorPlan.Height, f.FloorPlan.ScaleM, f.FloorPlan.ImageData
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO floors (id, survey_id, name, level, created_at, updated_at,
			fp_width, fp_height, fp_scale_m, fp_image)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ID, points.surveyID, f.Name, f.Level,
		f.CreatedAt.UTC().Format(rfc3339Nano), f.UpdatedAt.UTC().Format(rfc3339Nano),
		w, h, scale, img,
	); err != nil {
		return fmt.Errorf("insert floor %s: %w", f.ID, err)
	}
	for _, p := range f.Samples {
		if err := points.insert(ctx, f.ID, p); err != nil {
			return err
		}
	}
	return insertPlacements(ctx, tx, f)
}

// insertPlacements writes a floor's AP and client placements. The floor row was
// just reinserted, so its old placements went with the cascade.
func insertPlacements(ctx context.Context, tx *sql.Tx, f *Floor) error {
	for _, ap := range f.APLocations {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ap_placements (floor_id, placement_id, x, y, label, bssid, vendor,
				notes, imported, tx_power_dbm, band)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			f.ID, ap.ID, ap.X, ap.Y, ap.Label, ap.BSSID, ap.Vendor, ap.Notes,
			boolToInt(ap.Imported), ap.TxPowerDBm, ap.Band,
		); err != nil {
			return fmt.Errorf("insert AP placement: %w", err)
		}
	}
	for _, c := range f.ClientLocations {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO client_placements (floor_id, placement_id, x, y, label, mac, imported)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			f.ID, c.ID, c.X, c.Y, c.Label, c.MAC, boolToInt(c.Imported),
		); err != nil {
			return fmt.Errorf("insert client placement: %w", err)
		}
	}
	return nil
}

// pointWriter inserts points and their observations through statements
// prepared once per transaction. SQLite parses SQL on every prepare, and a
// point carries one statement per AP heard, so preparing per execution was
// about a quarter of import time (#683).
type pointWriter struct {
	surveyID                           string
	point, passive, active, throughput *sql.Stmt
	// tx and receivers save each receiver once.
	tx        *sql.Tx
	receivers map[wifi.Receiver]int64
}

func newPointWriter(ctx context.Context, tx *sql.Tx, surveyID string) (w *pointWriter, err error) {
	w = &pointWriter{surveyID: surveyID, tx: tx, receivers: map[wifi.Receiver]int64{}}
	defer func() {
		if err != nil {
			w.close()
		}
	}()
	if w.point, err = tx.PrepareContext(ctx, `
		INSERT INTO survey_points (floor_id, survey_id, x, y, recorded_at, sample_kind,
			interpolated, failure, receiver_id, proven_bands)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`); err != nil {
		return nil, fmt.Errorf("prepare point insert: %w", err)
	}
	if w.throughput, err = tx.PrepareContext(ctx, `
		INSERT INTO throughput_samples (point_id, survey_id, ssid, bssid, rssi_dbm,
			download_mbps, upload_mbps, latency_ms, jitter_ms, packet_loss_pct)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`); err != nil {
		return nil, fmt.Errorf("prepare throughput sample insert: %w", err)
	}
	if w.active, err = tx.PrepareContext(ctx, `
		INSERT INTO active_samples (point_id, survey_id, ssid, bssid, rssi_dbm,
			data_rate_mbps, roaming_event, previous_bssid, roam_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`); err != nil {
		return nil, fmt.Errorf("prepare active sample insert: %w", err)
	}
	if w.passive, err = tx.PrepareContext(ctx, `
		INSERT INTO samples (survey_id, point_id, ssid, bssid, signal_dbm, channel,
			frequency_mhz, security, channel_width, noise_dbm, snr, ht_mode, is_dfs, last_seen)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`); err != nil {
		return nil, fmt.Errorf("prepare sample insert: %w", err)
	}
	return w, nil
}

func (w *pointWriter) close() {
	for _, stmt := range []*sql.Stmt{w.point, w.passive, w.active, w.throughput} {
		if stmt != nil {
			_ = stmt.Close()
		}
	}
}

func (w *pointWriter) insert(ctx context.Context, floorID string, p *SamplePoint) error {
	kind, passive, active, tput := classifySample(p.SampleData)
	var failure string
	if p.Failed != nil {
		// The kind comes from the attempt, not from classifySample: a failed
		// point has no payload to classify, and the default would file a
		// failed throughput test as a passive scan.
		kind, failure = p.Failed.Kind, p.Failed.Reason
		passive, active, tput = nil, nil, nil
	}
	receiver, err := w.receiver(ctx, p.Receiver)
	if err != nil {
		return err
	}
	res, err := w.point.ExecContext(ctx,
		floorID, w.surveyID, p.X, p.Y, p.Timestamp.UTC().Format(rfc3339Nano), kind,
		boolToInt(p.Interpolated), failure, receiver, p.Proven,
	)
	if err != nil {
		return fmt.Errorf("insert point: %w", err)
	}
	pointID, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("point id: %w", err)
	}

	if tput != nil {
		if _, err := w.throughput.ExecContext(ctx,
			pointID, w.surveyID, tput.SSID, tput.BSSID, tput.RSSI,
			tput.DownloadMbps, tput.UploadMbps, tput.Latency, tput.Jitter, tput.PacketLoss,
		); err != nil {
			return fmt.Errorf("insert throughput sample: %w", err)
		}
	}

	if active != nil {
		if _, err := w.active.ExecContext(ctx,
			pointID, w.surveyID, active.SSID, active.BSSID, active.RSSI,
			active.DataRate, boolToInt(active.RoamingEvent), active.PreviousBSSID,
			active.RoamCount,
		); err != nil {
			return fmt.Errorf("insert active sample: %w", err)
		}
	}

	if passive == nil {
		return nil
	}
	for _, n := range passive.Networks {
		if n == nil {
			continue
		}
		if _, err := w.passive.ExecContext(ctx,
			w.surveyID, pointID, n.SSID, n.BSSID, n.Signal, n.Channel, n.Frequency,
			n.Security, n.ChannelWidth, n.NoiseFloor, n.SNR, n.HTMode, boolToInt(n.IsDFS),
			n.LastSeen.UTC().Format(rfc3339Nano),
		); err != nil {
			return fmt.Errorf("insert sample: %w", err)
		}
	}
	return nil
}

// receiver is the row of r in this survey, made if there is none; NULL for nil.
func (w *pointWriter) receiver(ctx context.Context, r *wifi.Receiver) (id sql.NullInt64, err error) {
	if r == nil {
		return id, nil
	}
	if known, ok := w.receivers[*r]; ok {
		return sql.NullInt64{Int64: known, Valid: true}, nil
	}
	values := []any{w.surveyID, r.Name, r.Model, r.Mode, r.Driver, r.DriverVersion, r.Firmware, r.HardwareAddr}
	if _, err = w.tx.ExecContext(ctx, `
		INSERT INTO receivers (survey_id, name, model, mode, driver, driver_version, firmware, hardware_addr)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, values...); err != nil {
		return id, fmt.Errorf("insert receiver: %w", err)
	}
	if err = w.tx.QueryRowContext(ctx, `
		SELECT id FROM receivers WHERE survey_id = ? AND name = ? AND model = ? AND mode = ?
			AND driver = ? AND driver_version = ? AND firmware = ? AND hardware_addr = ?`, values...).Scan(&id); err != nil {
		return id, fmt.Errorf("find receiver: %w", err)
	}
	w.receivers[*r] = id.Int64
	return id, nil
}

// classifySample names the sample union arm and returns the passive payload
// when that is what it is. SampleData is `any` on the wire because a point
// carries one of three shapes; the schema records which.
func classifySample(data any) (string, *PassiveSample, *ActiveSample, *ThroughputSample) {
	switch v := data.(type) {
	case *PassiveSample:
		return "passive", v, nil, nil
	case PassiveSample:
		return "passive", &v, nil, nil
	case *ActiveSample:
		return "active", nil, v, nil
	case ActiveSample:
		return "active", nil, &v, nil
	case *ThroughputSample:
		return "throughput", nil, nil, v
	case ThroughputSample:
		return "throughput", nil, nil, &v
	}
	// JSON-decoded samples arrive as map[string]any. Re-decode rather than
	// guess: a point whose kind we cannot name would violate the CHECK, and a
	// silent "passive" default would put active data in a passive column.
	if m, ok := data.(map[string]any); ok {
		if _, hasNetworks := m["networks"]; hasNetworks {
			var ps PassiveSample
			if raw, err := json.Marshal(m); err == nil {
				if json.Unmarshal(raw, &ps) == nil {
					return "passive", &ps, nil, nil
				}
			}
		}
		if _, hasDownload := m["downloadMbps"]; hasDownload {
			var ts ThroughputSample
			if raw, err := json.Marshal(m); err == nil {
				if json.Unmarshal(raw, &ts) == nil {
					return "throughput", nil, nil, &ts
				}
			}
		}
		var as ActiveSample
		if raw, err := json.Marshal(m); err == nil {
			if json.Unmarshal(raw, &as) == nil {
				return "active", nil, &as, nil
			}
		}
		return "active", nil, nil, nil
	}
	return "passive", nil, nil, nil
}

// LoadSurveys reads every survey into the in-memory map.
func (m *Manager) LoadSurveys() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ctx := context.Background()
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, description, survey_type, status, COALESCE(active_floor_id,''),
			interface, iperf_server, test_duration, created_at, updated_at
		FROM surveys ORDER BY created_at`)
	if err != nil {
		return fmt.Errorf("list surveys: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var loaded []*Survey
	for rows.Next() {
		var s Survey
		var st, status, created, updated string
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &st, &status, &s.ActiveFloorID,
			&s.Interface, &s.IperfServer, &s.TestDuration, &created, &updated); err != nil {
			return fmt.Errorf("scan survey: %w", err)
		}
		s.SurveyType, s.Status = Type(st), Status(status)
		s.CreatedAt, _ = time.Parse(rfc3339Nano, created)
		s.UpdatedAt, _ = time.Parse(rfc3339Nano, updated)
		loaded = append(loaded, &s)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate surveys: %w", err)
	}

	for _, s := range loaded {
		if err := m.loadFloors(ctx, s); err != nil {
			return err
		}
		if err := m.loadCriteria(ctx, s); err != nil {
			return err
		}
		m.surveys[s.ID] = s
	}
	return nil
}

func (m *Manager) loadFloors(ctx context.Context, s *Survey) error {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, level, created_at, updated_at, fp_width, fp_height, fp_scale_m, fp_image
		FROM floors WHERE survey_id = ? ORDER BY level`, s.ID)
	if err != nil {
		return fmt.Errorf("list floors: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var f Floor
		var created, updated string
		var w, h sql.NullInt64
		var scale sql.NullFloat64
		var img sql.NullString
		if err := rows.Scan(&f.ID, &f.Name, &f.Level, &created, &updated,
			&w, &h, &scale, &img); err != nil {
			return fmt.Errorf("scan floor: %w", err)
		}
		f.CreatedAt, _ = time.Parse(rfc3339Nano, created)
		f.UpdatedAt, _ = time.Parse(rfc3339Nano, updated)
		if w.Valid && h.Valid {
			f.FloorPlan = &FloorPlan{
				Width: int(w.Int64), Height: int(h.Int64),
				ScaleM: scale.Float64, ImageData: img.String,
			}
		}
		s.Floors = append(s.Floors, &f)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate floors: %w", err)
	}
	receivers, err := m.loadReceivers(ctx, s.ID)
	if err != nil {
		return err
	}
	for _, f := range s.Floors {
		if err := m.loadPoints(ctx, f, receivers); err != nil {
			return err
		}
		if err := m.loadPlacements(ctx, f); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) loadPlacements(ctx context.Context, f *Floor) error {
	aps, err := m.db.QueryContext(ctx, `
		SELECT placement_id, x, y, label, bssid, vendor, notes, imported, tx_power_dbm, band
		FROM ap_placements WHERE floor_id = ? ORDER BY id`, f.ID)
	if err != nil {
		return fmt.Errorf("list AP placements: %w", err)
	}
	defer func() { _ = aps.Close() }()
	for aps.Next() {
		var ap APLocation
		var imported int
		var power sql.NullFloat64
		if err := aps.Scan(&ap.ID, &ap.X, &ap.Y, &ap.Label, &ap.BSSID, &ap.Vendor, &ap.Notes,
			&imported, &power, &ap.Band); err != nil {
			return fmt.Errorf("scan AP placement: %w", err)
		}
		ap.Imported = imported == 1
		if power.Valid {
			ap.TxPowerDBm = &power.Float64
		}
		f.APLocations = append(f.APLocations, ap)
	}
	if err := aps.Err(); err != nil {
		return fmt.Errorf("iterate AP placements: %w", err)
	}

	clients, err := m.db.QueryContext(ctx, `
		SELECT placement_id, x, y, label, mac, imported
		FROM client_placements WHERE floor_id = ? ORDER BY id`, f.ID)
	if err != nil {
		return fmt.Errorf("list client placements: %w", err)
	}
	defer func() { _ = clients.Close() }()
	for clients.Next() {
		var c ClientLocation
		var imported int
		if err := clients.Scan(&c.ID, &c.X, &c.Y, &c.Label, &c.MAC, &imported); err != nil {
			return fmt.Errorf("scan client placement: %w", err)
		}
		c.Imported = imported == 1
		f.ClientLocations = append(f.ClientLocations, c)
	}
	if err := clients.Err(); err != nil {
		return fmt.Errorf("iterate client placements: %w", err)
	}
	return nil
}

func (m *Manager) loadReceivers(ctx context.Context, surveyID string) (map[int64]*wifi.Receiver, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name, model, mode, driver, driver_version, firmware, hardware_addr
		FROM receivers WHERE survey_id = ?`, surveyID)
	if err != nil {
		return nil, fmt.Errorf("list receivers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	receivers := map[int64]*wifi.Receiver{}
	for rows.Next() {
		var id int64
		var r wifi.Receiver
		if err := rows.Scan(&id, &r.Name, &r.Model, &r.Mode, &r.Driver, &r.DriverVersion,
			&r.Firmware, &r.HardwareAddr); err != nil {
			return nil, fmt.Errorf("scan receiver: %w", err)
		}
		receivers[id] = &r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate receivers: %w", err)
	}
	return receivers, nil
}

func (m *Manager) loadPoints(ctx context.Context, f *Floor, receivers map[int64]*wifi.Receiver) error {
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, x, y, recorded_at, sample_kind, interpolated, failure, receiver_id, proven_bands
		FROM survey_points WHERE floor_id = ? ORDER BY id`, f.ID)
	if err != nil {
		return fmt.Errorf("list points: %w", err)
	}
	defer func() { _ = rows.Close() }()

	type pending struct {
		point *SamplePoint
		id    int64
		kind  string
		ps    *PassiveSample
	}
	var todo []pending
	for rows.Next() {
		var id int64
		var p SamplePoint
		var recorded, kind, failure string
		var interpolated int
		var receiver sql.NullInt64
		if err := rows.Scan(&id, &p.X, &p.Y, &recorded, &kind, &interpolated, &failure, &receiver,
			&p.Proven); err != nil {
			return fmt.Errorf("scan point: %w", err)
		}
		p.Interpolated = interpolated != 0
		p.Receiver = receivers[receiver.Int64]
		p.Timestamp, _ = time.Parse(rfc3339Nano, recorded)
		if failure != "" {
			// No payload table is read for an attempt: there is none, and the
			// kind names what was tried rather than what was stored.
			p.Failed = &Attempt{Kind: kind, Reason: failure}
			todo = append(todo, pending{point: &p, id: id, kind: kind})
			continue
		}
		var ps *PassiveSample
		if kind == "active" {
			act, actErr := m.loadActiveSample(ctx, id)
			if actErr != nil {
				return actErr
			}
			if act != nil {
				p.SampleData = act
			}
		}
		if kind == "throughput" {
			tput, tputErr := m.loadThroughputSample(ctx, id)
			if tputErr != nil {
				return tputErr
			}
			if tput != nil {
				p.SampleData = tput
			}
		}
		if kind == "passive" {
			ps = &PassiveSample{}
			p.SampleData = ps
		}
		todo = append(todo, pending{point: &p, id: id, kind: kind, ps: ps})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate points: %w", err)
	}
	for _, t := range todo {
		if t.ps != nil {
			nets, err := m.loadSamples(ctx, t.id)
			if err != nil {
				return err
			}
			t.ps.Networks = nets
			t.ps.CalculateAggregations()
		}
		f.Samples = append(f.Samples, t.point)
	}
	return nil
}

func (m *Manager) loadSamples(ctx context.Context, pointID int64) ([]*wifi.ScannedNetwork, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT ssid, bssid, signal_dbm, channel, frequency_mhz, security, channel_width,
			noise_dbm, snr, ht_mode, is_dfs, last_seen
		FROM samples WHERE point_id = ? ORDER BY id`, pointID)
	if err != nil {
		return nil, fmt.Errorf("list samples: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []*wifi.ScannedNetwork
	for rows.Next() {
		var n wifi.ScannedNetwork
		var dfs int
		var lastSeen string
		if err := rows.Scan(&n.SSID, &n.BSSID, &n.Signal, &n.Channel, &n.Frequency,
			&n.Security, &n.ChannelWidth, &n.NoiseFloor, &n.SNR, &n.HTMode,
			&dfs, &lastSeen); err != nil {
			return nil, fmt.Errorf("scan sample: %w", err)
		}
		n.IsDFS = dfs == 1
		n.LastSeen, _ = time.Parse(rfc3339Nano, lastSeen)
		out = append(out, &n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate samples: %w", err)
	}
	return out, nil
}

// loadActiveSample reads the association recorded at an active point.
func (m *Manager) loadActiveSample(ctx context.Context, pointID int64) (*ActiveSample, error) {
	var a ActiveSample
	var roaming int
	err := m.db.QueryRowContext(ctx, `
		SELECT ssid, bssid, rssi_dbm, data_rate_mbps, roaming_event, previous_bssid, roam_count
		FROM active_samples WHERE point_id = ?`, pointID).
		Scan(&a.SSID, &a.BSSID, &a.RSSI, &a.DataRate, &roaming, &a.PreviousBSSID, &a.RoamCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load active sample: %w", err)
	}
	a.RoamingEvent = roaming == 1
	return &a, nil
}

// loadThroughputSample reads one point's active measurement.
func (m *Manager) loadThroughputSample(ctx context.Context, pointID int64) (*ThroughputSample, error) {
	var t ThroughputSample
	err := m.db.QueryRowContext(ctx, `
		SELECT ssid, bssid, rssi_dbm, download_mbps, upload_mbps,
			latency_ms, jitter_ms, packet_loss_pct
		FROM throughput_samples WHERE point_id = ?`, pointID).
		Scan(&t.SSID, &t.BSSID, &t.RSSI, &t.DownloadMbps, &t.UploadMbps,
			&t.Latency, &t.Jitter, &t.PacketLoss)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load throughput sample: %w", err)
	}
	return &t, nil
}

func (m *Manager) loadCriteria(ctx context.Context, s *Survey) error {
	rows, err := m.db.QueryContext(ctx, `
		SELECT option, name, limit_val, suffix, enabled, mode, ap_count, imported
		FROM pass_fail_criteria WHERE survey_id = ? ORDER BY id`, s.ID)
	if err != nil {
		return fmt.Errorf("list criteria: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var c PassFailCriterion
		var enabled, imported int
		if err := rows.Scan(&c.Option, &c.Name, &c.Limit, &c.Suffix, &enabled, &c.Mode,
			&c.APCount, &imported); err != nil {
			return fmt.Errorf("scan criteria: %w", err)
		}
		c.Enabled, c.Imported = enabled == 1, imported == 1
		s.PassFailCriteria = append(s.PassFailCriteria, c)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate criteria: %w", err)
	}
	return nil
}

// deleteSurveyRow removes a survey; children go with it via ON DELETE CASCADE.
func (m *Manager) deleteSurveyRow(id string) error {
	res, err := m.db.ExecContext(context.Background(), `DELETE FROM surveys WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete survey: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrSurveyNotFound
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// appendPoints writes new points and their observations in one transaction,
// and touches the survey's and floor's updated_at.
//
// It exists because persistSurvey rewrites the whole survey, and a walk adds
// points as it goes: rewriting every prior point on each addition makes an
// import quadratic. A live walk passes one point; an import passes a batch, so
// it pays one commit per batch rather than one per point.
//
// THE CALLER MUST HOLD m.mu, on the same terms as persistSurvey.
func (m *Manager) appendPoints(surveyID, floorID string, at time.Time, ps []*SamplePoint) error {
	ctx := context.Background()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin append: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	points, err := newPointWriter(ctx, tx, surveyID)
	if err != nil {
		return err
	}
	defer points.close()
	for _, p := range ps {
		if err := points.insert(ctx, floorID, p); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE surveys SET updated_at = ? WHERE id = ?`,
		at.UTC().Format(rfc3339Nano), surveyID); err != nil {
		return fmt.Errorf("touch survey: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE floors SET updated_at = ? WHERE id = ?`,
		at.UTC().Format(rfc3339Nano), floorID); err != nil {
		return fmt.Errorf("touch floor: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit append: %w", err)
	}
	return nil
}

// persistStatus writes a status change. A transition touches one row, and
// persistSurvey would rewrite every point the survey holds: closing a
// 100k-point import that way rewrote all 100k (#683).
//
// THE CALLER MUST HOLD m.mu, on the same terms as persistSurvey.
func (m *Manager) persistStatus(s *Survey) error {
	if _, err := m.db.ExecContext(context.Background(),
		`UPDATE surveys SET status = ?, updated_at = ? WHERE id = ?`,
		string(s.Status), s.UpdatedAt.UTC().Format(rfc3339Nano), s.ID); err != nil {
		return fmt.Errorf("write survey status: %w", err)
	}
	return nil
}
