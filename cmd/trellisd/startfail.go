// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"
	"github.com/MustardSeedNetworks/roots/pkg/update"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// alertTimeout bounds how long a start failure waits on the operator's
// dialog before the process exits anyway.
const alertTimeout = 10 * time.Minute

// startFailure is what an operator is told when trellisd stops: what happened
// and the next step. An OS condition gets the classifier's sentence (a port in
// use names the port and the command that finds its owner); anything else is
// the error itself, which on the operator's own machine is the useful text,
// with the log as the next step.
func startFailure(err error, logFile string) *apierr.Error {
	if e, ok := apierr.As(err); ok {
		return e
	}
	if newer, ok := errors.AsType[*survey.NewerError](err); ok {
		return newerSurveys(newer)
	}
	if room, ok := errors.AsType[*survey.RoomError](err); ok {
		return apierr.Wrap(room, apierr.Precondition,
			"Trellis could not start: "+room.Error()+". Your surveys are unchanged.",
			"Free that much space, then start Trellis again.")
	}
	if room, ok := errors.AsType[*update.NoRoomError](err); ok {
		return apierr.Wrap(room, apierr.Precondition,
			"Trellis could not start: this version has to change your surveys, and an update that fails could then not be undone: "+
				room.Error()+". Your surveys are unchanged.",
			"The update puts the previous version back. Free that much space, then update again.")
	}
	if e := classify.Cause(err); e != nil {
		return e
	}
	hint := "Run trellisd from a terminal to see the full output."
	if logFile != "" {
		hint = "The log has the details: " + logFile
	}
	return apierr.Wrap(err, apierr.Internal, "Trellis could not start: "+err.Error()+".", hint)
}

// newerSurveys is what an older Trellis says about surveys a later one changed.
func newerSurveys(err *survey.NewerError) *apierr.Error {
	old, file := "a backup made with it", "FILE"
	if err.Copy != "" {
		old, file = "the copy from before the update", `"`+err.Copy+`"`
	}
	hint := "Install the later version again: it has all your surveys. To use this version instead, stop Trellis and restore " +
		old + ". What you surveyed since is not in it. The command: " + restoreCommandFor(runtime.GOOS) + " " + file
	return apierr.Wrap(err, apierr.Precondition, fmt.Sprintf(
		"A later version of Trellis has changed your surveys (schema %d, and this version reads up to %d). "+
			"This version left them as they are.", err.Schema, err.Known), hint)
}

// restoreCommandFor is the command as Settings > Backup shows it for that system.
func restoreCommandFor(goos string) string {
	switch goos {
	case "darwin":
		return "/Applications/Trellis.app/Contents/MacOS/trellisd restore"
	case "windows":
		return "trellisd restore"
	default:
		return "sudo trellisd restore"
	}
}

// stoppedError is a failure after trellisd was serving: the server itself, or
// a shutdown that outran its grace period. It is not a failed start, so it is
// neither classified nor put in front of the operator as one: quitting
// Trellis.app with a request in flight must not raise a "could not start"
// alert about a peer that did not answer.
type stoppedError struct{ err error }

func (e stoppedError) Error() string { return "trellisd stopped: " + e.err.Error() }
func (e stoppedError) Unwrap() error { return e.err }

// reportExit logs why trellisd exited and tells the operator where they will
// see it. A failed start goes to stderr for a terminal or a service manager,
// and to a dialog for a Finder launch of Trellis.app, whose stderr is
// /dev/null and which has no window of its own until the listener is up. A
// failure after serving began is logged and printed only.
func reportExit(err error, stderr io.Writer) {
	if stopped, ok := errors.AsType[stoppedError](err); ok {
		slog.Error("trellisd stopped with error", "error", stopped.err)
		_, _ = fmt.Fprintf(stderr, "trellisd: %v\n", stopped)
		return
	}
	logFile, logErr := apppaths.LogFile()
	if logErr != nil {
		logFile = ""
	}
	e := startFailure(err, logFile)
	slog.Error("trellisd exited with error", "error", err, "message", e.Message, "hint", e.Hint)
	_, _ = fmt.Fprintf(stderr, "trellisd: %s\n", e.Error())

	exe, exeErr := os.Executable()
	if exeErr != nil || !inAppBundle(exe) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), alertTimeout)
	defer cancel()
	if alertErr := showAlert(ctx, "Trellis could not start", alertBody(e, logFile)); alertErr != nil {
		slog.Warn("could not show the start failure", "error", alertErr)
	}
}

// alertBody is the dialog text: the message, the next step, and the log.
func alertBody(e *apierr.Error, logFile string) string {
	body := e.Message
	if e.Hint != "" {
		body += "\n\nNext step: " + e.Hint
	}
	if logFile != "" && e.Code != apierr.Internal {
		body += "\n\nLog: " + logFile
	}
	return body
}
