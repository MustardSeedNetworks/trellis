// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime"
	"slices"
	"syscall"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/lockout"
	"github.com/MustardSeedNetworks/roots/pkg/passwordpolicy"
	"github.com/MustardSeedNetworks/roots/pkg/ratelimit"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/session"

	"github.com/MustardSeedNetworks/trellis/internal/i18n"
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
// write it themselves. An error that is no refusal is a fault, and all faults
// read alike.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	apierr.Write(w, r, slog.Default(), err)
}

// Refusals the forms show. The sentences are the operator's; the cause, when
// there is one, goes to the log.
var (
	errBadBody     = i18n.Refuse(apierr.InvalidInput, i18n.RefusedRequestUnreadable, nil)
	errRateLimited = i18n.Refuse(apierr.RateLimited, i18n.RefusedSignInRateLimited, nil)
	// A wrong password and a locked account are answered alike, byte for
	// byte bar the request ID, so the answer never says which; the hint covers
	// both, and only the log records the true reason (authlog.Forbidden).
	errCredentials      = i18n.Refuse(apierr.Unauthenticated, i18n.RefusedCredentialsRefused, apierr.Values{"attempts": maxFailures, "minutes": int(lockDuration.Minutes())})
	errSessionEnded     = i18n.Refuse(apierr.Unauthenticated, i18n.RefusedSessionEnded, nil)
	errAccountUnread    = i18n.Refuse(apierr.Unavailable, i18n.RefusedAccountUnreadable, nil)
	errSessionRenewed   = i18n.Refuse(apierr.Conflict, i18n.RefusedSessionRenewedElsewhere, nil)
	errClaimed          = i18n.Refuse(apierr.Conflict, i18n.RefusedAlreadySetUp, nil)
	errUnclaimed        = i18n.Refuse(apierr.Precondition, i18n.RefusedNotSetUp, nil)
	errSetupUpdates     = i18n.Refuse(apierr.InvalidInput, i18n.RefusedSetupUpdatesUnchosen, nil).WithField("updates")
	errSetupCode        = i18n.Refuse(apierr.InvalidInput, i18n.RefusedSetupCodeWrong, nil).WithField("code")
	errSetupCodeExpired = i18n.Refuse(apierr.Precondition, i18n.RefusedSetupCodeExpired, nil).WithField("code")
	errRecoveryToken    = i18n.Refuse(apierr.InvalidInput, i18n.RefusedRecoveryTokenRefused, nil).WithField("token")
	errLogoutForged     = i18n.Refuse(apierr.PermissionDenied, i18n.RefusedSignOutNotProven, nil)
)

// choiceError is a refused username or password choice, in the words the
// form shows, or why the account could not be stored.
func choiceError(err error) error {
	switch {
	case errors.Is(err, lockout.ErrBusy):
		return errRateLimited.WithCause(err)
	case errors.Is(err, credstore.ErrUsername):
		return i18n.Refuse(apierr.InvalidInput, i18n.RefusedUsernameUnusable,
			apierr.Values{"max": credstore.MaxUsernameRunes}).WithField("username")
	}
	if refusal := policyRefusal("password", err); refusal != nil {
		return refusal
	}
	if refusal := dataFolderRefusal(err); refusal != nil {
		return refusal
	}
	return fault(err, "the daemon could not save the account")
}

// policyRefusal is the password policy's refusal of err on field, in the words
// the form shows, or nil when err is not one.
func policyRefusal(field string, err error) *apierr.Error {
	why, values := i18n.Refusal(""), apierr.Values(nil)
	switch {
	case errors.Is(err, passwordpolicy.ErrTooShort):
		why, values = i18n.RefusedPasswordTooShort, apierr.Values{"min": passwordpolicy.MinLength}
	case errors.Is(err, passwordpolicy.ErrTooLong):
		why = i18n.RefusedPasswordTooLong
	case errors.Is(err, passwordpolicy.ErrBreached):
		why = i18n.RefusedPasswordBreached
	case errors.Is(err, passwordpolicy.ErrTooWeak):
		why = i18n.RefusedPasswordTooWeak
	default:
		return nil
	}
	return i18n.Refuse(apierr.InvalidInput, why, values).WithField(field)
}

// sessionRefusal answers a session that did not pass. One whose account could
// not be read goes on, so it is no 401, which the page takes for its end.
func sessionRefusal(err error) *apierr.Error {
	if errors.Is(err, session.ErrUnavailable) {
		return errAccountUnread.WithCause(err)
	}
	return errSessionEnded.WithCause(err)
}

// dataFolderRefusal is why the data folder cannot be written to, when the person
// at the computer can put it right, or nil. It answers setup and recovery, before
// anybody is signed in, so the path stays in the log.
func dataFolderRefusal(err error) *apierr.Error {
	var why i18n.Refusal
	cause := classify.Cause(err)
	switch {
	case diskFull(err):
		why = i18n.RefusedDataFolderFull
	case cause != nil && cause.Text != nil && cause.Text.Code == classify.TextReadOnly:
		why = i18n.RefusedDataFolderReadOnly
	case errors.Is(err, fs.ErrPermission):
		why = i18n.RefusedDataFolderDenied
	case untrusted(err):
		why = i18n.RefusedDataFolderUntrusted
	default:
		return nil
	}
	return i18n.Refuse(apierr.Unavailable, why, nil).WithCause(err)
}

// diskFull reports whether the system refused a write for want of room.
func diskFull(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	if runtime.GOOS == "windows" {
		const handleDiskFull, diskFull = 39, 112 // ERROR_HANDLE_DISK_FULL, ERROR_DISK_FULL
		return errno == handleDiskFull || errno == diskFull
	}
	return errno == syscall.ENOSPC || errno == syscall.EDQUOT
}

// securedirReasons are why securedir refuses a file or folder.
var securedirReasons = []error{securedir.ErrUntrustedOwner, securedir.ErrUnsafeAccess, securedir.ErrReparsePoint}

// untrusted reports whether securedir refused a file or folder that another
// account owns or can change, or that is a link.
func untrusted(err error) bool {
	return slices.ContainsFunc(securedirReasons, func(reason error) bool { return errors.Is(err, reason) })
}

// setupUnavailable is why there is no setup code to enter.
func setupUnavailable(err error) *apierr.Error {
	if refusal := dataFolderRefusal(err); refusal != nil {
		return refusal
	}
	return i18n.Refuse(apierr.Unavailable, i18n.RefusedSetupUnavailable, nil).WithCause(err)
}

// recoveryUnavailable is why a recovery request got no token.
func recoveryUnavailable(err error) *apierr.Error {
	if untrusted(err) {
		return i18n.Refuse(apierr.Unavailable, i18n.RefusedRecoveryFileUntrusted, nil).WithCause(err)
	}
	if errors.Is(err, fs.ErrPermission) {
		return i18n.Refuse(apierr.Unavailable, i18n.RefusedRecoveryFileDenied, nil).WithCause(err)
	}
	if refusal := dataFolderRefusal(err); refusal != nil {
		return refusal
	}
	return i18n.Refuse(apierr.Unavailable, i18n.RefusedRecoveryUnavailable, nil).WithCause(err)
}

// noTokenCause tells the causes of a refused recovery request apart. It leaves
// the error's text out: a failed write names a new temporary file on each try.
type noTokenCause struct {
	refusal string
	reason  error
}

func causeOf(refusal *apierr.Error) noTokenCause {
	cause := noTokenCause{refusal: refusal.Text.Code}
	var errno syscall.Errno
	if errors.As(refusal, &errno) {
		cause.reason = errno
	}
	for _, reason := range securedirReasons {
		if errors.Is(refusal, reason) {
			cause.reason = reason
		}
	}
	return cause
}

// fault is a failure of the daemon's own: the store, the session keys. What
// failed is the log's; writeError answers with the request ID that finds it. An
// account that could not be read is no fault: it may be readable again at once.
func fault(err error, what string) error {
	err = fmt.Errorf("%s: %w", what, err)
	if errors.Is(err, session.ErrUnavailable) {
		return errAccountUnread.WithCause(err)
	}
	return err
}

// clientAddr is the rate-limiter key. It is the transport peer, never a
// forwarded header: Trellis sits in front of no proxy, so a header here would
// be an attacker-chosen limiter key. The zero TrustedProxies trusts no one and
// canonicalises the peer, so one client has one key.
func clientAddr(r *http.Request) string {
	return ratelimit.TrustedProxies{}.ClientIP(r)
}
