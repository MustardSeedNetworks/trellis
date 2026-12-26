// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // register JPEG decoder for DecodeConfig
	_ "image/png"  // register PNG decoder for DecodeConfig
	"math"
	"slices"

	"github.com/google/uuid"
)

// ImportAirMapper parses an AirMapper (.amp) archive, builds a survey from its
// floor plan and imported placements, persists it, and returns it.
//
// This is a single core operation on purpose. In Seed the import was
// orchestrated by the frontend across three API round-trips (parse, then
// UpdateFloorPlan, then UpdateImportedData); pulling it into one testable core
// method means the import logic lives where it can be verified, and Trellis's
// API/UI call one thing instead of re-implementing the choreography.
func (m *Manager) ImportAirMapper(name string, data []byte) (*Survey, error) {
	ampFile, err := ParseAirMapperFile(data)
	if err != nil {
		return nil, fmt.Errorf("parse AirMapper file: %w", err)
	}
	result, err := ampFile.ToImportResult()
	if err != nil {
		return nil, fmt.Errorf("process AirMapper file: %w", err)
	}
	if len(ampFile.FloorPlan) == 0 {
		return nil, ErrArchiveHasNoPlan
	}

	// Floor-plan pixel dimensions come from the image itself; the calibration
	// only carries meters-per-pixel. DecodeConfig reads just the header.
	cfg, _, err := image.DecodeConfig(bytes.NewReader(ampFile.FloorPlan))
	if err != nil {
		return nil, &InputError{Reason: ErrArchivePlanUnread, Cause: err}
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, ErrArchivePlanUnread
	}
	// An archive is an untrusted file from outside the product, so it gets the
	// same pixel bound an operator's own upload does.
	if err := checkFloorPlanPixels(cfg.Width, cfg.Height); err != nil {
		return nil, err
	}

	// Read before the survey is created, so that a refused file leaves none.
	points, err := ParseSurveyResult(ampFile.SurveyResult)
	if err != nil {
		return nil, err
	}

	svy, err := m.CreateSurvey(name, "Imported from AirMapper", "", TypePassive)
	if err != nil {
		return nil, err
	}

	if err := m.UpdateFloorPlan(svy.ID, &FloorPlan{
		ImageData: result.FloorPlanImage, // base64 data URL, for display
		Width:     cfg.Width,
		Height:    cfg.Height,
		ScaleM:    result.Calibration.ScaleM,
	}); err != nil {
		return nil, err
	}

	// An archive holds one plan, and the new survey's one floor carries it.
	if err := m.UpdateImportedData(svy.ID, ImportedDataUpdate{
		FloorID:          svy.ActiveFloorID,
		APLocations:      importedAPLocations(result.APLocations),
		PassFailCriteria: importedPassFailCriteria(result.PassFailCriteria),
	}); err != nil {
		return nil, err
	}

	// The measurements. Until this landed, an import produced a floor plan
	// with nothing on it: the parser read the .serial metadata and the image
	// and dropped every observation, which for the reference corpus meant
	// discarding 113,551 of them across twelve files.
	if err := m.importMeasurements(svy.ID, points); err != nil {
		return nil, err
	}

	return m.GetSurvey(svy.ID)
}

// importMeasurements records each walk position with everything observed from it.
//
// An archive with no measurement member is not an error: AirMapper writes one
// only once a walk has produced data, so a plan-only export is a legitimate
// thing to import. The survey simply arrives empty.
func (m *Manager) importMeasurements(surveyID string, points []SurveyPointRecord) error {
	if len(points) == 0 {
		return nil
	}

	// AddSample requires a survey in progress; an import is a completed walk,
	// so it is moved through that state rather than around it — the status
	// machine stays the single description of what a survey is doing.
	if err := m.StartSurvey(surveyID); err != nil {
		return fmt.Errorf("open survey for import: %w", err)
	}
	samples := make([]*SamplePoint, 0, len(points))
	for _, p := range points {
		// A point carries one kind or the other, never both: AirMapper writes
		// passive observations and the active association as different fields.
		var sample any
		switch {
		case len(p.Networks) > 0:
			sample = &PassiveSample{Networks: p.Networks}
		case p.Active != nil:
			sample = p.Active
		default:
			// A walk position with no usable measurement. Recording it as an
			// empty passive sample keeps the path — where the surveyor stood
			// is information even when the radio returned nothing.
			sample = &PassiveSample{}
		}
		samples = append(samples, newSamplePoint(p.X, p.Y, sample))
	}
	if err := m.recordImported(surveyID, samples); err != nil {
		return err
	}
	if err := m.CompleteSurvey(surveyID); err != nil {
		return fmt.Errorf("close imported survey: %w", err)
	}
	return nil
}

// importBatch is how many points one import transaction writes. The write
// holds m.mu, which every other survey waits on; at the measured store rate a
// batch this size holds it for well under a second, and the commit it pays is
// already a negligible share of the batch.
const importBatch = 1000

// recordImported stores a completed walk's points, a batch per transaction.
func (m *Manager) recordImported(surveyID string, samples []*SamplePoint) error {
	for batch := range slices.Chunk(samples, importBatch) {
		m.mu.Lock()
		err := m.appendSamples(surveyID, batch)
		m.mu.Unlock()
		if err != nil {
			return fmt.Errorf("record imported points: %w", err)
		}
	}
	return nil
}

// importedAPLocations maps AirMapper AP placements onto the survey domain type,
// assigning stable IDs and marking them imported. Pixel coordinates are rounded
// from the AirMapper float positions.
func importedAPLocations(in []APLocationData) []APLocation {
	if len(in) == 0 {
		return nil
	}
	out := make([]APLocation, 0, len(in))
	for _, ap := range in {
		if math.Abs(ap.X) > math.MaxInt32 || math.Abs(ap.Y) > math.MaxInt32 {
			continue // no place on any plan
		}
		out = append(out, APLocation{
			ID:       uuid.New().String(),
			X:        roundToInt(ap.X),
			Y:        roundToInt(ap.Y),
			Label:    ap.Label,
			BSSID:    ap.BSSID,
			Vendor:   ap.Vendor,
			Imported: true,
		})
	}
	return out
}

// importedPassFailCriteria maps AirMapper insites limits onto the survey's
// pass/fail criteria.
func importedPassFailCriteria(in []InsitesLimit) []PassFailCriterion {
	if len(in) == 0 {
		return nil
	}
	out := make([]PassFailCriterion, 0, len(in))
	for _, l := range in {
		out = append(out, PassFailCriterion{
			Option:   l.Option,
			Name:     l.Name,
			Limit:    l.Limit,
			Suffix:   l.Suffix,
			Enabled:  l.Enabled,
			Mode:     l.Mode,
			APCount:  l.AP,
			Imported: true,
		})
	}
	return out
}

func roundToInt(v float64) int {
	return int(math.Round(v))
}
