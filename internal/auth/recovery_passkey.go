// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/authlog"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/passkey"
	"github.com/MustardSeedNetworks/roots/pkg/recovery"
)

// Passkey recovery (roots pkg/recovery) is "Forgot password" for an operator
// with a passkey: begin starts a discoverable ceremony, finish verifies the
// assertion and earns a short-lived grant, complete spends the grant on a new
// password. No step opens a session, and none reads one: a session the
// browser holds changes nothing here. The account keeps its authenticator app
// and passkeys, since the operator has just proved one; the new password ends
// every session. Recovery from the host file stays the way back for an
// operator with no passkey or a lost one.
//
// The three routes carry no CSRF token: there is no session to key one to.
// What stands in for it: each spends from the auth attempt budget, the
// password hash runs under the lockout guard's caps, and the cookie that
// binds the steps to one browser is HttpOnly, Secure and SameSite=Strict, so
// another site cannot make the browser send it. A refused proof spends an
// attempt and is logged but never counts toward the password lock: it is not
// a password guess.

const recoveryGrantCookie = "trellis_recovery_grant"

var recoveryCeremony = passkey.CookieScope{
	Purpose: passkey.Recovery, Name: "trellis_passkey_recovery", Path: "/api/v1/recovery/passkey/finish",
}

var (
	errRecoveryPasskey = apierr.New(apierr.Unauthenticated,
		"That passkey does not reset the password of this Trellis.",
		"Choose the passkey you added in Trellis, or use the recovery file on this computer.")
	errRecoveryGrant = apierr.New(apierr.Unauthenticated,
		"The passkey check expired before the new password was saved.",
		"Prove the passkey again, then choose the new password within five minutes.")
)

// grantCookie binds a grant to the browser that proved the passkey. It
// travels only to the route that spends the grant.
func grantCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     recoveryGrantCookie,
		Value:    value,
		Path:     "/api/v1/recovery/passkey/complete",
		MaxAge:   maxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

// handleRecoveryPasskeyBegin starts a ceremony whose proof only earns a
// password reset, never a session.
func (g *Gate) handleRecoveryPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	if !g.passkeyPreSession(w, r, clientAddr(r)) {
		return
	}
	options, ceremony, err := g.passkeys.service.BeginLogin()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not start the passkey check."))
		return
	}
	cookie, err := g.passkeys.ceremonies.Begin(*ceremony, "", "", recoveryCeremony)
	if err != nil {
		writeError(w, r, errPasskeyBusy.WithCause(err))
		return
	}
	http.SetCookie(w, cookie)
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, options.Response)
}

// handleRecoveryPasskeyFinish verifies the assertion and answers a grant
// bound to this browser.
func (g *Gate) handleRecoveryPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.passkeyPreSession(w, r, client) {
		return
	}
	ceremony, spent, ok := g.passkeys.ceremonies.Finish(r.Header, "", "", recoveryCeremony)
	http.SetCookie(w, spent)
	if !ok {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errRecoveryPasskey.WithCause(passkey.ErrInvalidSession))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPasskeyBody)
	_, credential, err := g.passkeys.service.FinishLogin(g.store.ResolvePasskey, ceremony, r)
	if err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errRecoveryPasskey.WithCause(err))
		return
	}
	if err := g.store.UsePasskey(*credential, g.now()); err != nil {
		writeError(w, r, g.fault(err, "The daemon could not record the passkey check."))
		return
	}
	account, err := g.store.Account()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	browser := rand.Text()
	grant, err := g.grants.Issue(account.Username, browser)
	if err != nil {
		writeError(w, r, errPasskeyBusy.WithCause(err))
		return
	}
	http.SetCookie(w, grantCookie(browser, int(recovery.GrantTTL.Seconds())))
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, grant)
}

// handleRecoveryPasskeyComplete spends a grant on a new password. A spent,
// expired or foreign grant is 401; a password the policy refuses is 400 on
// field password and leaves the grant usable until it expires.
func (g *Gate) handleRecoveryPasskeyComplete(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.passkeyPreSession(w, r, client) {
		return
	}
	var body recovery.PasskeyCompleteRequest
	if !decode(w, r, &body) {
		return
	}
	var browser string
	if cookie, err := r.Cookie(recoveryGrantCookie); err == nil {
		browser = cookie.Value
	}
	var username string
	err := g.grants.Redeem(r.Context(), body.Grant, browser, func(ctx context.Context, account string) error {
		username = account
		return g.applyPasskeyRecovery(ctx, client, account, body.Password)
	})
	switch {
	case err == nil:
		http.SetCookie(w, grantCookie("", -1))
		g.guard.Reset()
		g.limiter.Reset(client)
		authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventRecovery, client, username)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, recovery.ErrNoGrant):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errRecoveryGrant.WithCause(err))
	default:
		writeError(w, r, g.choiceError(err))
	}
}

// applyPasskeyRecovery sets the new password while the grant is held: policy,
// the capped hash, then the store, whose epoch moves with the hash. Every
// session ends, and a passkey ceremony begun before cannot finish after.
func (g *Gate) applyPasskeyRecovery(ctx context.Context, client, username, plaintext string) error {
	account, err := g.store.Account()
	if err != nil {
		return err
	}
	if !sameUsername(username, account.Username) {
		return recovery.ErrNoGrant
	}
	if err := CheckPassword(ctx, account.Username, plaintext); err != nil {
		return err
	}
	hash, err := g.cappedHash(ctx, client)(plaintext)
	if err != nil {
		return err
	}
	if err := g.store.Update(func(a *credstore.Account) error {
		a.PasswordHash = hash
		return nil
	}); err != nil {
		return err
	}
	g.sessions.RevokeAll()
	g.passkeys.ceremonies.Clear()
	slog.Info("password reset with a passkey; sessions ended", "username", account.Username)
	return nil
}
