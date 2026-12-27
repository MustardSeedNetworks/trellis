// SPDX-License-Identifier: BUSL-1.1

// Package i18n holds what the daemon says in more than one language. The page reads the
// same files.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sync"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
)

// Refusal names a reason why the daemon refuses or fails a request. Every one has a
// message and a hint in each refusals.json. The daemon sends the code and its values
// beside the English text, and the page words it in its own language.
type Refusal string

// The refusals a person can meet.
const (
	RefusedAccessPointNotHeard         Refusal = "access_point_not_heard"
	RefusedAccessPointViewUnsupported  Refusal = "access_point_view_unsupported"
	RefusedAccountUnreadable           Refusal = "account_unreadable"
	RefusedActionUnsupported           Refusal = "action_unsupported"
	RefusedAdapterApprovalMissing      Refusal = "adapter_approval_missing"
	RefusedAdapterMissing              Refusal = "adapter_missing"
	RefusedAdapterNotApproved          Refusal = "adapter_not_approved"
	RefusedAdapterNotDefault           Refusal = "adapter_not_default"
	RefusedAirMagnetColumnMissing      Refusal = "airmagnet_column_missing"
	RefusedAirMagnetCutOff             Refusal = "airmagnet_cut_off"
	RefusedAirMagnetNoHeader           Refusal = "airmagnet_no_header"
	RefusedAirMagnetNoType             Refusal = "airmagnet_no_type"
	RefusedAirMagnetNotExport          Refusal = "airmagnet_not_export"
	RefusedAirMagnetPlannerSurvey      Refusal = "airmagnet_planner_survey"
	RefusedAirMagnetPointTooFar        Refusal = "airmagnet_point_too_far"
	RefusedAirMagnetTooLarge           Refusal = "airmagnet_too_large"
	RefusedAirMagnetTooManyRows        Refusal = "airmagnet_too_many_rows"
	RefusedAirMapperNoPlan             Refusal = "airmapper_no_plan"
	RefusedAirMapperNotArchive         Refusal = "airmapper_not_archive"
	RefusedAirMapperPartDamaged        Refusal = "airmapper_part_damaged"
	RefusedAirMapperPartUnreadable     Refusal = "airmapper_part_unreadable"
	RefusedAirMapperPlanUnreadable     Refusal = "airmapper_plan_unreadable"
	RefusedAlreadySetUp                Refusal = "already_set_up"
	RefusedAlreadyWalking              Refusal = "already_walking"
	RefusedApprovalsMalformed          Refusal = "approvals_malformed"
	RefusedApprovalsNotRecorded        Refusal = "approvals_not_recorded"
	RefusedApprovalsNotRecordedWindows Refusal = "approvals_not_recorded_windows"
	RefusedApprovalsUntrusted          Refusal = "approvals_untrusted"
	RefusedArchiveEntryTooLarge        Refusal = "archive_entry_too_large"
	RefusedAuthenticatorAlreadySetUp   Refusal = "authenticator_already_set_up"
	RefusedAuthenticatorCodeWrong      Refusal = "authenticator_code_wrong"
	RefusedAuthenticatorLocked         Refusal = "authenticator_locked"
	RefusedAuthenticatorNotSetUp       Refusal = "authenticator_not_set_up"
	RefusedAuthenticatorSetupCodeWrong Refusal = "authenticator_setup_code_wrong"
	RefusedAuthenticatorSetupMissing   Refusal = "authenticator_setup_missing"
	RefusedCalibrationDistanceInvalid  Refusal = "calibration_distance_invalid"
	RefusedCalibrationSamePoint        Refusal = "calibration_same_point"
	RefusedCapabilitiesMissingMonitor  Refusal = "capabilities_missing_monitor"
	RefusedCapabilitiesMissingScan     Refusal = "capabilities_missing_scan"
	RefusedCaptureDeniedLinux          Refusal = "capture_denied_linux"
	RefusedCaptureDeniedMacos          Refusal = "capture_denied_macos"
	RefusedCaptureDeniedWindows        Refusal = "capture_denied_windows"
	RefusedCaptureUnsupported          Refusal = "capture_unsupported"
	RefusedCombinedMapMissing          Refusal = "combined_map_missing"
	RefusedCombinedMapNameEmpty        Refusal = "combined_map_name_empty"
	RefusedConfirmationBrowserOnly     Refusal = "confirmation_browser_only"
	RefusedCredentialsRefused          Refusal = "credentials_refused"
	RefusedCSRFRefused                 Refusal = "csrf_refused"
	RefusedDataFolderDenied            Refusal = "data_folder_denied"
	RefusedDataFolderFull              Refusal = "data_folder_full"
	RefusedDataFolderReadOnly          Refusal = "data_folder_read_only"
	RefusedDataFolderUntrusted         Refusal = "data_folder_untrusted"
	RefusedDeadZonesUnsupported        Refusal = "dead_zones_unsupported"
	RefusedDifferentPlans              Refusal = "different_plans"
	RefusedDifferentScales             Refusal = "different_scales"
	RefusedDownloadInstead             Refusal = "download_instead"
	RefusedFileEmpty                   Refusal = "file_empty"
	RefusedFloorMissing                Refusal = "floor_missing"
	RefusedFloorNameEmpty              Refusal = "floor_name_empty"
	RefusedFloorPlanDamaged            Refusal = "floor_plan_damaged"
	RefusedFloorPlanOutdated           Refusal = "floor_plan_outdated"
	RefusedFloorUnscaled               Refusal = "floor_unscaled"
	RefusedInternalFault               Refusal = "internal_fault"
	RefusedIperf3MissingLinux          Refusal = "iperf3_missing_linux"
	RefusedIperf3MissingMacos          Refusal = "iperf3_missing_macos"
	RefusedIperf3MissingWindows        Refusal = "iperf3_missing_windows"
	RefusedIperf3ServerUnreachable     Refusal = "iperf3_server_unreachable"
	RefusedLastFloor                   Refusal = "last_floor"
	RefusedMainWalkNotOnMap            Refusal = "main_walk_not_on_map"
	RefusedMetricUnmeasured            Refusal = "metric_unmeasured"
	RefusedMonitorModeLinuxOnly        Refusal = "monitor_mode_linux_only"
	RefusedNoActiveFloor               Refusal = "no_active_floor"
	RefusedNoAddress                   Refusal = "no_address"
	RefusedNoFloorPlan                 Refusal = "no_floor_plan"
	RefusedNoInterface                 Refusal = "no_interface"
	RefusedNoNewerRelease              Refusal = "no_newer_release"
	RefusedNoPlacements                Refusal = "no_placements"
	RefusedNoReadings                  Refusal = "no_readings"
	RefusedNoRollbackPoint             Refusal = "no_rollback_point"
	RefusedNoScanner                   Refusal = "no_scanner"
	RefusedNoThroughputMeter           Refusal = "no_throughput_meter"
	RefusedNoThroughputTarget          Refusal = "no_throughput_target"
	RefusedNotSetUp                    Refusal = "not_set_up"
	RefusedNotSignedIn                 Refusal = "not_signed_in"
	RefusedNotWalking                  Refusal = "not_walking"
	RefusedNothingToCombine            Refusal = "nothing_to_combine"
	RefusedNothingToCompare            Refusal = "nothing_to_compare"
	RefusedNothingToDraw               Refusal = "nothing_to_draw"
	RefusedOSAccessDenied              Refusal = "os_access_denied"
	RefusedOSNotFound                  Refusal = "os_not_found"
	RefusedOSReadOnly                  Refusal = "os_read_only"
	RefusedOSReadOnlyUnnamed           Refusal = "os_read_only_unnamed"
	RefusedPasskeyMissing              Refusal = "passkey_missing"
	RefusedPasskeyNameInvalid          Refusal = "passkey_name_invalid"
	RefusedPasskeyNotVerified          Refusal = "passkey_not_verified"
	RefusedPasskeyPromptExpired        Refusal = "passkey_prompt_expired"
	RefusedPasskeyPromptsBusy          Refusal = "passkey_prompts_busy"
	RefusedPasskeyUnknown              Refusal = "passkey_unknown"
	RefusedPasskeysOff                 Refusal = "passkeys_off"
	RefusedPasswordBreached            Refusal = "password_breached"
	RefusedPasswordChangeBrowserOnly   Refusal = "password_change_browser_only"
	RefusedPasswordChangedElsewhere    Refusal = "password_changed_elsewhere"
	RefusedPasswordNeededAgain         Refusal = "password_needed_again"
	RefusedPasswordTooLong             Refusal = "password_too_long"
	RefusedPasswordTooShort            Refusal = "password_too_short"
	RefusedPasswordTooWeak             Refusal = "password_too_weak"
	RefusedPasswordUnchanged           Refusal = "password_unchanged"
	RefusedPasswordWrong               Refusal = "password_wrong"
	RefusedPlacementMissing            Refusal = "placement_missing"
	RefusedPlacementOffPlan            Refusal = "placement_off_plan"
	RefusedPlanImageTooLarge           Refusal = "plan_image_too_large"
	RefusedPlanImageTooManyPixels      Refusal = "plan_image_too_many_pixels"
	RefusedPlanImageUnreadable         Refusal = "plan_image_unreadable"
	RefusedPlanSizeDiffers             Refusal = "plan_size_differs"
	RefusedPredictedCombined           Refusal = "predicted_combined"
	RefusedRadioFailed                 Refusal = "radio_failed"
	RefusedRecoveryFileDenied          Refusal = "recovery_file_denied"
	RefusedRecoveryFileUntrusted       Refusal = "recovery_file_untrusted"
	RefusedRecoveryGrantExpired        Refusal = "recovery_grant_expired"
	RefusedRecoveryPasskeyRefused      Refusal = "recovery_passkey_refused"
	RefusedRecoveryTokenRefused        Refusal = "recovery_token_refused"
	RefusedRecoveryUnavailable         Refusal = "recovery_unavailable"
	RefusedRequestTooLarge             Refusal = "request_too_large"
	RefusedRequestUnreadable           Refusal = "request_unreadable"
	RefusedRestartUnavailable          Refusal = "restart_unavailable"
	RefusedRollbackDuringWalk          Refusal = "rollback_during_walk"
	RefusedRollbackPointChanged        Refusal = "rollback_point_changed"
	RefusedScanAborted                 Refusal = "scan_aborted"
	RefusedScanRemembered              Refusal = "scan_remembered"
	RefusedSessionEnded                Refusal = "session_ended"
	RefusedSessionRenewedElsewhere     Refusal = "session_renewed_elsewhere"
	RefusedSetupCodeExpired            Refusal = "setup_code_expired"
	RefusedSetupCodeWrong              Refusal = "setup_code_wrong"
	RefusedSetupUnavailable            Refusal = "setup_unavailable"
	RefusedSetupUpdatesUnchosen        Refusal = "setup_updates_unchosen"
	RefusedSignInExpired               Refusal = "sign_in_expired"
	RefusedSignInRateLimited           Refusal = "sign_in_rate_limited"
	RefusedSignOutNotProven            Refusal = "sign_out_not_proven"
	RefusedStaleEdit                   Refusal = "stale_edit"
	RefusedSurveyMissing               Refusal = "survey_missing"
	RefusedSurveyNameEmpty             Refusal = "survey_name_empty"
	RefusedTestDurationRange           Refusal = "test_duration_range"
	RefusedThroughputTestFailed        Refusal = "throughput_test_failed"
	RefusedTxPowerRange                Refusal = "tx_power_range"
	RefusedUnknownBand                 Refusal = "unknown_band"
	RefusedUpdateAlreadyRequested      Refusal = "update_already_requested"
	RefusedUpdateFilesUnreadable       Refusal = "update_files_unreadable"
	RefusedUpdateInstalling            Refusal = "update_installing"
	RefusedUpdateRequestKept           Refusal = "update_request_kept"
	RefusedUpdateRequestUnsaved        Refusal = "update_request_unsaved"
	RefusedUpdateSettingsRefused       Refusal = "update_settings_refused"
	RefusedUpdaterFailed               Refusal = "updater_failed"
	RefusedUpdaterMissing              Refusal = "updater_missing"
	RefusedUpdaterOff                  Refusal = "updater_off"
	RefusedUpdatesOff                  Refusal = "updates_off"
	RefusedUsernameUnusable            Refusal = "username_unusable"
	RefusedWalkFault                   Refusal = "walk_fault"
	RefusedWalkWithoutReadings         Refusal = "walk_without_readings"
	RefusedWalksDifferInPlan           Refusal = "walks_differ_in_plan"
	RefusedWalksDifferInScale          Refusal = "walks_differ_in_scale"
	RefusedWLANServiceOff              Refusal = "wlan_service_off"
)

// Text is what a refusal says.
type Text struct {
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

//go:embed locales/en/refusals.json
var english embed.FS

var texts = sync.OnceValues(func() (map[Refusal]Text, error) {
	data, err := english.ReadFile("locales/en/refusals.json")
	if err != nil {
		return nil, err
	}
	var all map[Refusal]Text
	return all, json.Unmarshal(data, &all)
})

var placeholder = regexp.MustCompile(`\{\{(\w+)\}\}`)

func fill(text string, values apierr.Values) string {
	return placeholder.ReplaceAllStringFunc(text, func(found string) string {
		if value, ok := values[placeholder.FindStringSubmatch(found)[1]]; ok {
			return fmt.Sprint(value)
		}
		return found
	})
}

// Text is the refusal in English, with values in it.
func (r Refusal) Text(values apierr.Values) (Text, error) {
	all, err := texts()
	if err != nil {
		return Text{}, err
	}
	text, ok := all[r]
	if !ok {
		return Text{}, fmt.Errorf("the refusal %q has no text", r)
	}
	return Text{Message: fill(text.Message, values), Hint: fill(text.Hint, values)}, nil
}

// Refuse is the refusal why. It carries its text in English and the code from which the
// page words it in its own language.
func Refuse(code apierr.Code, why Refusal, values apierr.Values) *apierr.Error {
	text, err := why.Text(values)
	if err != nil {
		// A test holds every code to its text.
		return apierr.New(apierr.Internal, "The action failed on an internal fault.", "").WithCause(err)
	}
	return apierr.New(code, text.Message, text.Hint).WithText(string(why), values)
}
