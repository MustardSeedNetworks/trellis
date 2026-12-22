// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// The readiness failures. Anonymous callers read them, so they name nothing
// about the host; the log line beside each holds the cause.
var (
	errStoreUnavailable = errors.New("survey store is not answering")
	errUnclaimed        = errors.New("operator account is not set up")
	errAccountUnread    = errors.New("operator account cannot be read")
)

// pinger is the survey store's side of the store check.
type pinger interface {
	Ping(ctx context.Context) error
}

// healthChecks are what trellisd must have before it can take a survey, each
// read from state the daemon already holds and none needing a credential.
//
// An unclaimed daemon is not ready: it serves only the setup page, and no
// survey can be taken until the operator account exists. A readiness probe
// that called it ready would send a surveyor to a daemon that cannot serve
// them. Liveness stays green, so nothing restarts a daemon waiting for setup.
func healthChecks(surveys pinger, store *credstore.Store) []api.HealthCheck {
	return []api.HealthCheck{
		{Name: "surveyStore", Run: func(ctx context.Context) error {
			if err := surveys.Ping(ctx); err != nil {
				slog.Warn("readiness: the survey store did not answer", "error", err)
				return errStoreUnavailable
			}
			return nil
		}},
		{Name: "operatorAccount", Run: func(context.Context) error {
			claimed, err := auth.Claimed(store)
			if err != nil {
				slog.Warn("readiness: the operator account could not be read", "error", err)
				return errAccountUnread
			}
			if !claimed {
				return errUnclaimed
			}
			return nil
		}},
	}
}
