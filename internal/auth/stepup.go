// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/authlog"
	"github.com/MustardSeedNetworks/foundation/pkg/credstore"
	"github.com/MustardSeedNetworks/foundation/pkg/lockout"
	"github.com/MustardSeedNetworks/foundation/pkg/session"
	"github.com/MustardSeedNetworks/foundation/pkg/stepup"
)

// HeaderStepUp carries a step-up token on the one host action it confirms
// (msn-owner-decisions §29, foundation pkg/stepup). The operator re-enters the
// password at POST /api/v1/auth/step-up; the token is bound to that browser session,
// good for five minutes and spent on first use, so a stolen session cookie
// alone cannot change the host.
const HeaderStepUp = "X-Trellis-Step-Up"

var (
	// errStepUpRequired asks for the password again. Its field names the
	// header, so the UI tells it apart from every other refusal and prompts
	// instead of failing.
	errStepUpRequired = apierr.New(apierr.PermissionDenied,
		"This action changes the computer Trellis runs on, so Trellis needs your password again.",
		fmt.Sprintf("Enter your password to confirm; the confirmation is good for one action within %d minutes.",
			int(stepup.Lifetime.Minutes()))).WithField(HeaderStepUp)
	// errStepUpPassword is a wrong password at the step-up prompt: a 403 on
	// the password field, not a 401, because the session is still valid.
	errStepUpPassword = apierr.New(apierr.PermissionDenied, "That password is not correct.",
		fmt.Sprintf("Re-enter your password. After %d wrong passwords in a row, sign-in and confirmation pause for %d minutes.",
			maxFailures, int(lockDuration.Minutes()))).WithField("password")
	errStepUpBrowserOnly = apierr.New(apierr.PermissionDenied,
		"Only a signed-in session in the Trellis web page can confirm this action with a password.",
		"Sign in to Trellis in the browser and run the action there.")
)

// stepUpResponse is one token for one host action and when it stops working.
type stepUpResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// handleStepUp re-checks the operator's password for the caller's browser
// session and returns a step-up token. It is CSRF-checked like any RPC, spends
// from the auth attempt budget, and a wrong password counts toward the same
// lock as a failed sign-in. A correct one does not clear that count (the next
// completed sign-in does), so a step-up never forgives someone else's wrong
// guesses at the sign-in page.
func (g *Gate) handleStepUp(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		return
	}
	claims, err := g.Authenticate(r.Header)
	if err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, refusal(err))
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}
	account, err := g.store.Account()
	switch {
	case errors.Is(err, credstore.ErrUnclaimed):
		writeError(w, r, errUnclaimed)
		return
	case err != nil:
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}

	token, expires, err := g.stepups.Grant(r.Context(), client, claims, account.PasswordHash, body.Password)
	switch {
	case err == nil:
		g.limiter.Reset(client)
		slog.InfoContext(r.Context(), "password re-entered to confirm a host action",
			"event", "auth.step_up", "username", claims.Username, "client", client)
		apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, stepUpResponse{Token: token, ExpiresAt: expires.UTC()})
	case errors.Is(err, stepup.ErrBrowserOnly):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonScope, client, claims.Username)
		writeError(w, r, errStepUpBrowserOnly)
	case errors.Is(err, lockout.ErrBusy):
		writeError(w, r, errRateLimited.WithRetryAfter(verifyWait))
	case errors.Is(err, lockout.ErrLocked):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonLocked, client, claims.Username)
		writeError(w, r, errStepUpPassword)
	case errors.Is(err, lockout.ErrInvalidCredentials):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, claims.Username)
		writeError(w, r, errStepUpPassword)
	default:
		writeError(w, r, g.fault(err, "The daemon could not check the password."))
	}
}

// redeemStepUp spends the step-up token a host action carries, refusing the
// action when it has none for this session.
func (g *Gate) redeemStepUp(h http.Header, c session.Claims) error {
	if err := g.stepups.Redeem(c, h.Get(HeaderStepUp)); err != nil {
		if errors.Is(err, stepup.ErrBrowserOnly) {
			return errStepUpBrowserOnly.WithCause(err)
		}
		return errStepUpRequired.WithCause(err)
	}
	return nil
}
