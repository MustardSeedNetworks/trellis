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

// UpdatesConfig is what the update surface needs from the daemon.
type UpdatesConfig struct {
	DataDir string
	// Running is this daemon's version.
	Running string
	Checker UpdateChecker
	// InstallSupported is false on macOS, where a newer release is
	// downloaded rather than installed in place.
	InstallSupported bool
	// StartTrigger runs the update trigger after a request is written, where
	// no file watch does (the Windows scheduled task).
	StartTrigger func(context.Context) error
}

// Updates is the daemon's half of the in-place update, and the holder of the
// run lock: a survey walk holds it, so an update waits for the walk to end.
type Updates struct {
	cfg   UpdatesConfig
	guard *update.RunGuard

	// mu serialises the read-modify-write of the settings and request files.
	mu sync.Mutex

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
	u.startTrigger(context.Background())
}

func (u *Updates) startTrigger(ctx context.Context) {
	if u.cfg.StartTrigger == nil {
		return
	}
	if err := u.cfg.StartTrigger(ctx); err != nil {
		slog.Warn("could not start the update task; it runs at its daily time",
			"event", "update.trigger_failed", "error", err)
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

// saveRequest leaves req for the trigger, unless one waits already, which it
// would replace.
func (u *Updates) saveRequest(ctx context.Context, req update.Request) error {
	req.Trigger, req.RequestedAt = update.TriggerRequest, time.Now().UTC()
	u.mu.Lock()
	_, waiting, err := update.PendingRequest(u.cfg.DataDir)
	if err == nil && !waiting {
		err = update.SaveRequest(u.cfg.DataDir, req)
	}
	u.mu.Unlock()
	if err != nil {
		return updateFileUnreadable(err)
	}
	if waiting {
		return errUpdateRequested
	}
	u.startTrigger(ctx)
	return nil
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

var errUpdatesOff = apierr.New(apierr.Conflict, "Updates are off.",
	"Choose Check for updates, or Install automatically, in Settings > Updates.")

var errNoNewerRelease = apierr.New(apierr.Conflict, "No newer release is available.",
	"Check for updates first; Install appears once a newer release is found.")

var errUpdateRequested = apierr.New(apierr.Conflict, "An update or roll back is already waiting.",
	"Settings > Updates shows how it went once it has run. Then ask again.")

var errRollbackPointChanged = apierr.New(apierr.Conflict, "Another update has run since this page was loaded.",
	"Reload the page to see which version Trellis can roll back to now.")

var errRollbackWalkActive = apierr.New(apierr.Conflict, "A survey walk is in progress.",
	"End the walk, then roll back.")

var errNoRollbackPoint = apierr.New(apierr.Conflict, "There is no update to roll back.",
	"Roll back is offered after an update this computer installed; Windows keeps no rollback point yet.")

var errDownloadInstead = apierr.New(apierr.Precondition, updatepolicy.DownloadInstead,
	"Open the release page from Settings > Updates.")

var errUpdateSettingsRefused = apierr.New(apierr.Precondition,
	"The update settings need to be chosen again.",
	"The saved settings were edited by hand or written by another version, so nothing calls out. "+
		"Choose a mode in Settings > Updates, or run `trellisd update --mode off|check|automatic`; either replaces the file.")

// settingsRefused reports a settings file that was read but refused for its
// content, rather than not read at all. roots types only the mode error, so
// anything the OS did not cause counts as the content.
func settingsRefused(err error) bool {
	return errors.Is(err, update.ErrMode) || classify.Cause(err) == nil
}

func updateSettingsUnreadable(err error) error {
	if settingsRefused(err) {
		return apierr.Wrap(err, apierr.Precondition, errUpdateSettingsRefused.Message, errUpdateSettingsRefused.Hint)
	}
	return updateFileUnreadable(err)
}

// updateFileUnreadable is an update file the daemon could not read or write.
func updateFileUnreadable(err error) error {
	if e := classify.Cause(err); e != nil {
		return e
	}
	return apierr.Wrap(
		fmt.Errorf("read the update files: %w", err),
		apierr.Internal,
		"The update settings or status could not be read.",
		"The trellisd log names the file. Choose an update mode in Settings > Updates, or run "+
			"`trellisd update --mode check` as root, to rewrite update.json.",
	)
}
