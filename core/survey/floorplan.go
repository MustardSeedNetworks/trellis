// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"math"
	"time"

	// Registered for their decoders: SetFloorPlan reads a plan's real
	// dimensions out of the image rather than trusting what an uploader says
	// they are.
	_ "image/jpeg"
	_ "image/png"
)

// ErrNoFloorPlan means the floor has no plan, so there is nothing for a
// calibration's two points to be points on.
var ErrNoFloorPlan = errors.New("survey: floor has no plan")

// maxFloorPlanBytes bounds one upload. A building plan exported from a CAD tool
// runs to a few megabytes; a hundred times that is not a plan, and the image is
// held in memory to decode and stored base64-encoded, so the cap is what keeps
// one bad upload from being the daemon's memory ceiling.
const maxFloorPlanBytes = 32 << 20

// maxFloorPlanPixels bounds the DECODED size, which the byte cap above cannot
// see: a PNG's compressed size is unrelated to its decoded size, so a 3 MiB
// upload can declare a 20000x20000 canvas and cost 1.5 GiB the moment anything
// draws over it (heatmap.go's image.Decode). Bytes bound what is stored;
// pixels bound what is allocated.
//
// 64 Mpx against a measured corpus: across the 58 real AirMapper archives the
// largest floor plan is 4096x3168 (12.98 Mpx) and the median is 1.36 Mpx, so
// this leaves roughly five times headroom over the largest plan anyone has
// actually surveyed while capping a worst-case decode at ~256 MiB.
const maxFloorPlanPixels = 64 << 20

// checkFloorPlanPixels refuses an image whose declared dimensions would make
// decoding it a memory event. It reads a header that DecodeConfig has already
// parsed, so it costs nothing and — the point — runs before any full decode.
func checkFloorPlanPixels(width, height int) error {
	if width <= 0 || height <= 0 {
		return nil // dimension validity is the caller's own check
	}
	if pixels := int64(width) * int64(height); pixels > maxFloorPlanPixels {
		return &InputError{Reason: ErrPlanTooManyPixels, Values: map[string]any{
			"width": width, "height": height, "limit": maxFloorPlanPixels >> 20}}
	}
	return nil
}

// SetFloorPlan stores an image as a floor's plan.
//
// The dimensions come from decoding the image, not from the caller. Every
// stored point's position is in this pixel space — a walk, an import, a
// heatmap — so a claimed size that did not match the file would put the whole
// survey in the wrong place, silently and only visibly once someone looked at
// a map.
//
// The scale is not touched. A new plan of the same building at a different
// resolution needs recalibrating, and quietly carrying the old metres-per-pixel
// across would report distances that are wrong by exactly the ratio nobody
// noticed.
func (m *Manager) SetFloorPlan(surveyID, floorID string, imageData []byte) error {
	if len(imageData) == 0 {
		return ErrPlanEmpty
	}
	if len(imageData) > maxFloorPlanBytes {
		return &InputError{Reason: ErrPlanTooLarge, Values: map[string]any{"limit": maxFloorPlanBytes >> 20}}
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(imageData))
	if err != nil {
		// Stored anyway, it would be served to a browser that renders nothing:
		// a plan that silently is not there.
		return &InputError{Reason: ErrPlanUnread, Cause: err}
	}
	if config.Width <= 0 || config.Height <= 0 {
		return ErrPlanUnread
	}
	if err := checkFloorPlanPixels(config.Width, config.Height); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	s, floor, err := m.floorOf(surveyID, floorID)
	if err != nil {
		return err
	}

	scale := 0.0
	if floor.FloorPlan != nil {
		scale = floor.FloorPlan.ScaleM
	}
	if floor.FloorPlan != nil && (floor.FloorPlan.Width != config.Width ||
		floor.FloorPlan.Height != config.Height) {
		// A different-sized plan is a different pixel space, and the old scale
		// does not describe it.
		scale = 0

		// Neither do the measurements. Every stored sample is a pixel
		// coordinate on the plan it was walked against, so accepting this
		// would leave the points where they were while the building underneath
		// them moved — a map that looks right and is not. Reprojecting them is
		// not an option either: a replacement plan is rarely a pure scale of
		// the old one, so any transform would be a guess presented as a
		// measurement. The operator decides instead, with the count in hand.
		if n := len(floor.Samples); n > 0 {
			return fmt.Errorf("%w: %d %s on this floor were taken against a %dx%d plan, not %dx%d",
				ErrPlanWouldStrandSamples, n, pluralSamples(n),
				floor.FloorPlan.Width, floor.FloorPlan.Height, config.Width, config.Height)
		}
	}

	floor.FloorPlan = storedPlan(imageData, config, scale)
	floor.UpdatedAt = time.Now()
	s.UpdatedAt = floor.UpdatedAt
	return m.persistSurvey(s)
}

// storedPlan is the one form a plan is kept in, uploaded or imported: walks
// share a map only if their plans are equal.
func storedPlan(file []byte, config image.Config, scaleM float64) *FloorPlan {
	return &FloorPlan{
		ImageData: base64.StdEncoding.EncodeToString(file),
		Width:     config.Width,
		Height:    config.Height,
		ScaleM:    scaleM,
	}
}

// pluralSamples keeps the refusal readable when a floor holds exactly one.
func pluralSamples(n int) string {
	if n == 1 {
		return "measurement"
	}
	return "measurements"
}

// CalibrateFloorPlan sets how many metres a pixel of the plan is, from two
// points the operator marked and the real distance between them.
//
// Two points and a tape measure is the only calibration that needs nothing but
// the operator: a plan carries no scale of its own, and one exported at an
// arbitrary resolution has no relationship to the building until somebody says
// what one of its lines is.
//
// The distance is the straight line between the points, diagonals included: an
// operator marking a wall that runs across the plan means the length of the
// wall, not of its shadow on an axis.
func (m *Manager) CalibrateFloorPlan(
	surveyID, floorID string,
	from, to Position,
	metres float64,
) error {
	if metres <= 0 || math.IsNaN(metres) || math.IsInf(metres, 0) {
		return fmt.Errorf("%w, not %v", ErrCalibrationDistance, metres)
	}

	pixels := math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y))
	if pixels == 0 {
		return ErrCalibrationSamePoints
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	s, floor, err := m.floorOf(surveyID, floorID)
	if err != nil {
		return err
	}
	if floor.FloorPlan == nil {
		return fmt.Errorf("%w: %s", ErrNoFloorPlan, floorID)
	}

	floor.FloorPlan.ScaleM = metres / pixels
	floor.UpdatedAt = time.Now()
	s.UpdatedAt = floor.UpdatedAt
	return m.persistSurvey(s)
}

// floorOf resolves a survey and one of its floors. The caller holds m.mu.
func (m *Manager) floorOf(surveyID, floorID string) (*Survey, *Floor, error) {
	s, exists := m.surveys[surveyID]
	if !exists {
		return nil, nil, fmt.Errorf("%w: %s", ErrSurveyNotFound, surveyID)
	}
	floor := s.GetFloorByID(floorID)
	if floor == nil {
		return nil, nil, fmt.Errorf("%w: %s", ErrFloorNotFound, floorID)
	}
	return s, floor, nil
}
