// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/authlog"
	"github.com/MustardSeedNetworks/roots/pkg/passwordchange"
)

var (
	errPasswordSame = apierr.Invalid("newPassword",
		"The new password is the same as the current one.", "Choose a password you are not using now.")
	errPasswordConcurrent = apierr.New(apierr.Conflict,
		"The password was changed by another request.", "Sign in again with the new password.")
	errPasswordBrowserOnly = apierr.New(apierr.PermissionDenied,
		"Only a signed-in session in the Trellis web page can change the password.",
		"Sign in to Trellis in the browser and change it there.")
)

type passwordChangeBody struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// handlePasswordChange replaces the password of the signed-in operator. The
// change ends every session, so the caller gets a new one in its place: new
// cookies and a new CSRF token. When that new session cannot be opened the
// change still stands, and the answer is a 204 that clears the cookies, which
// sends the operator to sign in with the new password.
func (g *Gate) handlePasswordChange(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		return
	}
	claims, ok := g.sessionFor(w, r, client)
	if !ok {
		return
	}
	var body passwordChangeBody
	if !decode(w, r, &body) {
		return
	}
	tokens, err := g.passwords.Change(r.Context(), client, claims, body.CurrentPassword, body.NewPassword)
	switch {
	case err == nil:
		// A passkey reset earned before the change would undo it.
		g.grants.Clear()
		authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventPasswordChanged, client, claims.Username)
		g.sendSession(w, r, tokens, claims.Username, client)
	case errors.Is(err, passwordchange.ErrSignInAgain):
		g.grants.Clear()
		authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventPasswordChanged, client, claims.Username)
		slog.Warn("password changed but no new session could be opened", "username", claims.Username, "error", err)
		g.limiter.Reset(client)
		g.sessions.ClearCookies(w)
		w.WriteHeader(http.StatusNoContent)
	default:
		g.passwordChangeRefusal(w, r, err, client, claims.Username)
	}
}

// passwordChangeRefusal logs and answers a change Change refused.
func (g *Gate) passwordChangeRefusal(w http.ResponseWriter, r *http.Request, err error, client, username string) {
	switch {
	case errors.Is(err, passwordchange.ErrWrongPassword):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, username)
		writeError(w, r, errStepUpPassword)
	case errors.Is(err, passwordchange.ErrLocked):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonLocked, client, username)
		writeError(w, r, errTOTPLocked.WithRetryAfter(lockDuration))
	case errors.Is(err, passwordchange.ErrBusy):
		writeError(w, r, errRateLimited.WithRetryAfter(verifyWait))
	case errors.Is(err, passwordchange.ErrBrowserOnly):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonScope, client, username)
		writeError(w, r, errPasswordBrowserOnly)
	case errors.Is(err, passwordchange.ErrSamePassword):
		writeError(w, r, errPasswordSame)
	case errors.Is(err, passwordchange.ErrPolicy) && policyRefusal("newPassword", err) != nil:
		writeError(w, r, policyRefusal("newPassword", err))
	case errors.Is(err, passwordchange.ErrConcurrent):
		writeError(w, r, errPasswordConcurrent)
	default:
		writeError(w, r, g.fault(err, "The daemon could not change the password."))
	}
}
