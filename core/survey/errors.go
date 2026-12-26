// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// InputError is a file or a value from outside that the engine refuses. Reason
// is a sentinel; Values say where the fault is or which limit applies, and never
// hold what the file says.
type InputError struct {
	Reason error
	Values map[string]any
	Cause  error
}

func (e *InputError) Error() string {
	text := e.Reason.Error()
	for _, name := range slices.Sorted(maps.Keys(e.Values)) {
		text += fmt.Sprintf(" (%s: %v)", name, e.Values[name])
	}
	if e.Cause != nil {
		text += ": " + e.Cause.Error()
	}
	return text
}

// Unwrap makes errors.Is find the reason and the cause.
func (e *InputError) Unwrap() []error { return []error{e.Reason, e.Cause} }

// Sentinel errors the manager returns so callers can classify failures with
// errors.Is rather than matching on message text. The API layer gives each
// one its operator's sentence and next step.
var (
	// ErrSurveyNotFound is returned when no survey exists for the given ID.
	ErrSurveyNotFound = errors.New("survey not found")
	// ErrFloorNotFound is returned when no floor exists for the given ID.
	ErrFloorNotFound = errors.New("floor not found")
	// ErrArchiveEntryTooLarge is returned when an entry in an imported archive
	// inflates past maxArchiveEntryBytes. The transport bounds the compressed
	// message; this bounds what one member is allowed to become.
	ErrArchiveEntryTooLarge = errors.New("archive entry exceeds the inflated size limit")
	// ErrPlanWouldStrandSamples is returned when a floor plan of different
	// dimensions is uploaded over a floor that already holds measurements. A
	// sample's position is a pixel coordinate on the plan it was taken
	// against, so a new pixel space silently moves every one of them.
	ErrPlanWouldStrandSamples = errors.New("replacing the floor plan would strand the measurements taken on it")
	// ErrLastFloor is returned when the only floor of a survey is deleted. A
	// survey collects onto a floor, so one without any has nowhere to put the
	// next reading.
	ErrLastFloor = errors.New("cannot delete the last floor of a survey")
	// ErrFloorNameEmpty is returned when a floor is created or renamed with a
	// blank name. Floors are listed and picked by name, and a blank one is a
	// row nothing can identify.
	ErrFloorNameEmpty = errors.New("floor name is required")
	// ErrMetricUnmeasured is returned when a floor holds samples and none of
	// them carries the requested metric: a walk on a radio that reports no
	// noise figure has signal and no SNR. It is a fact about the survey, not a
	// fault in the request, and a floor with no samples at all does not
	// return it.
	ErrMetricUnmeasured = errors.New("the survey did not measure this metric")
	// ErrBSSIDNotHeard is returned when a per-AP view names an access point
	// no point on the floor heard. An empty map would read as "this AP covers
	// nothing here", which is a claim about the AP rather than about the
	// request.
	ErrBSSIDNotHeard = errors.New("no point on this floor heard the access point")
	// ErrAlreadyInProgress is returned when a survey that is already being
	// walked is started again.
	ErrAlreadyInProgress = errors.New("survey already in progress")
	// ErrNoActiveFloor is returned when a reading has no floor to land on.
	ErrNoActiveFloor = errors.New("survey has no floor to record on")
	// ErrNothingToDraw is returned for a layer of a floor with neither a plan
	// nor a reading to draw it from.
	ErrNothingToDraw = errors.New("nothing to draw for this layer")
)

// What an imported file can have wrong with it.
var (
	ErrNotAirMapper       = errors.New("not an AirMapper archive")
	ErrArchiveHasNoPlan   = errors.New("no floor plan image in the archive")
	ErrArchivePlanUnread  = errors.New("the archive's floor plan is not a PNG or JPEG image")
	ErrArchivePartUnread  = errors.New("a part of the archive cannot be read")
	ErrArchivePartDamaged = errors.New("a part of the archive is damaged")
	ErrNotAirMagnet       = errors.New("not an AirMagnet survey export")
	ErrAirMagnetCutOff    = errors.New("the AirMagnet file ends in the middle of a character")
	ErrAirMagnetTooLarge  = errors.New("the AirMagnet file is too large")
	ErrAirMagnetTooLong   = errors.New("the AirMagnet file has too many rows")
	ErrAirMagnetNoType    = errors.New("the AirMagnet file declares no survey type")
	ErrAirMagnetPlanner   = errors.New("a virtual (planner) survey, not a measured walk")
	ErrAirMagnetNoHeader  = errors.New("the AirMagnet file has no column header")
	ErrAirMagnetNoColumn  = errors.New("the AirMagnet file lacks a column")
	ErrAirMagnetTooFar    = errors.New("the AirMagnet file has a point too far out to draw")
)

// What a floor plan or its calibration can have wrong with it.
var (
	ErrPlanEmpty             = errors.New("the floor plan is empty")
	ErrPlanTooLarge          = errors.New("the floor plan is too large")
	ErrPlanUnread            = errors.New("the floor plan is not a PNG or JPEG image")
	ErrPlanTooManyPixels     = errors.New("the floor plan has too many pixels")
	ErrCalibrationDistance   = errors.New("the calibration distance must be positive")
	ErrCalibrationSamePoints = errors.New("calibration needs two different points")
)
