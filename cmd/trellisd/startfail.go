// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/apierr/classify"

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
	if e := classify.Cause(err); e != nil {
		return e
	}
	hint := "Run trellisd from a terminal to see the full output."
	if logFile != "" {
		hint = "The log has the details: " + logFile
	}
	return apierr.Wrap(err, apierr.Internal, "Trellis could not start: "+err.Error()+".", hint)
}

// reportStartFailure logs why trellisd stopped and tells the operator where
// they will see it: on stderr for a terminal or a service manager, and in a
// dialog for a Finder launch of Trellis.app, whose stderr is /dev/null and
// which has no window of its own until the listener is up.
func reportStartFailure(err error, stderr io.Writer) {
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
