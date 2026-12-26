// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/lockout"
	"github.com/MustardSeedNetworks/roots/pkg/passwordpolicy"
	"github.com/MustardSeedNetworks/roots/pkg/ratelimit"
	"github.com/MustardSeedNetworks/roots/pkg/session"
)

// maxAuthBody bounds an auth request body. Credentials are small; anything
// larger is not a login.
const maxAuthBody = 4 << 10

// decode reads a JSON body into v, answering 400 itself when it cannot.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAuthBody)).Decode(v); err != nil {
		writeError(w, r, errBadBody.WithCause(err))
		return false
	}
	return true
}

// writeError answers in the fleet's error shape (roots ADR-0006): the
// operator's sentence, the next step and a request ID, with the cause logged
// under that ID. These routes sit outside the Connect interceptor, so they
// write it themselves.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	apierr.Write(w, r, slog.Default(), err)
}

// Refusals the forms show. The sentences are the operator's; the cause, when
// there is one, goes to the log.
var (
	errBadBody = apierr.New(apierr.InvalidInput,
		"The daemon could not read the request.", "Reload the page, then try again.")
	errRateLimited = apierr.New(apierr.RateLimited,
		"Too many attempts from this address.", "Wait a few minutes, then try again.")
	// A wrong password and a locked account are answered alike, byte for
	// byte bar the request ID, so the answer never says which; the hint covers
	// both, and only the log records the true reason (authlog.Forbidden).
	errCredentials = apierr.New(apierr.Unauthenticated,
		"That username and password do not match.",
		fmt.Sprintf("Check the username and password. After %d failed attempts sign-in pauses for %d minutes. "+
			"If the password is lost, use Forgot password.", maxFailures, int(lockDuration.Minutes())))
	errSessionEnded = apierr.New(apierr.Unauthenticated,
		"Your session has ended.", "Sign in again.")
	errAccountUnread = apierr.New(apierr.Unavailable,
		"The daemon could not read its account store just now.",
		"Try again in a moment. If this goes on, restart Trellis.")
	errSessionRenewed = apierr.New(apierr.Conflict,
		"Another tab has just renewed this session.", "Try again.")
	errClaimed = apierr.New(apierr.Conflict,
		"Trellis is already set up.", "Sign in with the operator account instead.")
	errUnclaimed = apierr.New(apierr.Precondition,
		"Trellis is not set up yet, so there is no password to recover.",
		"Reload the page and set Trellis up with the setup code.")
	errSetupUpdates = apierr.Invalid("updates",
		"Choose whether Trellis looks for updates.",
		"Pick On or Off on the setup page, then try again.")
	errSetupCode = apierr.Invalid("code",
		"That setup code does not match the one in the file.",
		"Copy the code from the setup-code file named on this page, then try again.")
	errSetupCodeExpired = apierr.New(apierr.Precondition,
		"That setup code expired.",
		"A new code is in the same file. Copy it, then try again.").WithField("code")
	errRecoveryToken = apierr.Invalid("token",
		"That recovery token is not valid.",
		"Create the request file again for a new token, then try again.")
	errLogoutForged = apierr.New(apierr.PermissionDenied,
		"The sign-out did not carry this session's security token.",
		"Reload the page, then sign out again.")
)

// choiceError is a refused username or password choice, in the words the
// form shows; anything else is the daemon failing to store the account.
func (g *Gate) choiceError(err error) error {
	switch {
	case errors.Is(err, lockout.ErrBusy):
		return errRateLimited.WithCause(err)
	case errors.Is(err, credstore.ErrUsername):
		return apierr.Invalid("username", "That username cannot be used.",
			fmt.Sprintf("Use 1 to %d characters, with no spaces.", credstore.MaxUsernameRunes))
	}
	if refusal := policyRefusal("password", err); refusal != nil {
		return refusal
	}
	return g.fault(err, "The daemon could not save the account.")
}

// policyRefusal is the password policy's refusal of err on field, in the words
// the form shows, or nil when err is not one.
func policyRefusal(field string, err error) *apierr.Error {
	switch {
	case errors.Is(err, passwordpolicy.ErrTooShort):
		return apierr.Invalid(field, "That password is too short.",
			fmt.Sprintf("Use at least %d characters.", passwordpolicy.MinLength))
	case errors.Is(err, passwordpolicy.ErrTooLong):
		return apierr.Invalid(field, "That password is too long.", "Use a shorter passphrase.")
	case errors.Is(err, passwordpolicy.ErrBreached):
		return apierr.Invalid(field, "That password appears in a known data breach.",
			"Choose a password you have not used anywhere else.")
	case errors.Is(err, passwordpolicy.ErrTooWeak):
		return apierr.Invalid(field, "That password is too easy to guess.",
			"Try a longer passphrase of unrelated words.")
	}
	return nil
}

// sessionRefusal answers a session that did not pass. One whose account could
// not be read goes on, so it is no 401, which the page takes for its end.
func sessionRefusal(err error) *apierr.Error {
	if errors.Is(err, session.ErrUnavailable) {
		return errAccountUnread.WithCause(err)
	}
	return errSessionEnded.WithCause(err)
}

// fault is a failure of the daemon's own: the store, the session keys. The
// next step is the log line the request ID finds.
func (g *Gate) fault(err error, message string) *apierr.Error {
	if errors.Is(err, session.ErrUnavailable) {
		return errAccountUnread.WithCause(err)
	}
	return apierr.Wrap(err, apierr.Internal, message, g.faultHint)
}

// clientAddr is the rate-limiter key. It is the transport peer, never a
// forwarded header: Trellis sits in front of no proxy, so a header here would
// be an attacker-chosen limiter key. The zero TrustedProxies trusts no one and
// canonicalises the peer, so one client has one key.
func clientAddr(r *http.Request) string {
	return ratelimit.TrustedProxies{}.ClientIP(r)
}
