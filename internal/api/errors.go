// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"errors"
	"runtime"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/update"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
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
	why      i18n.Refusal
	values   apierr.Values
}

func iperf3Missing(goos string) i18n.Refusal {
	switch goos {
	case "darwin":
		return i18n.RefusedIperf3MissingMacos
	case "windows":
		return i18n.RefusedIperf3MissingWindows
	default:
		return i18n.RefusedIperf3MissingLinux
	}
}

func captureDenied(goos string) i18n.Refusal {
	switch goos {
	case "darwin":
		return i18n.RefusedCaptureDeniedMacos
	case "windows":
		return i18n.RefusedCaptureDeniedWindows
	default:
		return i18n.RefusedCaptureDeniedLinux
	}
}

// domainErrors is every engine condition an operator can act on. A wrapped
// sentinel keeps its detail (the ID, the value refused) in the log; the
// operator gets the sentence and the next step.
var domainErrors = []domainError{
	{sentinel: survey.ErrSurveyNotFound, code: apierr.NotFound, why: i18n.RefusedSurveyMissing},
	{sentinel: survey.ErrFloorNotFound, code: apierr.NotFound, why: i18n.RefusedFloorMissing},
	{sentinel: survey.ErrPlacementNotFound, code: apierr.NotFound, why: i18n.RefusedPlacementMissing},
	{sentinel: survey.ErrCombinedMapNotFound, code: apierr.NotFound, why: i18n.RefusedCombinedMapMissing},
	{sentinel: survey.ErrCombinedMapNameEmpty, code: apierr.InvalidInput, why: i18n.RefusedCombinedMapNameEmpty},
	{sentinel: survey.ErrNothingToCombine, code: apierr.Precondition, why: i18n.RefusedNothingToCombine},
	{sentinel: survey.ErrNoReadings, code: apierr.Precondition, why: i18n.RefusedNoReadings},
	{sentinel: survey.ErrDifferentPlans, code: apierr.Precondition, why: i18n.RefusedDifferentPlans},
	{sentinel: survey.ErrDifferentScales, code: apierr.Precondition, why: i18n.RefusedDifferentScales},
	{sentinel: survey.ErrPredictedCombined, code: apierr.Precondition, why: i18n.RefusedPredictedCombined},
	{sentinel: survey.ErrStaleEdit, code: apierr.Conflict, why: i18n.RefusedStaleEdit},
	{sentinel: survey.ErrAlreadyInProgress, code: apierr.Conflict, why: i18n.RefusedAlreadyWalking},
	{sentinel: survey.ErrNotWalking, code: apierr.Precondition, why: i18n.RefusedNotWalking},
	{sentinel: survey.ErrNoActiveFloor, code: apierr.Precondition, why: i18n.RefusedNoActiveFloor},
	{sentinel: survey.ErrLastFloor, code: apierr.Precondition, why: i18n.RefusedLastFloor},
	{sentinel: survey.ErrFloorNameEmpty, code: apierr.InvalidInput, why: i18n.RefusedFloorNameEmpty},
	{sentinel: survey.ErrNoFloorPlan, code: apierr.Precondition, why: i18n.RefusedNoFloorPlan},
	{sentinel: survey.ErrPlanWouldStrandSamples, code: apierr.Precondition, why: i18n.RefusedPlanSizeDiffers},
	{sentinel: survey.ErrFloorUnscaled, code: apierr.Precondition, why: i18n.RefusedFloorUnscaled},
	{sentinel: survey.ErrNoPlacements, code: apierr.Precondition, why: i18n.RefusedNoPlacements},
	{sentinel: survey.ErrNothingToCompare, code: apierr.Precondition, why: i18n.RefusedNothingToCompare},
	{sentinel: survey.ErrMetricUnmeasured, code: apierr.Precondition, why: i18n.RefusedMetricUnmeasured},
	{sentinel: survey.ErrBSSIDNotHeard, code: apierr.InvalidInput, why: i18n.RefusedAccessPointNotHeard},
	{sentinel: survey.ErrUnknownBand, code: apierr.InvalidInput, why: i18n.RefusedUnknownBand},
	{sentinel: survey.ErrTxPowerRange, code: apierr.InvalidInput, why: i18n.RefusedTxPowerRange,
		values: apierr.Values{"min": survey.MinTxPowerDBm, "max": survey.MaxTxPowerDBm}},
	{sentinel: survey.ErrPlacementOffPlan, code: apierr.InvalidInput, why: i18n.RefusedPlacementOffPlan},
	{sentinel: survey.ErrInvalidTestDuration, code: apierr.InvalidInput, why: i18n.RefusedTestDurationRange},
	{sentinel: survey.ErrNoThroughputTarget, code: apierr.Precondition, why: i18n.RefusedNoThroughputTarget},
	{sentinel: survey.ErrNoThroughputMeter, code: apierr.Precondition, why: i18n.RefusedNoThroughputMeter},
	{sentinel: survey.ErrArchiveEntryTooLarge, code: apierr.InvalidInput, why: i18n.RefusedArchiveEntryTooLarge},
	{sentinel: survey.ErrNotAirMapper, code: apierr.InvalidInput, why: i18n.RefusedAirMapperNotArchive},
	{sentinel: survey.ErrArchiveHasNoPlan, code: apierr.InvalidInput, why: i18n.RefusedAirMapperNoPlan},
	{sentinel: survey.ErrArchivePlanUnread, code: apierr.InvalidInput, why: i18n.RefusedAirMapperPlanUnreadable},
	{sentinel: survey.ErrArchivePartDamaged, code: apierr.InvalidInput, why: i18n.RefusedAirMapperPartDamaged},
	{sentinel: survey.ErrArchivePartUnread, code: apierr.InvalidInput, why: i18n.RefusedAirMapperPartUnreadable},
	{sentinel: survey.ErrNotAirMagnet, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetNotExport},
	{sentinel: survey.ErrAirMagnetCutOff, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetCutOff},
	{sentinel: survey.ErrAirMagnetTooLarge, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetTooLarge},
	{sentinel: survey.ErrAirMagnetTooLong, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetTooManyRows},
	{sentinel: survey.ErrAirMagnetNoType, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetNoType},
	{sentinel: survey.ErrAirMagnetPlanner, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetPlannerSurvey},
	{sentinel: survey.ErrAirMagnetNoHeader, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetNoHeader},
	{sentinel: survey.ErrAirMagnetNoColumn, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetColumnMissing},
	{sentinel: survey.ErrAirMagnetTooFar, code: apierr.InvalidInput, why: i18n.RefusedAirMagnetPointTooFar},
	{sentinel: survey.ErrPlanEmpty, code: apierr.InvalidInput, why: i18n.RefusedFileEmpty},
	{sentinel: survey.ErrPlanTooLarge, code: apierr.InvalidInput, why: i18n.RefusedPlanImageTooLarge},
	{sentinel: survey.ErrPlanUnread, code: apierr.InvalidInput, why: i18n.RefusedPlanImageUnreadable},
	{sentinel: survey.ErrPlanTooManyPixels, code: apierr.InvalidInput, why: i18n.RefusedPlanImageTooManyPixels},
	{sentinel: survey.ErrCalibrationDistance, code: apierr.InvalidInput, why: i18n.RefusedCalibrationDistanceInvalid},
	{sentinel: survey.ErrCalibrationSamePoints, code: apierr.InvalidInput, why: i18n.RefusedCalibrationSamePoint},
	{sentinel: survey.ErrNothingToDraw, code: apierr.Precondition, why: i18n.RefusedNothingToDraw},
	{sentinel: throughput.ErrNotInstalled, code: apierr.Precondition, why: iperf3Missing(runtime.GOOS)},
	{sentinel: throughput.ErrNoAddress, code: apierr.Precondition, why: i18n.RefusedNoAddress},
	{sentinel: update.ErrRunLockHeld, code: apierr.Conflict, why: i18n.RefusedUpdateInstalling},
	{sentinel: survey.ErrRememberedScan, code: apierr.Unavailable, why: i18n.RefusedScanRemembered},
	{sentinel: survey.ErrNoScanner, code: apierr.Precondition, why: i18n.RefusedNoScanner},
	{sentinel: capture.ErrUnsupported, code: apierr.Precondition, why: i18n.RefusedCaptureUnsupported},
	{sentinel: capture.ErrNoInterface, code: apierr.InterfaceNotFound, why: i18n.RefusedNoInterface},
	{sentinel: capture.ErrServiceOff, code: apierr.Precondition, why: i18n.RefusedWLANServiceOff},
	{sentinel: capture.ErrScanAborted, code: apierr.Unavailable, why: i18n.RefusedScanAborted},
	{sentinel: capture.ErrPermission, code: apierr.PermissionDenied, why: captureDenied(runtime.GOOS)},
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
			values := d.values
			if input, ok := errors.AsType[*survey.InputError](err); ok {
				values = input.Values
			}
			return i18n.Refuse(d.code, d.why, values).WithCause(err)
		}
	}
	if e := osCause(err); e != nil {
		return e
	}
	return err
}

// orElse is toAPIError with a fallback for an error nothing recognised, for
// the calls whose every unknown failure has one known meaning: a scan that the
// radio did not finish.
func orElse(err error, fallback func(error) *apierr.Error) error {
	mapped := toAPIError(err)
	if _, ok := apierr.As(mapped); ok {
		return mapped
	}
	return fallback(err)
}

// FailureReason names err, which ended a measurement of kind, for the stored point
// and for a walk's status: the code of its text, or the text where that needs values.
func FailureReason(kind survey.Type, err error) string {
	if errors.Is(err, survey.ErrWalkFault) {
		return string(i18n.RefusedWalkFault)
	}
	named := orElse(err, radioFailed)
	if kind == survey.TypeThroughput {
		named = throughputError(err)
	}
	e, _ := apierr.As(named)
	if e.Text == nil || len(e.Text.Values) > 0 {
		return e.Message
	}
	return e.Text.Code
}

// radioFailed is a scan the Wi-Fi adapter did not complete for a reason the
// engine does not name. The driver's text goes to the log, not the operator.
func radioFailed(err error) *apierr.Error {
	return i18n.Refuse(apierr.Unavailable, i18n.RefusedRadioFailed, nil).WithCause(err)
}
