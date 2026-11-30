// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"

	"github.com/MustardSeedNetworks/foundation/pkg/lockout"
	"github.com/MustardSeedNetworks/foundation/pkg/passwordpolicy"
)

// maxAuthBody bounds an auth request body. Credentials are small; anything
// larger is not a login.
const maxAuthBody = 4 << 10

// decode reads a JSON body into v, answering 400 itself when it cannot.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAuthBody)).Decode(v); err != nil {
		writeAuthError(w, http.StatusBadRequest, reasonInvalid)
		return false
	}
	return true
}

// writeChoiceError answers a refused username or password choice with the
// reason the form words.
func writeChoiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, lockout.ErrBusy):
		writeAuthError(w, http.StatusTooManyRequests, reasonRateLimited)
	case errors.Is(err, ErrInvalidUsername):
		writeAuthError(w, http.StatusBadRequest, reasonUsername)
	case errors.Is(err, passwordpolicy.ErrTooShort):
		writeAuthError(w, http.StatusBadRequest, reasonTooShort)
	case errors.Is(err, passwordpolicy.ErrTooLong):
		writeAuthError(w, http.StatusBadRequest, reasonTooLong)
	case errors.Is(err, passwordpolicy.ErrTooWeak), errors.Is(err, passwordpolicy.ErrBreached):
		writeAuthError(w, http.StatusBadRequest, reasonTooWeak)
	default:
		slog.Error("could not store the account", "error", err)
		writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
	}
}

// writeAuthError answers with a machine reason the UI translates. There is no
// display text on the wire.
func writeAuthError(w http.ResponseWriter, status int, reason string) {
	writeJSON(w, status, map[string]string{"error": reason})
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
