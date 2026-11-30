// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/lockout"
	"github.com/MustardSeedNetworks/foundation/pkg/passwordpolicy"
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

// writeError answers in the fleet's error shape (foundation ADR-0006): the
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
	errClaimed = apierr.New(apierr.Conflict,
		"Trellis is already set up.", "Sign in with the operator account instead.")
	errUnclaimed = apierr.New(apierr.Precondition,
		"Trellis is not set up yet, so there is no password to recover.",
		"Reload the page and set Trellis up with the setup code.")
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
	case errors.Is(err, ErrInvalidUsername):
		return apierr.Invalid("username", "That username cannot be used.",
			fmt.Sprintf("Use 1 to %d printable characters, with no leading or trailing spaces.", MaxUsernameLength))
	case errors.Is(err, passwordpolicy.ErrTooShort):
		return apierr.Invalid("password", "That password is too short.",
			fmt.Sprintf("Use at least %d characters.", passwordpolicy.MinLength))
	case errors.Is(err, passwordpolicy.ErrTooLong):
		return apierr.Invalid("password", "That password is too long.", "Use a shorter passphrase.")
	case errors.Is(err, passwordpolicy.ErrBreached):
		return apierr.Invalid("password", "That password appears in a known data breach.",
			"Choose a password you have not used anywhere else.")
	case errors.Is(err, passwordpolicy.ErrTooWeak):
		return apierr.Invalid("password", "That password is too easy to guess.",
			"Try a longer passphrase of unrelated words.")
	}
	return g.fault(err, "The daemon could not save the account.")
}

// fault is a failure of the daemon's own: the store, the session keys. The
// next step is the log line the request ID finds.
func (g *Gate) fault(err error, message string) *apierr.Error {
	return apierr.Wrap(err, apierr.Internal, message, g.faultHint)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// Encoding these fixed shapes cannot fail, and the status is already written.
	_ = json.NewEncoder(w).Encode(body)
}

// clientAddr is the rate-limiter key. It is the transport peer, never a
// forwarded header: Trellis sits in front of no proxy, so a header here would
// be an attacker-chosen limiter key.
func clientAddr(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
