// SPDX-License-Identifier: BUSL-1.1

// Package rpcerr puts every failed RPC on the fleet's actionable-error shape
// (foundation ADR-0006): logged once with its cause and a request ID, sent as
// a Connect error whose message is the operator's sentence and whose Msn-Error
// header carries the code, the next step and that ID.
package rpcerr

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect/v2"
	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/httpserver/route"
)

// Interceptor is the one place an RPC failure is logged and shaped
// (ADR-0006 in foundation). Every error a handler or the auth gate returns
// goes through apierr.Resolve, which logs the cause under a request ID, and
// leaves as a Connect error whose message is the operator's sentence and whose
// Msn-Error header carries the code, the next step and that request ID. An
// error that is not an *apierr.Error is an internal fault: the client is told
// so and given the ID, and the raw text stays in the log.
//
// It must be the outermost interceptor, so the gate's refusals are shaped and
// logged the same way.
func Interceptor(logger *slog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			err := next(ctx, spec, stream)
			if err == nil {
				return nil
			}
			// A client that hung up is not a failure anyone will read; the
			// transport answers it as cancelled whatever is returned.
			if ctx.Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
				logger.DebugContext(ctx, "request ended by the client", "procedure", spec.Procedure)
				return err
			}
			resolved, id := apierr.Resolve(ctx, logger.With("procedure", spec.Procedure), transportError(err))
			ce := connect.NewError(connect.Code(resolved.Code.ConnectCode()), resolved.Message).WithCause(err)
			if info, ok := connect.CallInfoForServerContext(ctx); ok {
				info.ResponseHeader().Set(apierr.ConnectMetaKey, resolved.ConnectMeta(id))
				info.ResponseHeader().Set(route.RequestIDHeader, id)
			}
			return ce
		}
	}
}

// transportError gives an error Connect itself authored an operator's
// sentence: a request too large to read, one the daemon could not decode, or a
// procedure this daemon's version does not implement. Everything else is
// returned as it is.
func transportError(err error) error {
	if _, ok := apierr.As(err); ok {
		return err
	}
	var ce *connect.Error
	if !errors.As(err, &ce) {
		return err
	}
	switch ce.Code() {
	case connect.CodeResourceExhausted:
		return apierr.Wrap(err, apierr.InvalidInput,
			"The request is larger than the daemon accepts.",
			"Upload a smaller file: export one floor at a time, or reduce the floor plan image.")
	case connect.CodeInvalidArgument:
		return apierr.Wrap(err, apierr.InvalidInput,
			"The daemon could not read the request.",
			"Reload the page so the interface matches this daemon, then retry.")
	case connect.CodeUnimplemented:
		return apierr.Wrap(err, apierr.Precondition,
			"This daemon does not support that action.",
			"Update Trellis so the daemon and the interface are the same version, then reload the page.")
	}
	return err
}
