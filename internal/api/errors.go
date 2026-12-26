// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"
	"github.com/MustardSeedNetworks/roots/pkg/update"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/throughput"
)

// missing is the error for a request that left out an identifier the client
// always sends. The operator cannot type these, so the next step is the one
// that gets a fresh client.
func missing(field string) *apierr.Error {
	return apierr.Invalid(field,
		"The request did not say which item to act on ("+field+" is empty).",
		"Reload the page and retry.")
}

// domainError is how a sentinel from the engine reads to an operator.
type domainError struct {
	sentinel error
	code     apierr.Code
	message  string
	hint     string
}

// domainErrors is every engine condition an operator can act on. A wrapped
// sentinel keeps its detail (the ID, the value refused) in the log; the
// operator gets the sentence and the next step.
var domainErrors = []domainError{
	{survey.ErrSurveyNotFound, apierr.NotFound,
		"The survey does not exist. It may have been deleted.",
		"Go back to Surveys and pick it again."},
	{survey.ErrFloorNotFound, apierr.NotFound,
		"The floor does not exist. It may have been deleted.",
		"Reload the survey and pick the floor again."},
	{survey.ErrPlacementNotFound, apierr.NotFound,
		"The access point placement does not exist. It may have been deleted.",
		"Reload the floor and retry."},
	{survey.ErrCombinedMapNotFound, apierr.NotFound,
		"The combined map does not exist. It may have been deleted.",
		"Reload the page and pick a map again."},
	{survey.ErrCombinedMapNameEmpty, apierr.InvalidInput,
		"The combined map needs a name.",
		"Enter a name for the map, then save."},
	{survey.ErrNothingToCombine, apierr.Precondition,
		"A combined map needs at least two walks.",
		"Pick two or more walks of this floor."},
	{survey.ErrNoReadings, apierr.Precondition,
		"None of the map's walks has readings, so there is nothing to draw.",
		"Add a walk with readings to the map, or delete the map."},
	{survey.ErrDifferentPlans, apierr.Precondition,
		"The walks are not on the same floor plan.",
		"Pick walks whose floors have the same plan image."},
	{survey.ErrDifferentScales, apierr.Precondition,
		"The walks give the same floor plan a different scale.",
		"Correct the scale of one of the floors, then combine them."},
	{survey.ErrPredictedCombined, apierr.Precondition,
		"A combined map has no predicted layers.",
		"Pick a measured layer, or open the floor of a single survey."},
	{survey.ErrStaleEdit, apierr.Conflict,
		"This was changed in another window after you opened it, so your change was not saved.",
		"The current values are shown now. Check them, then make your change again."},
	{survey.ErrAlreadyInProgress, apierr.Conflict,
		"The survey is already in progress.",
		"Nothing to do: keep walking, or pause it first."},
	{survey.ErrNotWalking, apierr.Precondition,
		"The survey is not in progress, so it cannot record readings.",
		"Start or resume the survey, then retry."},
	{survey.ErrNoActiveFloor, apierr.Precondition,
		"The survey has no floor to record on.",
		"Add a floor to the survey, then retry."},
	{survey.ErrLastFloor, apierr.Precondition,
		"A survey must keep at least one floor, so the last one cannot be deleted.",
		"Add another floor first, or delete the whole survey."},
	{survey.ErrFloorNameEmpty, apierr.InvalidInput,
		"The floor needs a name.",
		"Enter a name for the floor, then save."},
	{survey.ErrNoFloorPlan, apierr.Precondition,
		"The floor has no plan yet.",
		"Upload a floor plan image for this floor, then retry."},
	{survey.ErrPlanWouldStrandSamples, apierr.Precondition,
		"Replacing the floor plan would strand the measurements taken on this floor: the new plan has different dimensions.",
		"Upload a plan with the same width and height, or add a new floor for the new plan."},
	{survey.ErrFloorUnscaled, apierr.Precondition,
		"The floor plan has no scale, so distances cannot be predicted.",
		"Calibrate the floor plan: mark two points and enter the distance between them."},
	{survey.ErrNoPlacements, apierr.Precondition,
		"No access point is placed on this floor in the selected band.",
		"Place an access point on the floor plan, or pick another band."},
	{survey.ErrNothingToCompare, apierr.Precondition,
		"No walked point heard any placed access point, so there is nothing to compare.",
		"Check that each placement's BSSID matches an access point the walk heard."},
	{survey.ErrMetricUnmeasured, apierr.Precondition,
		"This survey did not measure the selected metric.",
		"Pick a metric the walk measured, such as signal strength."},
	{survey.ErrBSSIDNotHeard, apierr.InvalidInput,
		"No point on this floor heard the selected access point.",
		"Pick an access point from the list for this floor."},
	{survey.ErrUnknownBand, apierr.InvalidInput,
		"The band is not one Trellis models.",
		"Pick 2.4 GHz, 5 GHz or 6 GHz."},
	{survey.ErrTxPowerRange, apierr.InvalidInput,
		"The transmit power is outside what a Wi-Fi radio can emit.",
		fmt.Sprintf("Enter a transmit power between %d and %d dBm.", survey.MinTxPowerDBm, survey.MaxTxPowerDBm)},
	{survey.ErrPlacementOffPlan, apierr.InvalidInput,
		"The access point is outside the floor plan.",
		"Place it inside the plan's edges."},
	{survey.ErrInvalidTestDuration, apierr.InvalidInput,
		"The throughput test duration is out of range.",
		"Enter 0 for the default, or a duration the form allows."},
	{survey.ErrNoThroughputTarget, apierr.Precondition,
		"No iperf3 server is set for this survey.",
		"Enter the iperf3 server address in the survey's throughput settings."},
	{survey.ErrNoThroughputMeter, apierr.Precondition,
		"This daemon cannot measure throughput.",
		"Run Trellis on a host where iperf3 is installed."},
	{survey.ErrArchiveEntryTooLarge, apierr.InvalidInput,
		"The survey file holds an entry too large to import.",
		"Export the survey again, or split it into smaller files."},
	{throughput.ErrNotInstalled, apierr.Precondition,
		"The host running Trellis does not have iperf3 installed.",
		throughput.InstallHint(runtime.GOOS)},
	{throughput.ErrNoAddress, apierr.Precondition,
		"The Wi-Fi interface has no IP address, so no throughput test can run.",
		"Join the Wi-Fi network you are surveying, then retry."},
	{update.ErrRunLockHeld, apierr.Conflict,
		"Trellis is installing an update, so a walk cannot start now.",
		"Wait for the update to finish; Trellis restarts, and the walk can start then."},
	{survey.ErrNoScanner, apierr.Precondition,
		"This host has no Wi-Fi capture backend, so it cannot take readings.",
		"Import a survey file instead, or run Trellis on a host with a supported Wi-Fi adapter."},
	{capture.ErrUnsupported, apierr.Precondition,
		"Wi-Fi capture is not supported on this platform.",
		"Import a survey file instead, or run Trellis on macOS, Linux or Windows."},
	{capture.ErrNoInterface, apierr.InterfaceNotFound,
		"No Wi-Fi interface was found on this host.",
		"Turn Wi-Fi on, or connect a Wi-Fi adapter, then retry."},
	{capture.ErrScanAborted, apierr.Unavailable,
		"The Wi-Fi radio abandoned the scan before it finished, so nothing was recorded.",
		"Take the reading again. If it keeps happening, stop other programs that scan or roam on this adapter."},
	{capture.ErrPermission, apierr.PermissionDenied,
		"The operating system has not allowed Trellis to read Wi-Fi network names.",
		capture.PermissionRemedy},
}

// toAPIError turns an engine error into the error an operator is shown. A
// known sentinel gets its sentence; an OS condition gets the classifier's;
// anything else is returned unchanged, and the interceptor reports it as an
// internal fault with the cause in the log.
func toAPIError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := apierr.As(err); ok {
		return err
	}
	for _, d := range domainErrors {
		if errors.Is(err, d.sentinel) {
			return apierr.Wrap(err, d.code, d.message, d.hint)
		}
	}
	if e := classify.Cause(err); e != nil {
		return e
	}
	return err
}

// orElse is toAPIError with a fallback for an error nothing recognised, for
// the calls whose every unknown failure has one known meaning (a file that
// did not parse, a scan the radio did not finish).
func orElse(err error, fallback func(error) *apierr.Error) error {
	mapped := toAPIError(err)
	if _, ok := apierr.As(mapped); ok {
		return mapped
	}
	return fallback(err)
}

// importFailed is a file the importer could not read. The parser's reason is
// about the file the operator chose, so it is the useful part of the message.
func importFailed(format, hint string) func(error) *apierr.Error {
	return func(err error) *apierr.Error {
		return apierr.Wrap(err, apierr.InvalidInput,
			"The file could not be imported as "+format+": "+err.Error()+".", hint)
	}
}

// radioFailed is a scan the Wi-Fi adapter did not complete for a reason the
// engine does not name. The driver's text goes to the log, not the operator.
func radioFailed(err error) *apierr.Error {
	return apierr.Wrap(err, apierr.Unavailable,
		"The Wi-Fi adapter did not complete the scan.",
		"Check that Wi-Fi is turned on, then retry. The daemon log has the adapter's error under the request ID.")
}
