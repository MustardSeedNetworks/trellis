// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/authlog"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/passkey"
	"github.com/MustardSeedNetworks/roots/pkg/session"
)

// Passkeys are a way to sign in instead of the password, never a second
// factor: a passkey sign-in is complete on its own, and the authenticator app
// stays the only second factor after a password. The relying party is the
// origin the operator browses to (TRELLIS_PUBLIC_ORIGIN, else
// https://localhost on the bound port), and a browser on any other origin is
// told why passkeys are off rather than offered a prompt that cannot work.

// passkeyDisplayName names Trellis in the browser's passkey prompt.
const passkeyDisplayName = "Trellis"

// maxPasskeyBody bounds a WebAuthn response: an attestation or assertion with
// its client data is a few kilobytes at most.
const maxPasskeyBody = 32 << 10

// Each ceremony's cookie travels only to the route that finishes it.
var (
	registerCeremony = passkey.CookieScope{
		Purpose: passkey.Registration, Name: "trellis_passkey_register", Path: "/api/v1/auth/passkeys/finish",
	}
	loginCeremony = passkey.CookieScope{
		Purpose: passkey.Login, Name: "trellis_passkey_login", Path: "/api/v1/auth/login/passkey/finish",
	}
)

var (
	errPasskeyUnavailable = apierr.New(apierr.Unavailable,
		"Passkeys are off for this Trellis.",
		"Open Trellis at the address it names for passkeys, or sign in with your password.")
	errPasskeyBusy = apierr.New(apierr.Unavailable,
		"Too many passkey prompts are open at once.", "Wait a minute, then try again.")
	// errPasskeyUnknown is a passkey no account here holds, or an assertion
	// that did not verify. auth-ui's SignIn tells it apart by its 401.
	errPasskeyUnknown = apierr.New(apierr.Unauthenticated,
		"That passkey does not sign in to this Trellis.",
		"Choose the passkey you added in Trellis, or sign in with your password.")
	errPasskeyCeremony = apierr.New(apierr.Precondition,
		"This passkey prompt is no longer valid or took too long.", "Start again.")
	errPasskeyRejected = apierr.Invalid("credential",
		"The browser's passkey could not be verified.", "Start again and use the same browser window.")
	errPasskeyName = apierr.Invalid("name",
		"Name the passkey in 1 to 64 characters.", "Use a name you will recognise, such as the device it is on.")
	errPasskeyNotFound = apierr.New(apierr.NotFound,
		"That passkey is not on this account.", "Reload the page to see the current list.")
)

// passkeys is the relying party and its pending ceremonies, set once the
// daemon knows the port it serves on.
type passkeys struct {
	service    *passkey.Service
	origin     string
	ceremonies *passkey.Store
}

// ValidatePublicOrigin checks an operator-configured passkey origin at load,
// so a typo stops the daemon with its reason rather than leaving passkeys
// quietly off: it must be a canonical HTTPS origin whose host is a name, not
// an IP address.
func ValidatePublicOrigin(origin string) error {
	_, err := passkey.New(passkey.ConfigFor(origin, 0, passkeyDisplayName))
	return err
}

// EnablePasskeys turns passkeys on for publicOrigin, or for
// https://localhost on port when the operator configured none. Call it before
// the server starts: the routes read it without a lock.
func (g *Gate) EnablePasskeys(publicOrigin string, port int) error {
	cfg := passkey.ConfigFor(publicOrigin, port, passkeyDisplayName)
	service, err := passkey.New(cfg)
	if err != nil {
		return err
	}
	g.passkeys = &passkeys{service: service, origin: cfg.Origin, ceremonies: passkey.NewStore()}
	return nil
}

// passkeyOrigin is the origin passkeys work on, "" when they are off.
func (g *Gate) passkeyOrigin() string {
	if g.passkeys == nil {
		return ""
	}
	return g.passkeys.origin
}

// passkeyEntry is one row of the account's passkey list (auth-ui PasskeyEntry).
type passkeyEntry struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

type passkeyName struct {
	Name string `json:"name"`
}

type passkeyRegistration struct {
	Name       string          `json:"name"`
	Credential json.RawMessage `json:"credential"`
}

// validPasskeyName trims name and checks it fits the store's bound.
func validPasskeyName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	return name, name != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= credstore.MaxPasskeyNameRunes
}

// userHandle is the ceremony binding's account: the WebAuthn user handle,
// byte for byte, as roots compares it with the registration session's.
func userHandle(account credstore.Account) string {
	return string(account.UserHandle)
}

// passkeySession authenticates a signed-in passkey request with passkeys on,
// answering the refusal itself otherwise.
func (g *Gate) passkeySession(w http.ResponseWriter, r *http.Request, client string) (session.Claims, bool) {
	claims, ok := g.sessionFor(w, r, client)
	if !ok {
		return session.Claims{}, false
	}
	if g.passkeys == nil {
		writeError(w, r, errPasskeyUnavailable)
		return session.Claims{}, false
	}
	return claims, true
}

// handlePasskeyList serves behind RequireSession: a read needs no CSRF token.
func (g *Gate) handlePasskeyList(w http.ResponseWriter, r *http.Request) {
	account, err := g.store.Account()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	entries := make([]passkeyEntry, 0, len(account.Passkeys))
	for _, p := range account.Passkeys {
		entry := passkeyEntry{ID: p.ID(), Name: p.Name, CreatedAt: p.CreatedAt.UTC()}
		if !p.LastUsedAt.IsZero() {
			used := p.LastUsedAt.UTC()
			entry.LastUsedAt = &used
		}
		entries = append(entries, entry)
	}
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, entries)
}

// handlePasskeyBegin starts adding a passkey. It spends a step-up token, so a
// stolen session cookie alone cannot add a way in, and the ceremony is bound
// to this browser session: only it can finish what it began.
func (g *Gate) handlePasskeyBegin(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	claims, ok := g.passkeySession(w, r, client)
	if !ok {
		return
	}
	if err := g.redeemStepUp(r.Header, claims); err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonScope, client, claims.Username)
		writeError(w, r, err)
		return
	}
	account, err := g.store.Account()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	options, ceremony, err := g.passkeys.service.BeginRegistration(account.WebAuthnUser())
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not start the passkey setup."))
		return
	}
	cookie, err := g.passkeys.ceremonies.Begin(*ceremony, userHandle(account), claims.SessionID, registerCeremony)
	if err != nil {
		writeError(w, r, errPasskeyBusy.WithCause(err))
		return
	}
	http.SetCookie(w, cookie)
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, options.Response)
}

// handlePasskeyFinish verifies the new credential against the ceremony this
// session began and saves it under the operator's name for it.
func (g *Gate) handlePasskeyFinish(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	claims, ok := g.passkeySession(w, r, client)
	if !ok {
		return
	}
	var body passkeyRegistration
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPasskeyBody)).Decode(&body); err != nil {
		writeError(w, r, errBadBody.WithCause(err))
		return
	}
	name, valid := validPasskeyName(body.Name)
	if !valid {
		writeError(w, r, errPasskeyName)
		return
	}
	account, err := g.store.Account()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	ceremony, spent, ok := g.passkeys.ceremonies.Finish(r.Header, userHandle(account), claims.SessionID, registerCeremony)
	http.SetCookie(w, spent)
	if !ok {
		writeError(w, r, errPasskeyCeremony)
		return
	}
	credential, err := g.passkeys.service.FinishRegistration(account.WebAuthnUser(), ceremony, withBody(r, body.Credential))
	if err != nil {
		slog.Warn("passkey registration rejected", "username", claims.Username, "error", err)
		writeError(w, r, errPasskeyRejected.WithCause(err))
		return
	}
	switch _, err := g.store.AddPasskey(name, *credential, g.now()); {
	case err == nil:
		authlog.FactorChanged(r.Context(), slog.With("name", name), r, authlog.EventFactorEnrolled, authlog.FactorPasskey, client, claims.Username)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, credstore.ErrInvalid):
		// One the account already holds (the authenticator was told to
		// exclude it), or a record past the store's bounds.
		writeError(w, r, errPasskeyRejected.WithCause(err))
	default:
		writeError(w, r, g.fault(err, "The daemon could not save the passkey."))
	}
}

// handlePasskeyRename changes a passkey's name. A name is no way in, so it
// takes the session and its CSRF token but no password.
func (g *Gate) handlePasskeyRename(w http.ResponseWriter, r *http.Request) {
	claims, ok := g.sessionFor(w, r, clientAddr(r))
	if !ok {
		return
	}
	var body passkeyName
	if !decode(w, r, &body) {
		return
	}
	name, valid := validPasskeyName(body.Name)
	if !valid {
		writeError(w, r, errPasskeyName)
		return
	}
	switch err := g.store.RenamePasskey(r.PathValue("id"), name); {
	case err == nil:
		slog.Info("passkey renamed", "username", claims.Username, "name", name)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, credstore.ErrPasskeyUnknown):
		writeError(w, r, errPasskeyNotFound)
	default:
		writeError(w, r, g.fault(err, "The daemon could not rename the passkey."))
	}
}

// handlePasskeyRemove deletes a passkey. It spends a step-up token. Removing
// the last one is allowed: the password is always a way in.
func (g *Gate) handlePasskeyRemove(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	claims, ok := g.sessionFor(w, r, client)
	if !ok {
		return
	}
	if err := g.redeemStepUp(r.Header, claims); err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonScope, client, claims.Username)
		writeError(w, r, err)
		return
	}
	switch err := g.store.RemovePasskey(r.PathValue("id")); {
	case err == nil:
		authlog.FactorChanged(r.Context(), slog.Default(), r, authlog.EventFactorRemoved, authlog.FactorPasskey, client, claims.Username)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, credstore.ErrPasskeyUnknown):
		writeError(w, r, errPasskeyNotFound)
	default:
		writeError(w, r, g.fault(err, "The daemon could not remove the passkey."))
	}
}

// passkeyPreSession refuses a pre-session passkey request the daemon cannot
// serve: over the attempt budget, passkeys off, or nobody set up yet.
func (g *Gate) passkeyPreSession(w http.ResponseWriter, r *http.Request, client string) bool {
	if !g.allowAttempt(w, r, client) {
		return false
	}
	if g.passkeys == nil {
		writeError(w, r, errPasskeyUnavailable)
		return false
	}
	if !g.claimed() {
		writeError(w, r, errUnclaimed)
		return false
	}
	return true
}

// handleLoginPasskeyBegin starts a username-free sign-in: the browser offers
// whichever passkey it holds for this relying party.
func (g *Gate) handleLoginPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	if !g.passkeyPreSession(w, r, clientAddr(r)) {
		return
	}
	options, ceremony, err := g.passkeys.service.BeginLogin()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not start the passkey sign-in."))
		return
	}
	cookie, err := g.passkeys.ceremonies.Begin(*ceremony, "", "", loginCeremony)
	if err != nil {
		writeError(w, r, errPasskeyBusy.WithCause(err))
		return
	}
	http.SetCookie(w, cookie)
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, options.Response)
}

// handleLoginPasskeyFinish verifies the assertion and opens a session. The
// password lock does not stop it, and its success lifts that lock: a passkey
// proves the operator without the password an attacker was guessing. A failed
// assertion is no password guess, so it spends from the attempt budget and
// is logged, but does not count toward the lock.
func (g *Gate) handleLoginPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.passkeyPreSession(w, r, client) {
		return
	}
	ceremony, spent, ok := g.passkeys.ceremonies.Finish(r.Header, "", "", loginCeremony)
	http.SetCookie(w, spent)
	if !ok {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errPasskeyUnknown.WithCause(passkey.ErrInvalidSession))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPasskeyBody)
	_, credential, err := g.passkeys.service.FinishLogin(g.store.ResolvePasskey, ceremony, r)
	if err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errPasskeyUnknown.WithCause(err))
		return
	}
	if err := g.store.UsePasskey(*credential, g.now()); err != nil {
		writeError(w, r, g.fault(err, "The daemon could not record the passkey sign-in."))
		return
	}
	account, err := g.store.Account()
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	g.guard.Reset()
	authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventLogin, client, account.Username)
	g.issueSession(w, r, account.Username, client)
}

// withBody is r with body in place of its own, for the WebAuthn library,
// which reads the credential from a request.
func withBody(r *http.Request, body []byte) *http.Request {
	clone := r.Clone(r.Context())
	clone.Body = io.NopCloser(bytes.NewReader(body))
	clone.ContentLength = int64(len(body))
	return clone
}
