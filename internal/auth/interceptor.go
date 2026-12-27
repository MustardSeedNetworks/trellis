// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"context"
	"errors"
	"maps"
	"net/http"

	"connectrpc.com/connect/v2"
	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/session"
)

// Interceptor authenticates every RPC against the gate.
//
// Trellis serves its API over Connect rather than the REST handlers Seed and
// Stem wrap, so the fleet's auth middleware becomes an interceptor. Everything
// behind it is survey data; the UI bundle, the liveness and readiness probes
// and /__version stay outside it, because the operator has to be able to load
// the login page and a deployment check has to read the version without
// credentials.
//
// CSRF is checked on every RPC, not only on the mutating ones. Connect carries
// reads and writes over the same POST, so there is no method to discriminate on
// and no reason to leave the read path as the exception.
// It is a connect.ServerInterceptor, which wraps every RPC the server
// dispatches whatever its stream type, so a streaming RPC cannot reach its
// handler unauthenticated (#521). The session is checked from the headers of the
// request before any message is read, and again after each message, so a handler
// acts for a caller who is signed in when the message is complete.
// What a handler sends is not checked: by then it has acted, and a refusal would
// hide that from the caller. So a stream that only sends would outlive its
// session; Trellis serves none.
//
// hostActions are the procedures that change the computer the daemon runs on
// rather than survey data. Each also needs a step-up token (HeaderStepUp)
// minted for the caller's session; which procedures they are is the caller's
// policy, the mechanism is the gate's.
func (g *Gate) Interceptor(hostActions ...string) connect.ServerInterceptor {
	guarded := make(map[string]bool, len(hostActions))
	for _, procedure := range hostActions {
		guarded[procedure] = true
	}
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			// A transport that dispatches without call info has no
			// credentials to check, so the call is refused rather than
			// served.
			info, ok := connect.CallInfoForServerContext(ctx)
			if !ok {
				return refusal(ErrUnauthenticated)
			}
			header := http.Header(maps.Collect(info.RequestHeader().All()))
			claims, err := g.Authenticate(header)
			if err != nil {
				return refusal(err)
			}
			if guarded[spec.Procedure] {
				if err := g.redeemStepUp(header, claims); err != nil {
					return err
				}
			}
			return next(context.WithValue(ctx, usernameKey{}, claims.Username), spec,
				checkedStream{ServerStream: stream, gate: g, header: header})
		}
	}
}

// checkedStream hands the handler a message only while the caller's session is
// in force.
type checkedStream struct {
	connect.ServerStream

	gate   *Gate
	header http.Header
}

func (s checkedStream) Receive(msg any) error {
	if err := s.ServerStream.Receive(msg); err != nil {
		return err
	}
	if _, err := s.gate.Authenticate(s.header); err != nil {
		return refusal(err)
	}
	return nil
}

type usernameKey struct{}

// Username is the signed-in operator an RPC is served for, for the audit
// line a handler writes; empty outside the interceptor.
func Username(ctx context.Context) string {
	name, _ := ctx.Value(usernameKey{}).(string)
	return name
}

// refusal maps an authentication failure to the operator's error, without
// saying which half of the session check failed. The API's error interceptor
// logs it and puts it on the wire.
//
// A session that is present but not proven to be the caller's is
// permission_denied, not unauthenticated: the difference is what stops the UI
// answering a missing CSRF token by sending the operator back to the login
// page, which would never fix it. Its field names the header, so the page can
// tell it from "you may not do this": another tab that renewed the session left
// this one with the old token, and reading the session gives it the new one.
func refusal(err error) error {
	if errors.Is(err, ErrCSRF) {
		return apierr.Wrap(err, apierr.PermissionDenied,
			"The request did not carry this session's security token.",
			"Reload the page, then retry.").WithField(HeaderCSRFToken)
	}
	if errors.Is(err, session.ErrUnavailable) {
		return sessionRefusal(err)
	}
	return apierr.Wrap(err, apierr.Unauthenticated,
		"You are not signed in, or your session has ended.",
		"Sign in again, then retry.")
}
