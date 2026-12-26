// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"
	"github.com/MustardSeedNetworks/roots/pkg/release"
	"github.com/MustardSeedNetworks/roots/pkg/update"

	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

// The in-place update surface. The daemon runs unprivileged and never
// installs: it saves the operator's update mode, looks for a newer release
// while updates are on, shows its changelog, and writes the install or
// rollback request that a root-owned trigger hands to
// `trellisd update --scheduled`.

// UpdateChecker looks up releases through the update callout gate;
// *update.Checker is the daemon's.
type UpdateChecker interface {
	Check(ctx context.Context) (update.Availability, error)
	Last() (update.Availability, bool)
	Changelog(ctx context.Context, target string) ([]release.Notes, error)
}

// UpdateStarter has the host's updater take the request in the data directory. Both
// methods fail with a [*update.StarterError] if it would not, or did not.
// *[update.Starter] is the daemon's.
type UpdateStarter interface {
	Check(ctx context.Context) error
	Start(ctx context.Context) error
}

// UpdatesConfig is what the update surface needs from the daemon.
type UpdatesConfig struct {
	DataDir string
	// Running is this daemon's version.
	Running string
	Checker UpdateChecker
	// InstallSupported is false on macOS, where a newer release is
	// downloaded rather than installed in place.
	InstallSupported bool
	// Starter is not asked where InstallSupported is false.
	Starter UpdateStarter
}

// Updates is the daemon's half of the in-place update, and the holder of the
// run lock: a survey walk holds it, so an update waits for the walk to end.
type Updates struct {
	cfg   UpdatesConfig
	guard *update.RunGuard

	// mu serialises the read-modify-write of the settings and request files.
	mu sync.Mutex
	// startFailure is why the updater did not start on the last request, and
	// startFailed when. mu guards both.
	startFailure *update.StarterError
	startFailed  time.Time

	holdsMu sync.Mutex
	holds   int

	changelogMu sync.Mutex
	changelog   cachedChangelog
}

// cachedChangelog is the notes fetched for one target release. The
// unauthenticated GitHub API allows 60 requests an hour per address, so a
// status poll never fetches them twice.
type cachedChangelog struct {
	target string
	notes  []release.Notes
	err    string
}

// NewUpdates is the update surface over cfg.DataDir.
func NewUpdates(cfg UpdatesConfig) *Updates {
	return &Updates{cfg: cfg, guard: update.NewRunGuard(cfg.DataDir)}
}

// HoldRun takes one hold on the run lock for a survey walk. It fails with
// update.ErrRunLockHeld while an update is installing. Releasing the last
// hold raises a waiting install request again, so one pressed during the walk
// runs once it ends.
func (u *Updates) HoldRun() (func(), error) {
	release, err := u.guard.Acquire()
	if err != nil {
		return nil, err
	}
	u.holdsMu.Lock()
	u.holds++
	u.holdsMu.Unlock()
	return sync.OnceFunc(func() {
		release()
		u.holdsMu.Lock()
		u.holds--
		last := u.holds == 0
		u.holdsMu.Unlock()
		if last {
			u.reraiseRequest()
		}
	}), nil
}

func (u *Updates) runActive() bool {
	u.holdsMu.Lock()
	defer u.holdsMu.Unlock()
	return u.holds > 0
}

// reraiseRequest raises an install that waited for the last walk to end, so the
// trigger that watches the file runs it now. The verb leaves it in place while a
// walk holds the run lock. A rollback never waits: roots drops it and records
// that as the last attempt.
func (u *Updates) reraiseRequest() {
	u.mu.Lock()
	defer u.mu.Unlock()
	waiting, raised, err := update.RaiseRequest(u.cfg.DataDir, u.cfg.Running)
	switch {
	case errors.Is(err, update.ErrRollbackRefused):
		slog.Warn("a rollback was refused and does not wait", "event", "update.rollback_refused", "reason", err)
		return
	case err != nil:
		slog.Warn("raise the waiting update request again", "event", "update.reraise_failed", "error", err)
		return
	case !raised:
		return
	}
	slog.Info("the walk ended; the waiting update request runs now",
		"event", "update.requested", "user", waiting.By, "action", string(waiting.Action))
	ctx := context.Background()
	if err = u.cfg.Starter.Check(ctx); err == nil {
		err = u.cfg.Starter.Start(ctx)
	}
	if err != nil {
		u.withdrawWaiting(err)
	}
}

// withdrawWaiting takes back an install whose updater does not start: it would run
// by surprise once the updater is back. Nobody waits for an answer here, so
// Settings shows it as the last attempt. Callers hold mu.
func (u *Updates) withdrawWaiting(cause error) {
	_, withdrawn, err := update.TakeRequest(u.cfg.DataDir)
	if err == nil && !withdrawn {
		slog.Warn("the start of the updater failed, but it has the request",
			"event", "update.start_unclear", "error", cause)
		return
	}
	// The cause can hold what the system printed, which is for the log.
	reason := "The updater does not start. The trellisd log says why."
	if down, ok := errors.AsType[*update.StarterError](cause); ok {
		reason = fmt.Sprintf("The updater does not start: %s is %s.", down.Name, down.State)
	}
	message := "the updater did not start; the request is withdrawn"
	if err != nil {
		message = "the updater did not start, and the request could not be withdrawn"
		reason += " The request could not be withdrawn, so the updater's daily run may still take it."
	}
	slog.Error(message, "event", "update.trigger_failed", "error", errors.Join(cause, err))
	if err = update.SaveStatus(u.cfg.DataDir, update.Status{
		At: time.Now().UTC(), Outcome: update.OutcomeFailed,
		From: strings.TrimPrefix(u.cfg.Running, "v"), Error: reason,
	}); err != nil {
		slog.Warn("save the failed update attempt", "event", "update.status_not_saved", "error", err)
	}
}

// GetUpdateStatus reports what Settings > Updates shows.
func (h *DaemonServiceHandler) GetUpdateStatus(
	ctx context.Context,
	_ *daemonv1.GetUpdateStatusRequest,
) (*daemonv1.GetUpdateStatusResponse, error) {
	status, err := h.updates.status(ctx)
	if err != nil {
		return nil, err
	}
	return &daemonv1.GetUpdateStatusResponse{Status: status}, nil
}

// SetUpdateMode saves the update mode. A settings file the daemon cannot read
// is replaced rather than refused: saving is how an operator repairs it, and
// only its source is lost.
func (h *DaemonServiceHandler) SetUpdateMode(
	ctx context.Context,
	req *daemonv1.SetUpdateModeRequest,
) (*daemonv1.SetUpdateModeResponse, error) {
	u := h.updates
	mode := update.Mode(req.GetMode())
	if err := (update.Settings{Mode: mode}).Validate(); err != nil {
		return nil, apierr.Invalid("mode", "The update mode must be off, check or automatic.",
			"Choose a mode from the list.")
	}
	if mode == update.ModeAutomatic && !u.cfg.InstallSupported {
		return nil, errDownloadInstead
	}
	u.mu.Lock()
	settings, err := update.LoadSettings(u.cfg.DataDir)
	if err != nil {
		slog.Warn("the unreadable update settings are replaced", "event", "update.settings_replaced", "error", err)
		settings = update.Settings{Mode: update.ModeOff}
	}
	previous := settings.Mode
	settings.Mode = mode
	err = update.SaveSettings(u.cfg.DataDir, settings)
	u.mu.Unlock()
	if err != nil {
		return nil, updateFileUnreadable(err)
	}
	slog.Info("update settings changed",
		"event", "update.settings_changed", "user", auth.Username(ctx),
		"mode", string(settings.Mode), "previous_mode", string(previous), "source", settings.ShownSource())
	status, err := u.status(ctx)
	if err != nil {
		return nil, err
	}
	return &daemonv1.SetUpdateModeResponse{Status: status}, nil
}

// CheckForUpdates looks for a newer release now. A check that could not reach
// the source still answers: the failure is part of the status, shown like a
// failed periodic check.
func (h *DaemonServiceHandler) CheckForUpdates(
	ctx context.Context,
	_ *daemonv1.CheckForUpdatesRequest,
) (*daemonv1.CheckForUpdatesResponse, error) {
	u := h.updates
	if err := u.requireCallsOut(); err != nil {
		return nil, err
	}
	if _, err := u.cfg.Checker.Check(ctx); errors.Is(err, update.ErrCheckOff) {
		return nil, errUpdatesOff
	}
	u.forgetChangelog()
	status, err := u.status(ctx)
	if err != nil {
		return nil, err
	}
	return &daemonv1.CheckForUpdatesResponse{Status: status}, nil
}

// GetUndoneUpdateLog reads what a release whose update was undone logged last.
func (h *DaemonServiceHandler) GetUndoneUpdateLog(
	context.Context, *daemonv1.GetUndoneUpdateLogRequest,
) (*daemonv1.GetUndoneUpdateLogResponse, error) {
	lines, err := update.LoadUndoneLog(h.updates.cfg.DataDir, h.updates.cfg.Running)
	if err != nil {
		return nil, updateFileUnreadable(err)
	}
	return &daemonv1.GetUndoneUpdateLogResponse{Lines: lines}, nil
}

// RequestUpdateInstall asks the root-owned trigger to install the newest
// release. The request names no version: the verb resolves and verifies the
// newest release itself, so the service account can ask for an install but
// never choose what is installed.
func (h *DaemonServiceHandler) RequestUpdateInstall(
	ctx context.Context,
	_ *daemonv1.RequestUpdateInstallRequest,
) (*daemonv1.RequestUpdateInstallResponse, error) {
	u := h.updates
	if !u.cfg.InstallSupported {
		return nil, errDownloadInstead
	}
	if err := u.requireCallsOut(); err != nil {
		return nil, err
	}
	avail, checked := u.cfg.Checker.Last()
	if !checked || !avail.Available {
		return nil, errNoNewerRelease
	}
	user := auth.Username(ctx)
	if err := u.saveRequest(ctx, update.Request{Action: update.ActionInstall, By: user}); err != nil {
		return nil, err
	}
	slog.Info("update requested",
		"event", "update.requested", "user", user,
		"running", avail.Running, "latest", avail.Latest, "run_active", u.runActive())
	status, err := u.status(ctx)
	if err != nil {
		return nil, err
	}
	return &daemonv1.RequestUpdateInstallResponse{Status: status}, nil
}

// RequestUpdateRollback asks the root-owned trigger to restore the release,
// and the state, from before the last update. The verb restores only the
// rollback point it kept itself, and only if that is the version the
// administrator was shown. It calls out nowhere, so it does not need updates on.
// It never waits for a walk, which would discard what the walk saved.
func (h *DaemonServiceHandler) RequestUpdateRollback(
	ctx context.Context,
	req *daemonv1.RequestUpdateRollbackRequest,
) (*daemonv1.RequestUpdateRollbackResponse, error) {
	u := h.updates
	if !u.cfg.InstallSupported {
		return nil, errDownloadInstead
	}
	point, found, err := update.LoadRollbackPoint(u.cfg.DataDir, u.cfg.Running)
	switch {
	case err != nil:
		return nil, updateFileUnreadable(err)
	case !found:
		return nil, errNoRollbackPoint
	case point.Version != req.GetVersion():
		return nil, errRollbackPointChanged
	case u.runActive():
		return nil, errRollbackWalkActive
	}
	user := auth.Username(ctx)
	if err = u.saveRequest(ctx, update.Request{
		Action: update.ActionRollback, By: user, Version: point.Version,
	}); err != nil {
		return nil, err
	}
	slog.Info("update rollback requested",
		"event", "update.rollback_requested", "user", user,
		"running", point.ReplacedBy, "restores", point.Version, "since", point.At)
	status, err := u.status(ctx)
	if err != nil {
		return nil, err
	}
	return &daemonv1.RequestUpdateRollbackResponse{Status: status}, nil
}

// saveRequest leaves req for the updater, unless one waits already (it would be
// lost) or nothing would take it, and starts the updater on it. If that fails it
// withdraws the request: the updater's daily run would take one left behind, and a
// rollback then discards everything saved since.
func (u *Updates) saveRequest(ctx context.Context, req update.Request) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	_, waiting, err := update.PendingRequest(u.cfg.DataDir)
	if err != nil {
		return updateFileUnreadable(err)
	}
	if waiting {
		return errUpdateRequested
	}
	// A browser that goes away must not stop the start halfway.
	ctx = context.WithoutCancel(ctx)
	u.startFailure = nil
	if err = u.cfg.Starter.Check(ctx); err != nil {
		return updaterDown(ctx, req, err)
	}
	req.Trigger, req.RequestedAt = update.TriggerRequest, time.Now().UTC()
	if err = update.SaveRequest(u.cfg.DataDir, req); err != nil {
		return updateFileUnreadable(err)
	}
	if err = u.cfg.Starter.Start(ctx); err == nil {
		return nil
	}
	failed := time.Now()
	_, withdrawn, takeErr := update.TakeRequest(u.cfg.DataDir)
	switch {
	case takeErr != nil:
		err = errors.Join(err, fmt.Errorf("withdraw the update request: %w", takeErr))
		slog.ErrorContext(ctx, "the updater did not start",
			"event", "update.trigger_failed", "user", req.By, "action", string(req.Action), "error", err)
		return apierr.Wrap(err, apierr.Internal,
			"The updater could not be started, and the request could not be withdrawn.",
			"The updater's daily run may still take it. The trellisd log says why it could not be withdrawn.")
	case !withdrawn:
		slog.WarnContext(ctx, "the start of the updater failed, but it has the request",
			"event", "update.start_unclear", "user", req.By, "action", string(req.Action), "error", err)
		return nil
	}
	if down, ok := errors.AsType[*update.StarterError](err); ok {
		u.startFailure, u.startFailed = down, failed
	}
	return updaterDown(ctx, req, err)
}

// updaterDown words why the updater does not take a request. The page has its own
// texts for UpdateStatus.updater; these are for who calls the API.
func updaterDown(ctx context.Context, req update.Request, err error) error {
	slog.ErrorContext(ctx, "the updater does not start",
		"event", "update.trigger_failed", "user", req.By, "action", string(req.Action), "error", err)
	down, ok := errors.AsType[*update.StarterError](err)
	if !ok {
		return apierr.Wrap(err, apierr.Internal, "The updater could not be started. Nothing was changed.",
			"The trellisd log says why.")
	}
	var message, hint string
	switch down.State {
	case update.StarterMissing:
		message = "The updater is missing on this computer (%s). Nothing was changed."
		hint = "Install the newest Trellis package again on this computer."
	case update.StarterOff:
		message = "The updater is switched off on this computer (%s). Nothing was changed."
		hint = "To switch it on, run on this computer as administrator: " + down.Fix
	case update.StarterFailed:
		message = "The updater did not start on this computer (%s). Nothing was changed."
		hint = "To see why, run on this computer as administrator: " + down.Log + " Then start it again: " + down.Fix
	}
	return apierr.Wrap(err, apierr.Conflict, fmt.Sprintf(message, down.Name), hint)
}

// updater is why the updater would not take a request now, or did not start on the
// last one and has made no attempt since. The host can be slow to answer, so it is
// asked without mu.
func (u *Updates) updater(ctx context.Context, last update.Status) *daemonv1.UpdaterDown {
	if !u.cfg.InstallSupported {
		return nil
	}
	down, ok := errors.AsType[*update.StarterError](u.cfg.Starter.Check(ctx))
	if !ok {
		down = u.failedStart(last)
	}
	if down == nil {
		return nil
	}
	return &daemonv1.UpdaterDown{
		State: string(down.State), Name: down.Name, Fix: down.Fix, Log: down.Log, Shell: string(down.Shell),
	}
}

func (u *Updates) failedStart(last update.Status) *update.StarterError {
	u.mu.Lock()
	defer u.mu.Unlock()
	if last.At.After(u.startFailed) {
		return nil
	}
	return u.startFailure
}

// dropExpiredRollback ends a rollback that nothing on the host took. Only the
// daemon can say so then, and the page would call it waiting for good.
func (u *Updates) dropExpiredRollback() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	err := update.DropExpiredRollback(u.cfg.DataDir, u.cfg.Running)
	if errors.Is(err, update.ErrRollbackRefused) {
		slog.Warn("a rollback was not started in time, and does not wait",
			"event", "update.rollback_refused", "reason", err)
		return nil
	}
	return err
}

// requireCallsOut refuses a check or an install while updates are off.
func (u *Updates) requireCallsOut() error {
	settings, err := update.LoadSettings(u.cfg.DataDir)
	if err != nil {
		return updateSettingsUnreadable(err)
	}
	if !settings.CallsOut() {
		return errUpdatesOff
	}
	return nil
}

func (u *Updates) status(ctx context.Context) (*daemonv1.UpdateStatus, error) {
	if err := u.dropExpiredRollback(); err != nil {
		return nil, updateFileUnreadable(err)
	}
	settings, err := update.LoadSettings(u.cfg.DataDir)
	mode := ""
	switch {
	case err == nil:
		mode = string(settings.Mode)
	case settingsRefused(err):
		// The status still loads, with no mode: Settings asks for one, and
		// choosing it replaces the file. Nothing calls out meanwhile.
		slog.Warn("the update settings were refused; a mode must be chosen again",
			"event", "update.settings_refused", "error", err)
		settings = update.DefaultSettings()
	default:
		return nil, updateFileUnreadable(err)
	}
	status := &daemonv1.UpdateStatus{
		Mode:             mode,
		Source:           settings.ShownSource(),
		RunningVersion:   strings.TrimPrefix(u.cfg.Running, "v"),
		InstallSupported: u.cfg.InstallSupported,
		RunActive:        u.runActive(),
	}
	// The checker keeps its last answer until its next round; once updates
	// are off that answer is no longer the operator's to see.
	if avail, ok := u.cfg.Checker.Last(); ok && mode != "" && settings.CallsOut() {
		status.Availability = u.availability(ctx, avail)
	}
	point, found, err := update.LoadRollbackPoint(u.cfg.DataDir, u.cfg.Running)
	if err != nil {
		return nil, updateFileUnreadable(err)
	}
	if found && u.cfg.InstallSupported {
		status.Rollback = &daemonv1.UpdateRollbackPoint{
			Version: point.Version, ReplacedBy: point.ReplacedBy, At: rfc3339(point.At),
		}
	}
	attempt, attempted, err := update.LoadStatus(u.cfg.DataDir)
	if err != nil {
		return nil, updateFileUnreadable(err)
	}
	status.Updater = u.updater(ctx, attempt)
	if attempted {
		status.LastAttempt = &daemonv1.UpdateAttempt{
			At: rfc3339(attempt.At), Outcome: string(attempt.Outcome),
			FromVersion: attempt.From, ToVersion: attempt.To, Error: attempt.Error,
			CutShort: attempt.CutShort(time.Now()), Cause: string(attempt.Cause),
			Process: int64(attempt.Process),
		}
	}
	if status.Undone, err = u.undone(mode != "" && settings.CallsOut()); err != nil {
		return nil, updateFileUnreadable(err)
	}
	pending, found, err := update.PendingRequest(u.cfg.DataDir)
	if err != nil {
		return nil, updateFileUnreadable(err)
	}
	if found {
		status.PendingAction = string(pending.Action)
	}
	return status, nil
}

func (u *Updates) undone(updatesOn bool) (*daemonv1.UndoneUpdate, error) {
	undone, found, err := update.LoadUndoneUpdate(u.cfg.DataDir, u.cfg.Running)
	if err != nil || !found {
		return nil, err
	}
	out := &daemonv1.UndoneUpdate{
		Version: undone.Version, At: rfc3339(undone.At), Cause: string(undone.Cause),
	}
	if updatesOn {
		out.Held, out.Until = undone.Held(time.Now()), rfc3339(undone.Until)
		if out.GetHeld() && undone.Cause == update.CauseNoRoom {
			out.Room = undone.Room
		}
	}
	return out, nil
}

// availability is the last check with the newer release's notes. A failure to
// fetch the notes is shown beside them, never fails the status.
func (u *Updates) availability(ctx context.Context, avail update.Availability) *daemonv1.UpdateAvailability {
	out := &daemonv1.UpdateAvailability{
		CheckedAt:     rfc3339(avail.CheckedAt),
		LatestVersion: avail.Latest,
		Available:     avail.Available,
		NotesUrl:      avail.NotesURL,
		Error:         avail.Error,
	}
	if !avail.Available || avail.Latest == "" {
		return out
	}
	cached := u.changelogFor(ctx, avail.Latest)
	out.ChangelogError = cached.err
	for _, n := range cached.notes {
		out.Changelog = append(out.Changelog, &daemonv1.ReleaseNotes{
			Version:     strings.TrimPrefix(n.Tag, "v"),
			Body:        n.Body,
			PublishedAt: rfc3339(n.PublishedAt),
			Truncated:   n.Truncated,
		})
	}
	return out
}

// changelogFor fetches target's notes once, and keeps a failure too, so a
// status poll never waits on the source again: Check now tries again. A
// source with no notes (a mirror or a directory) has none to show.
func (u *Updates) changelogFor(ctx context.Context, target string) cachedChangelog {
	u.changelogMu.Lock()
	defer u.changelogMu.Unlock()
	if u.changelog.target == target {
		return u.changelog
	}
	notes, err := u.cfg.Checker.Changelog(ctx, target)
	fetched := cachedChangelog{target: target, notes: notes}
	if err != nil && !errors.Is(err, release.ErrNoNotes) {
		slog.Warn("fetch the release notes", "event", "update.changelog_failed", "target", target, "error", err)
		fetched = cachedChangelog{target: target, err: err.Error()}
	}
	u.changelog = fetched
	return fetched
}

func (u *Updates) forgetChangelog() {
	u.changelogMu.Lock()
	defer u.changelogMu.Unlock()
	u.changelog = cachedChangelog{}
}

func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

var errUpdatesOff = i18n.Refuse(apierr.Conflict, i18n.RefusedUpdatesOff, nil)

var errNoNewerRelease = i18n.Refuse(apierr.Conflict, i18n.RefusedNoNewerRelease, nil)

var errUpdateRequested = i18n.Refuse(apierr.Conflict, i18n.RefusedUpdateAlreadyRequested, nil)

var errRollbackPointChanged = i18n.Refuse(apierr.Conflict, i18n.RefusedRollbackPointChanged, nil)

var errRollbackWalkActive = i18n.Refuse(apierr.Conflict, i18n.RefusedRollbackDuringWalk, nil)

var errNoRollbackPoint = i18n.Refuse(apierr.Conflict, i18n.RefusedNoRollbackPoint, nil)

var errDownloadInstead = i18n.Refuse(apierr.Precondition, i18n.RefusedDownloadInstead,
	apierr.Values{"url": updatepolicy.ReleasesURL})

// settingsRefused reports a settings file that was read but refused for its
// content, rather than not read at all. roots types only the mode error, so
// anything the OS did not cause counts as the content.
func settingsRefused(err error) bool {
	return errors.Is(err, update.ErrMode) || classify.Cause(err) == nil
}

func updateSettingsUnreadable(err error) error {
	if settingsRefused(err) {
		return i18n.Refuse(apierr.Precondition, i18n.RefusedUpdateSettingsRefused, nil).WithCause(err)
	}
	return updateFileUnreadable(err)
}

// updateFileUnreadable is an update file the daemon could not read or write.
func updateFileUnreadable(err error) error {
	if e := osCause(err); e != nil {
		return e
	}
	return i18n.Refuse(apierr.Internal, i18n.RefusedUpdateFilesUnreadable, nil).
		WithCause(fmt.Errorf("read the update files: %w", err))
}
