// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/release"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"google.golang.org/protobuf/proto"

	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
)

// fakeChecker answers as the daemon's checker would, without a network.
type fakeChecker struct {
	mu         sync.Mutex
	last       update.Availability
	checked    bool
	checks     int
	changelogs int
	notes      []release.Notes
	notesErr   error
}

func (f *fakeChecker) Check(context.Context) (update.Availability, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checks++
	f.checked = true
	return f.last, nil
}

func (f *fakeChecker) Last() (update.Availability, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.last, f.checked
}

func (f *fakeChecker) Changelog(context.Context, string) ([]release.Notes, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.changelogs++
	return f.notes, f.notesErr
}

var newer = update.Availability{
	CheckedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Running: "1.0.0", Latest: "1.1.0",
	Available: true, NotesURL: "https://github.com/MustardSeedNetworks/trellis/releases/tag/v1.1.0",
}

// fakeStarter is the updater's starter on the host. down is why it would not take
// a request; asked and start, if set, are what happens on a question and on a request.
type fakeStarter struct {
	down    error
	asked   func()
	start   func() error
	started int
}

func (f *fakeStarter) Check(context.Context) error {
	if f.asked != nil {
		f.asked()
	}
	return f.down
}

func (f *fakeStarter) Start(context.Context) error {
	f.started++
	if f.start == nil {
		return nil
	}
	return f.start()
}

type updateFixture struct {
	dir     string
	checker *fakeChecker
	updates *api.Updates
	handler *api.DaemonServiceHandler
	starter *fakeStarter
}

func newUpdateFixture(t *testing.T, installSupported bool) updateFixture {
	t.Helper()
	dir := t.TempDir()
	checker := &fakeChecker{}
	starter := &fakeStarter{}
	updates := api.NewUpdates(api.UpdatesConfig{
		DataDir: dir, Running: "v1.0.0", Checker: checker, InstallSupported: installSupported,
		Starter: starter,
	})
	return updateFixture{
		dir: dir, checker: checker, updates: updates, starter: starter,
		handler: api.NewDaemonServiceHandler(api.DaemonConfig{}, nil, updates),
	}
}

func apiCode(t *testing.T, err error) apierr.Code {
	t.Helper()
	e, ok := apierr.As(err)
	if !ok {
		t.Fatalf("error %v is not an operator error", err)
	}
	return e.Code
}

func TestGetUpdateStatusDefaults(t *testing.T) {
	t.Parallel()
	for _, supported := range []bool{true, false} {
		f := newUpdateFixture(t, supported)
		resp, err := f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{})
		if err != nil {
			t.Fatal(err)
		}
		st := resp.GetStatus()
		if st.GetMode() != "check" || st.GetSource() != "github" || st.GetRunningVersion() != "1.0.0" ||
			st.GetInstallSupported() != supported || st.GetAvailability() != nil || st.GetPendingAction() != "" {
			t.Errorf("default status = %v", st)
		}
	}
}

func TestSetUpdateMode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		existing    string
		mode        string
		unsupported bool
		wantCode    apierr.Code
	}{
		{name: "off", mode: "off"},
		{name: "automatic", mode: "automatic"},
		{name: "unknown mode", mode: "sometimes", wantCode: apierr.InvalidInput},
		{name: "empty mode", mode: "", wantCode: apierr.InvalidInput},
		{name: "replaces a file it cannot read", existing: `{"mode":"never"}`, mode: "check"},
		{name: "macOS cannot install automatically", mode: "automatic", unsupported: true, wantCode: apierr.Precondition},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newUpdateFixture(t, !tc.unsupported)
			if tc.existing != "" {
				if err := os.WriteFile(filepath.Join(f.dir, update.SettingsName), []byte(tc.existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			resp, err := f.handler.SetUpdateMode(t.Context(), &daemonv1.SetUpdateModeRequest{Mode: tc.mode})
			if tc.wantCode != "" {
				if code := apiCode(t, err); code != tc.wantCode {
					t.Fatalf("SetUpdateMode(%q) code = %q, want %q", tc.mode, code, tc.wantCode)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			saved, err := update.LoadSettings(f.dir)
			if err != nil || string(saved.Mode) != tc.mode || resp.GetStatus().GetMode() != tc.mode {
				t.Fatalf("saved %v (%v), status mode %q; want %q", saved, err, resp.GetStatus().GetMode(), tc.mode)
			}
		})
	}
}

func TestStatusHidesTheLastCheckWhileUpdatesAreOff(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	f.checker.last, f.checker.checked = newer, true
	if _, err := f.handler.SetUpdateMode(t.Context(), &daemonv1.SetUpdateModeRequest{Mode: "off"}); err != nil {
		t.Fatal(err)
	}
	resp, err := f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetStatus().GetAvailability() != nil {
		t.Errorf("availability shown while updates are off: %v", resp.GetStatus().GetAvailability())
	}
	if f.checker.changelogs != 0 {
		t.Errorf("release notes fetched while updates are off")
	}
}

func TestCheckForUpdates(t *testing.T) {
	t.Parallel()
	t.Run("off refuses without checking", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		if err := update.SaveSettings(f.dir, update.Settings{Mode: update.ModeOff}); err != nil {
			t.Fatal(err)
		}
		_, err := f.handler.CheckForUpdates(t.Context(), &daemonv1.CheckForUpdatesRequest{})
		if code := apiCode(t, err); code != apierr.Conflict || f.checker.checks != 0 {
			t.Fatalf("code %q after %d checks, want conflict after none", code, f.checker.checks)
		}
	})
	t.Run("a newer release shows its notes, fetched once", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.checker.last = newer
		f.checker.notes = []release.Notes{{Tag: "v1.1.0", Body: "Faster heatmaps."}}
		resp, err := f.handler.CheckForUpdates(t.Context(), &daemonv1.CheckForUpdatesRequest{})
		if err != nil {
			t.Fatal(err)
		}
		avail := resp.GetStatus().GetAvailability()
		if !avail.GetAvailable() || avail.GetLatestVersion() != "1.1.0" || avail.GetNotesUrl() != newer.NotesURL ||
			len(avail.GetChangelog()) != 1 || avail.GetChangelog()[0].GetVersion() != "1.1.0" {
			t.Fatalf("availability = %v", avail)
		}
		if _, err = f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{}); err != nil {
			t.Fatal(err)
		}
		if f.checker.changelogs != 1 {
			t.Errorf("release notes fetched %d times, want once", f.checker.changelogs)
		}
	})
	t.Run("notes that cannot be fetched do not fail the status", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.checker.last = newer
		f.checker.notesErr = errors.New("rate limited")
		resp, err := f.handler.CheckForUpdates(t.Context(), &daemonv1.CheckForUpdatesRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if got := resp.GetStatus().GetAvailability().GetChangelogError(); got != "rate limited" {
			t.Errorf("changelog error = %q", got)
		}
		// A status poll keeps the failure rather than waiting on the source
		// again; Check now tries again.
		if _, err = f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{}); err != nil {
			t.Fatal(err)
		}
		if f.checker.changelogs != 1 {
			t.Errorf("a failed fetch was retried by a status poll (%d fetches)", f.checker.changelogs)
		}
		if _, err = f.handler.CheckForUpdates(t.Context(), &daemonv1.CheckForUpdatesRequest{}); err != nil {
			t.Fatal(err)
		}
		if f.checker.changelogs != 2 {
			t.Errorf("Check now did not fetch the notes again (%d fetches)", f.checker.changelogs)
		}
	})
}

func TestRequestUpdateInstall(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		supported bool
		mode      update.Mode
		last      *update.Availability
		wantCode  apierr.Code
	}{
		{name: "macOS downloads instead", supported: false, mode: update.ModeCheck, last: &newer, wantCode: apierr.Precondition},
		{name: "updates off", supported: true, mode: update.ModeOff, last: &newer, wantCode: apierr.Conflict},
		{name: "never checked", supported: true, mode: update.ModeCheck, wantCode: apierr.Conflict},
		{name: "up to date", supported: true, mode: update.ModeCheck, last: &update.Availability{Running: "1.0.0", Latest: "1.0.0"}, wantCode: apierr.Conflict},
		{name: "a newer release", supported: true, mode: update.ModeCheck, last: &newer},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newUpdateFixture(t, tc.supported)
			if err := update.SaveSettings(f.dir, update.Settings{Mode: tc.mode}); err != nil {
				t.Fatal(err)
			}
			if tc.last != nil {
				f.checker.last, f.checker.checked = *tc.last, true
			}
			resp, err := f.handler.RequestUpdateInstall(t.Context(), &daemonv1.RequestUpdateInstallRequest{})
			_, pending, _ := update.PendingRequest(f.dir)
			if tc.wantCode != "" {
				if code := apiCode(t, err); code != tc.wantCode || pending {
					t.Fatalf("code %q, pending %v; want %q and no request", code, pending, tc.wantCode)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !pending || resp.GetStatus().GetPendingAction() != "install" || f.starter.started != 1 {
				t.Fatalf("pending %v, status %q, triggers %d; want an install request and one trigger",
					pending, resp.GetStatus().GetPendingAction(), f.starter.started)
			}
		})
	}
}

func TestRequestUpdateRollback(t *testing.T) {
	t.Parallel()
	t.Run("nothing to roll back", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		_, err := f.handler.RequestUpdateRollback(t.Context(), &daemonv1.RequestUpdateRollbackRequest{})
		if code := apiCode(t, err); code != apierr.Conflict {
			t.Fatalf("code = %q, want conflict", code)
		}
	})
	t.Run("another release was installed by hand since", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.keepRollbackPointOf(t, "0.9.5")
		resp, err := f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if point := resp.GetStatus().GetRollback(); point != nil {
			t.Errorf("the status offers to go back to %q", point.GetVersion())
		}
		_, err = f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.9.0"))
		f.assertConflict(t, err, false)
	})
	t.Run("a rollback point, with updates off", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		if err := update.SaveSettings(f.dir, update.Settings{Mode: update.ModeOff}); err != nil {
			t.Fatal(err)
		}
		f.keepRollbackPoint(t)
		resp, err := f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.9.0"))
		if err != nil {
			t.Fatal(err)
		}
		st := resp.GetStatus()
		if st.GetPendingAction() != "rollback" || st.GetRollback().GetVersion() != "0.9.0" {
			t.Fatalf("status = %v, want a pending rollback to 0.9.0", st)
		}
		if req, _, err := update.PendingRequest(f.dir); err != nil || req.Version != "0.9.0" {
			t.Fatalf("request = %+v (%v), want it to name 0.9.0", req, err)
		}
	})
	t.Run("another version kept since the page was loaded", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.keepRollbackPoint(t)
		_, err := f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.8.0"))
		f.assertConflict(t, err, false)
	})
	t.Run("during a walk", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.keepRollbackPoint(t)
		end, err := f.updates.HoldRun()
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.9.0"))
		f.assertConflict(t, err, false)
		end()
		if f.starter.started != 0 {
			t.Fatalf("%d triggers after the walk, want none", f.starter.started)
		}
	})
	t.Run("macOS", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, false)
		_, err := f.handler.RequestUpdateRollback(t.Context(), &daemonv1.RequestUpdateRollbackRequest{})
		if code := apiCode(t, err); code != apierr.Precondition {
			t.Fatalf("code = %q, want precondition", code)
		}
	})
}

func rollbackTo(version string) *daemonv1.RequestUpdateRollbackRequest {
	return &daemonv1.RequestUpdateRollbackRequest{Version: version}
}

func (f updateFixture) keepRollbackPoint(t *testing.T) {
	t.Helper()
	f.keepRollbackPointOf(t, "1.0.0")
}

func (f updateFixture) keepRollbackPointOf(t *testing.T, replacedBy string) {
	t.Helper()
	point := `{"version":"0.9.0","replacedBy":"` + replacedBy + `","at":"2026-12-01T00:00:00Z"}`
	if err := os.WriteFile(filepath.Join(f.dir, update.RollbackName), []byte(point), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (f updateFixture) assertConflict(t *testing.T, err error, wantPending bool) {
	t.Helper()
	_, pending, readErr := update.PendingRequest(f.dir)
	if code := apiCode(t, err); code != apierr.Conflict || pending != wantPending || readErr != nil {
		t.Fatalf("code %q, request waiting %v (%v); want conflict and %v", code, pending, readErr, wantPending)
	}
}

// Install and Roll back share one request file, so the second would replace the
// first.
func TestAWaitingRequestIsNotReplaced(t *testing.T) {
	t.Parallel()
	asks := map[string]func(f updateFixture) error{
		"install": func(f updateFixture) error {
			_, err := f.handler.RequestUpdateInstall(context.Background(), &daemonv1.RequestUpdateInstallRequest{})
			return err
		},
		"rollback": func(f updateFixture) error {
			_, err := f.handler.RequestUpdateRollback(context.Background(), rollbackTo("0.9.0"))
			return err
		},
	}
	for first, ask := range asks {
		for second, askAgain := range asks {
			t.Run(first+" then "+second, func(t *testing.T) {
				t.Parallel()
				f := newUpdateFixture(t, true)
				f.checker.last, f.checker.checked = newer, true
				f.keepRollbackPoint(t)
				if err := ask(f); err != nil {
					t.Fatal(err)
				}
				f.assertConflict(t, askAgain(f), true)
				if req, _, _ := update.PendingRequest(f.dir); string(req.Action) != first || f.starter.started != 1 {
					t.Fatalf("waiting: %+v after %d triggers, want the %s after one", req, f.starter.started, first)
				}
			})
		}
	}
}

// A walk that starts before the trigger takes a rollback refuses it for good:
// run later, it would discard what the walk saved.
func TestAWalkDropsAWaitingRollback(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	f.keepRollbackPoint(t)
	if _, err := f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.9.0")); err != nil {
		t.Fatal(err)
	}
	end, err := f.updates.HoldRun()
	if err != nil {
		t.Fatal(err)
	}
	end()
	resp, err := f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	st := resp.GetStatus()
	if st.GetPendingAction() != "" || st.GetLastAttempt().GetOutcome() != string(update.OutcomeRollbackRefused) ||
		st.GetLastAttempt().GetError() == "" || f.starter.started != 1 {
		t.Fatalf("status after the walk = %v, %d triggers; want the refusal and its reason", st, f.starter.started)
	}
}

// An install asked for during a walk waits for it; when the last walk ends the
// daemon raises it again so the trigger runs it then.
func TestRunHoldRaisesAWaitingRequestWhenTheLastWalkEnds(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	first, err := f.updates.HoldRun()
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.updates.HoldRun()
	if err != nil {
		t.Fatal(err)
	}
	f.checker.last, f.checker.checked = newer, true
	resp, err := f.handler.RequestUpdateInstall(t.Context(), &daemonv1.RequestUpdateInstallRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.GetStatus().GetRunActive() {
		t.Error("status does not report the walk")
	}

	asked, _, err := update.PendingRequest(f.dir)
	if err != nil {
		t.Fatal(err)
	}

	first()
	if f.starter.started != 1 {
		t.Fatalf("a walk still holds the lock, yet the request was raised again (%d triggers)", f.starter.started)
	}
	second()
	second()
	req, pending, err := update.PendingRequest(f.dir)
	asked.RequestedAt = req.RequestedAt
	if err != nil || !pending || req != asked || f.starter.started != 2 {
		t.Fatalf("after the last walk: request %+v pending %v (%v), %d triggers; want %+v raised once more",
			req, pending, err, f.starter.started, asked)
	}
}

// plantUndone puts what the updater leaves in the data directory there: the
// record of an update it undid, and the log lines of the same time.
func (f updateFixture) plantUndone(t *testing.T, release string, cause update.Cause, until time.Time) {
	t.Helper()
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	record := update.UndoneUpdate{Version: release, At: at, Reason: "it did not come up", Cause: cause, Until: until}
	if cause == update.CauseNoRoom {
		record.Room = 1 << 30
	}
	for name, v := range map[string]any{
		update.UndoneName:    record,
		update.UndoneLogName: map[string]any{"at": at, "lines": []string{"opening the surveys", "<b>out of memory</b>"}},
	} {
		data, err := json.Marshal(v)
		if err == nil {
			err = os.WriteFile(filepath.Join(f.dir, name), data, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUpdateStatusShowsAnUndoneRelease(t *testing.T) {
	t.Parallel()
	ahead := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	passed := time.Now().Add(-time.Minute).UTC().Truncate(time.Second)
	for name, tc := range map[string]struct {
		mode    update.Mode
		release string
		cause   update.Cause
		until   time.Time
		want    *daemonv1.UndoneUpdate
	}{
		"waits for a newer release": {
			mode: update.ModeAutomatic, release: "1.1.0", cause: update.CauseStartLimit,
			want: &daemonv1.UndoneUpdate{Version: "1.1.0", Cause: "start_limit", Held: true},
		},
		"waits until a date": {
			mode: update.ModeCheck, release: "1.1.0", cause: update.CauseCutShort, until: ahead,
			want: &daemonv1.UndoneUpdate{Version: "1.1.0", Cause: "cut_short", Held: true, Until: ahead.Format(time.RFC3339)},
		},
		"is tried again": {
			mode: update.ModeAutomatic, release: "1.1.0", cause: update.CauseFailed, until: passed,
			want: &daemonv1.UndoneUpdate{Version: "1.1.0", Cause: "failed", Until: passed.Format(time.RFC3339)},
		},
		"waits for room": {
			mode: update.ModeAutomatic, release: "1.1.0", cause: update.CauseNoRoom,
			want: &daemonv1.UndoneUpdate{Version: "1.1.0", Cause: "no_room", Held: true, Room: 1 << 30},
		},
		"updates are off with no room": {
			mode: update.ModeOff, release: "1.1.0", cause: update.CauseNoRoom,
			want: &daemonv1.UndoneUpdate{Version: "1.1.0", Cause: "no_room"},
		},
		"updates are off": {
			mode: update.ModeOff, release: "1.1.0", cause: update.CauseFailed, until: ahead,
			want: &daemonv1.UndoneUpdate{Version: "1.1.0", Cause: "failed"},
		},
		"this version runs now": {mode: update.ModeAutomatic, release: "1.0.0", cause: update.CauseFailed, until: ahead},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newUpdateFixture(t, true)
			if err := update.SaveSettings(f.dir, update.Settings{Mode: tc.mode}); err != nil {
				t.Fatal(err)
			}
			f.plantUndone(t, tc.release, tc.cause, tc.until)
			resp, err := f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{})
			if err != nil {
				t.Fatal(err)
			}
			got := resp.GetStatus().GetUndone()
			if got != nil {
				if got.GetAt() == "" {
					t.Error("no time given")
				}
				got.At = ""
			}
			if !proto.Equal(got, tc.want) {
				t.Errorf("undone = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGetUndoneUpdateLog(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	read := func() []string {
		t.Helper()
		resp, err := f.handler.GetUndoneUpdateLog(t.Context(), &daemonv1.GetUndoneUpdateLogRequest{})
		if err != nil {
			t.Fatal(err)
		}
		return resp.GetLines()
	}
	if lines := read(); len(lines) != 0 {
		t.Errorf("lines %q with nothing undone", lines)
	}
	f.plantUndone(t, "1.1.0", update.CauseStartSilent, time.Time{})
	if want := []string{"opening the surveys", "<b>out of memory</b>"}; !slices.Equal(read(), want) {
		t.Errorf("lines = %q, want %q", read(), want)
	}
}

func (f updateFixture) status(t *testing.T) *daemonv1.UpdateStatus {
	t.Helper()
	resp, err := f.handler.GetUpdateStatus(t.Context(), &daemonv1.GetUpdateStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return resp.GetStatus()
}

func (f updateFixture) assertNoRequest(t *testing.T) {
	t.Helper()
	if req, waiting, err := update.PendingRequest(f.dir); err != nil || waiting {
		t.Errorf("request waiting: %+v (%v), want none", req, err)
	}
}

// eachRequest is an install and a rollback that an administrator can ask for.
func eachRequest(t *testing.T, test func(t *testing.T, f updateFixture, ask func() error)) {
	t.Helper()
	t.Run("install", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.checker.last, f.checker.checked = newer, true
		test(t, f, func() error {
			_, err := f.handler.RequestUpdateInstall(t.Context(), &daemonv1.RequestUpdateInstallRequest{})
			return err
		})
	})
	t.Run("rollback", func(t *testing.T) {
		t.Parallel()
		f := newUpdateFixture(t, true)
		f.keepRollbackPoint(t)
		test(t, f, func() error {
			_, err := f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.9.0"))
			return err
		})
	})
}

// A request the updater would not take is refused before it is saved, the answer
// and the page say what helps, and it can be asked for again once that is done.
func TestARequestNothingTakesIsRefused(t *testing.T) {
	t.Parallel()
	for _, down := range []*update.StarterError{
		{State: update.StarterMissing, Name: "trellisd-update.path"},
		{State: update.StarterOff, Name: "trellisd-update.path", Fix: "sudo enable-it", Shell: "posix"},
		{State: update.StarterFailed, Name: "trellisd-update.path", Fix: "sudo restart-it", Log: "sudo show-log", Shell: "posix"},
	} {
		t.Run(string(down.State), func(t *testing.T) {
			t.Parallel()
			eachRequest(t, func(t *testing.T, f updateFixture, ask func() error) {
				f.starter.down = down
				err := ask()
				f.assertConflict(t, err, false)
				said, _ := apierr.As(err)
				if !strings.Contains(said.Message, "Nothing was changed.") || !strings.Contains(said.Message, down.Name) ||
					!strings.Contains(said.Hint, down.Fix) || !strings.Contains(said.Hint, down.Log) || f.starter.started != 0 {
					t.Errorf("said %q, hint %q, started %d times", said.Message, said.Hint, f.starter.started)
				}
				want := &daemonv1.UpdaterDown{
					State: string(down.State), Name: down.Name, Fix: down.Fix, Log: down.Log, Shell: string(down.Shell),
				}
				if got := f.status(t).GetUpdater(); !proto.Equal(got, want) {
					t.Errorf("updater = %v, want %v", got, want)
				}

				f.starter.down = nil
				if got := f.status(t).GetUpdater(); got != nil {
					t.Errorf("updater = %v once it is ready, want none", got)
				}
				if err = ask(); err != nil {
					t.Errorf("asked again: %v", err)
				}
			})
		})
	}
}

// A request whose updater does not start is withdrawn: the daily run would take it,
// and going back discards what was saved since. The page says so until the next
// attempt.
func TestAFailedStartWithdrawsTheRequest(t *testing.T) {
	t.Parallel()
	eachRequest(t, func(t *testing.T, f updateFixture, ask func() error) {
		f.starter.start = func() error {
			if _, waiting, err := update.PendingRequest(f.dir); err != nil || !waiting {
				t.Errorf("request waiting at the start: %v (%v), want true", waiting, err)
			}
			return &update.StarterError{State: update.StarterFailed, Name: "Trellis Update"}
		}
		f.assertConflict(t, ask(), false)
		if got := f.status(t).GetUpdater(); got.GetState() != "failed" {
			t.Errorf("updater = %v, want the failure", got)
		}
		if err := update.SaveStatus(f.dir, update.Status{
			At: time.Now().Add(time.Second), Outcome: update.OutcomeFailed, From: "1.0.0",
		}); err != nil {
			t.Fatal(err)
		}
		if got := f.status(t).GetUpdater(); got != nil {
			t.Errorf("updater = %v after a later attempt, want none", got)
		}
		f.starter.start = nil
		if err := ask(); err != nil {
			t.Errorf("asked again: %v", err)
		}
	})
}

// The updater has the request already, so the update is under way whatever the
// start said.
func TestAnUpdateThatStartsAfterAll(t *testing.T) {
	t.Parallel()
	eachRequest(t, func(t *testing.T, f updateFixture, ask func() error) {
		f.starter.start = func() error {
			if _, taken, err := update.TakeRequest(f.dir); err != nil || !taken {
				t.Errorf("taken = %v (%v)", taken, err)
			}
			return context.DeadlineExceeded
		}
		if err := ask(); err != nil {
			t.Error(err)
		}
	})
}

// The host can take seconds to say whether the updater is ready, and an open
// settings page asks for it again and again. An install must not wait for that.
func TestTheStatusHoldsNobodyUp(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	f.starter.asked = func() {
		f.starter.asked = nil
		saved := make(chan error, 1)
		go func() {
			_, err := f.handler.SetUpdateMode(context.Background(), &daemonv1.SetUpdateModeRequest{Mode: "off"})
			saved <- err
		}()
		select {
		case err := <-saved:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Error("the question holds up the settings")
		}
	}
	f.status(t)
}

// macOS has no updater to ask for.
func TestNoUpdaterIsAskedForWhereTrellisDoesNotUpdateItself(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, false)
	f.starter.asked = func() { t.Error("the host was asked") }
	if got := f.status(t).GetUpdater(); got != nil {
		t.Errorf("updater = %v, want none", got)
	}
}

// The updater was switched off while an install waited for a walk. The install must
// not run by surprise once it is back; Settings says so.
func TestAnInstallNothingTakesAfterAWalkIsWithdrawn(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	end, err := f.updates.HoldRun()
	if err != nil {
		t.Fatal(err)
	}
	f.checker.last, f.checker.checked = newer, true
	if _, err = f.handler.RequestUpdateInstall(t.Context(), &daemonv1.RequestUpdateInstallRequest{}); err != nil {
		t.Fatal(err)
	}
	f.starter.down = &update.StarterError{State: update.StarterOff, Name: "trellisd-update.path"}
	end()
	f.assertNoRequest(t)
	attempt := f.status(t).GetLastAttempt()
	if attempt.GetOutcome() != "failed" || !strings.Contains(attempt.GetError(), "trellisd-update.path") {
		t.Errorf("last attempt = %v, want a failure that names the updater", attempt)
	}
}

// The page says that nothing took a rollback, and it can be asked for again.
func TestARollbackNothingTookExpires(t *testing.T) {
	t.Parallel()
	f := newUpdateFixture(t, true)
	f.keepRollbackPoint(t)
	if err := update.SaveRequest(f.dir, update.Request{
		Action: update.ActionRollback, Trigger: update.TriggerRequest, Version: "0.9.0",
		RequestedAt: time.Now().Add(-time.Hour), By: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	st := f.status(t)
	if st.GetPendingAction() != "" || st.GetLastAttempt().GetOutcome() != string(update.OutcomeRollbackRefused) {
		t.Fatalf("status = %v, want no request and a refused rollback", st)
	}
	if _, err := f.handler.RequestUpdateRollback(t.Context(), rollbackTo("0.9.0")); err != nil {
		t.Fatal(err)
	}
}
