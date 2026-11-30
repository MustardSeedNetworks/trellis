// SPDX-License-Identifier: BUSL-1.1

package survey

import "errors"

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
)
