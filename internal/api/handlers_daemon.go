// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// DaemonConfig is the effective, non-secret configuration the daemon reports
// about itself. It is a closed struct of plain facts rather than a view of the
// environment, so nothing secret can reach the wire by being added to the
// environment: the credential, the TLS key and the session secrets have no
// field to travel in.
type DaemonConfig struct {
	ListenAddr string
	DataDir    string
	LogFile    string
	// StartedAt is when this run of the daemon started, as /__version
	// reports it (roots buildinfo.StartedAt).
	StartedAt string
	// Restart asks the daemon to shut down gracefully and start again. It
	// returns at once; the shutdown waits for the answer to be sent. Nil
	// means this daemon cannot restart itself.
	Restart func()
}

// DaemonServiceHandler serves the daemon's own configuration, restarts it on
// request, chooses the Wi-Fi adapter it surveys with, and serves the update
// surface.
type DaemonServiceHandler struct {
	cfg      DaemonConfig
	adapters *captureadapter.Controller
	updates  *Updates
}

// NewDaemonServiceHandler reports cfg, which is fixed for the life of this
// run: nothing about it changes after the listener is bound. The capture
// adapter, and so the capture mode, is adapters' and changes when the
// operator chooses another.
func NewDaemonServiceHandler(
	cfg DaemonConfig, adapters *captureadapter.Controller, updates *Updates,
) *DaemonServiceHandler {
	return &DaemonServiceHandler{cfg: cfg, adapters: adapters, updates: updates}
}

// GetConfig returns the daemon's effective non-secret configuration.
func (h *DaemonServiceHandler) GetConfig(
	_ context.Context,
	_ *daemonv1.GetConfigRequest,
) (*daemonv1.GetConfigResponse, error) {
	return &daemonv1.GetConfigResponse{
		ListenAddr:  h.cfg.ListenAddr,
		DataDir:     h.cfg.DataDir,
		CaptureMode: h.adapters.Mode(),
		LogFile:     h.cfg.LogFile,
	}, nil
}

// errNoRestart answers a daemon composed without a restart hook, which only a
// test or a tool builds.
var errNoRestart = apierr.New(apierr.Unavailable, "This Trellis cannot restart itself.",
	"Restart it the way it was started: quit and reopen Trellis, or restart its service.")

// RestartDaemon restarts the daemon in place. The step-up and the session are
// the gate's to check before this runs (cmd/trellisd lists it as a host
// action); here it only answers with this run's startedAt and asks for the
// restart, which the graceful shutdown lets this answer finish before.
func (h *DaemonServiceHandler) RestartDaemon(
	_ context.Context,
	_ *daemonv1.RestartDaemonRequest,
) (*daemonv1.RestartDaemonResponse, error) {
	if h.cfg.Restart == nil {
		return nil, errNoRestart
	}
	h.cfg.Restart()
	return &daemonv1.RestartDaemonResponse{StartedAt: h.cfg.StartedAt}, nil
}
