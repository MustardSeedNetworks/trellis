// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/authlog"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/lockout"
	"github.com/MustardSeedNetworks/roots/pkg/session"
	"github.com/MustardSeedNetworks/roots/pkg/totp"
)

// totpIssuer names Trellis in the operator's authenticator app.
const totpIssuer = "Trellis"

var (
	// errTOTPCode is a wrong authenticator code. At sign-in it is a 401 on
	// field code, which auth-ui's SignIn tells apart from a spent challenge.
	errTOTPCode = apierr.New(apierr.Unauthenticated,
		"That authenticator code is not correct.",
		"Enter the code your authenticator app shows now; each code works once.").WithField("code")
	// errTOTPConfirmCode is the same mistake while enrolling: the session is
	// fine, so it is a 400 on the field, not a 401.
	errTOTPConfirmCode = apierr.Invalid("code",
		"That authenticator code is not correct.",
		"Enter the code your authenticator app shows now for Trellis.")
	errTOTPChallenge = apierr.New(apierr.Unauthenticated,
		"This sign-in is no longer valid or took too long.", "Sign in again with your password.")
	errTOTPNoEnrolment = apierr.New(apierr.Precondition,
		"There is no authenticator setup in progress for this session.",
		"Start the authenticator setup again.")
	errTOTPEnrolled = apierr.New(apierr.Conflict,
		"An authenticator app is already set up.", "Remove it first to set up a different one.")
	errTOTPNotEnrolled = apierr.New(apierr.Precondition,
		"No authenticator app is set up.", "Reload the page to see the current state.")
	errTOTPLocked = apierr.New(apierr.RateLimited,
		"Too many wrong codes or passwords.", "Wait a few minutes, then try again.")
)

// mfaChallenge answers a correct password when a second factor is enrolled:
// no session yet, only the token the code step redeems.
type mfaChallenge struct {
	MFARequired bool   `json:"mfaRequired"`
	MFAToken    string `json:"mfaToken"`
}

type totpStatus struct {
	Enabled bool `json:"enabled"`
}

type totpEnrolment struct {
	Secret string `json:"secret"`
	URI    string `json:"uri"`
}

type codeBody struct {
	Code string `json:"code"`
}

// totpEnabled reports whether the account has an authenticator enrolled. It
// reads the store each time, so recovery clearing the factor is seen at once.
func (g *Gate) totpEnabled() (bool, error) {
	account, err := g.store.Account()
	if err != nil {
		return false, err
	}
	return account.TOTPSecret != "", nil
}

// checkCode verifies an authenticator code behind the account lock: a wrong
// code counts toward the same lock as a wrong password, and a locked account
// gets no guess at all.
func (g *Gate) checkCode(code string) error {
	release, ok := g.guard.BeginAttempt()
	if !ok {
		return lockout.ErrLocked
	}
	err := g.totp.Verify(code)
	release(!errors.Is(err, totp.ErrInvalidCode))
	return err
}

// codeRefusal logs and answers a refused code; wrong is the answer to a wrong
// one, which differs between sign-in and a signed-in change.
func (g *Gate) codeRefusal(w http.ResponseWriter, r *http.Request, err error, wrong error, client, username string) {
	switch {
	case errors.Is(err, lockout.ErrLocked):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonLocked, client, username)
		writeError(w, r, errTOTPLocked.WithRetryAfter(lockDuration))
	case errors.Is(err, totp.ErrInvalidCode):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, username)
		writeError(w, r, wrong)
	case errors.Is(err, totp.ErrNotEnrolled):
		writeError(w, r, errTOTPNotEnrolled)
	default:
		writeError(w, r, g.fault(err, "The daemon could not check the authenticator code."))
	}
}

// handleLoginTOTP redeems the challenge a correct password earned. The
// challenge is spent whatever the code, so one password buys one guess. The
// code step spends from the same attempt budget as the password step, and a
// completed sign-in returns it, so mistyped codes cost attempts like
// mistyped passwords do.
func (g *Gate) handleLoginTOTP(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		return
	}
	var body struct {
		MFAToken string `json:"mfaToken"`
		Code     string `json:"code"`
	}
	if !decode(w, r, &body) {
		return
	}
	var username string
	tokens, err := g.sessions.FinishSecondFactor(body.MFAToken, func(name string) error {
		username = name
		return g.checkCode(body.Code)
	})
	switch {
	case err == nil:
		g.guard.Reset()
		authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventLogin, client, username)
		g.sendSession(w, r, tokens, username, client)
	case errors.Is(err, session.ErrInvalidToken):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, username)
		writeError(w, r, errTOTPChallenge)
	default:
		g.codeRefusal(w, r, err, errTOTPCode, client, username)
	}
}

// signedIn serves h to a signed-in caller. The session is checked before the
// body is read, so nobody without one makes the daemon hold it, and again once
// it has been read, so h acts for a caller who is signed in now.
func (g *Gate) signedIn(h func(http.ResponseWriter, *http.Request, session.Claims)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client := clientAddr(r)
		if _, ok := g.sessionFor(w, r, client); !ok {
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPasskeyBody))
		if err != nil {
			writeError(w, r, errBadBody.WithCause(err))
			return
		}
		claims, ok := g.sessionFor(w, r, client)
		if !ok {
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		h(w, r, claims)
	})
}

// sessionFor authenticates a request, answering the refusal itself when there
// is no usable session.
func (g *Gate) sessionFor(w http.ResponseWriter, r *http.Request, client string) (session.Claims, bool) {
	claims, err := g.Authenticate(r.Header)
	if err != nil {
		if !errors.Is(err, session.ErrUnavailable) {
			authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		}
		writeError(w, r, refusal(err))
		return session.Claims{}, false
	}
	return claims, true
}

// refuseEndedSession answers a change the account store refused with cause,
// because the session that asked for it has ended.
func (g *Gate) refuseEndedSession(w http.ResponseWriter, r *http.Request, client string, cause error) {
	authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
	writeError(w, r, refusal(cause))
}

// handleTOTPStatus serves behind RequireSession: a read needs no CSRF token.
func (g *Gate) handleTOTPStatus(w http.ResponseWriter, r *http.Request) {
	enabled, err := g.totpEnabled()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, totpStatus{Enabled: enabled})
}

// handleTOTPBegin stages a new secret for this session. It spends a step-up
// token, so a stolen session cookie alone cannot add a factor, and only the
// same session can confirm what it began.
func (g *Gate) handleTOTPBegin(w http.ResponseWriter, r *http.Request, claims session.Claims) {
	client := clientAddr(r)
	if err := g.redeemStepUp(r.Header, claims); err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonScope, client, claims.Username)
		writeError(w, r, err)
		return
	}
	enrolment, err := g.totp.BeginEnrolment(claims.SessionID)
	switch {
	case err == nil:
		apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, totpEnrolment{Secret: enrolment.Secret, URI: enrolment.URI})
	case errors.Is(err, totp.ErrAlreadyEnrolled):
		writeError(w, r, errTOTPEnrolled)
	default:
		writeError(w, r, g.fault(err, "The daemon could not start the authenticator setup."))
	}
}

// handleTOTPConfirm saves the staged secret once its first code verifies. It
// carries no password: it is bound to the begin this same session made.
func (g *Gate) handleTOTPConfirm(w http.ResponseWriter, r *http.Request, claims session.Claims) {
	client := clientAddr(r)
	var body codeBody
	if !decode(w, r, &body) {
		return
	}
	switch err := g.totp.ConfirmEnrolment(claims.SessionID, claims.Epoch, body.Code); {
	case err == nil:
		g.limiter.Reset(client)
		authlog.FactorChanged(r.Context(), slog.Default(), r, authlog.EventFactorEnrolled, authlog.FactorTOTP, client, claims.Username)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, credstore.ErrSessionEnded):
		g.refuseEndedSession(w, r, client, err)
	case errors.Is(err, totp.ErrNoEnrolment):
		writeError(w, r, errTOTPNoEnrolment)
	case errors.Is(err, totp.ErrAlreadyEnrolled):
		writeError(w, r, errTOTPEnrolled)
	case errors.Is(err, totp.ErrInvalidCode):
		writeError(w, r, errTOTPConfirmCode)
	default:
		writeError(w, r, g.fault(err, "The daemon could not save the authenticator app."))
	}
}

// handleTOTPRemove drops the factor. It takes a step-up token (the password)
// and a current code, so neither a stolen session nor a stolen password alone
// removes it.
func (g *Gate) handleTOTPRemove(w http.ResponseWriter, r *http.Request, claims session.Claims) {
	client := clientAddr(r)
	var body codeBody
	if !decode(w, r, &body) {
		return
	}
	if err := g.redeemStepUp(r.Header, claims); err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonScope, client, claims.Username)
		writeError(w, r, err)
		return
	}
	if err := g.checkCode(body.Code); err != nil {
		g.codeRefusal(w, r, err, errTOTPConfirmCode, client, claims.Username)
		return
	}
	switch err := g.totp.Disable(claims.Epoch); {
	case errors.Is(err, credstore.ErrSessionEnded):
		g.refuseEndedSession(w, r, client, err)
		return
	case err != nil:
		writeError(w, r, g.fault(err, "The daemon could not remove the authenticator app."))
		return
	}
	g.limiter.Reset(client)
	authlog.FactorChanged(r.Context(), slog.Default(), r, authlog.EventFactorRemoved, authlog.FactorTOTP, client, claims.Username)
	w.WriteHeader(http.StatusNoContent)
}
