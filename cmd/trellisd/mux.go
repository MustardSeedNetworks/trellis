// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"log/slog"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/fleet"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1/daemonv1connect"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1/surveyv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/rpcerr"
	"github.com/MustardSeedNetworks/trellis/internal/version"
)

// muxDeps is what the daemon's routing needs from the rest of run().
//
// ui is injected rather than read from the embedded bundle so that a test can
// compose the same mux without a built frontend.
type muxDeps struct {
	survey surveyv1connect.SurveyServiceHandler
	daemon daemonv1connect.DaemonServiceHandler
	gate   *auth.Gate
	ui     http.Handler
	// tlsFingerprint is the served certificate's, for /__version. A func, not
	// a string: a renewed certificate is served without a restart.
	tlsFingerprint func() string
	// startedAt is when this run started, for /__version: the UI waits for it
	// to change to know a restart has finished.
	startedAt string
	// certPath is the served certificate's file, for the Trust this
	// certificate download.
	certPath string
	// siblings finds the other Mustard Seed apps on this host, for the rail's
	// app switcher. Served behind a session, unlike the routes around it.
	siblings *fleet.Directory
	// readiness is the host-readiness report, served behind a session: it
	// names the host's adapters and what it is missing.
	readiness http.Handler
}

// newMux builds the daemon's routing, including the auth interceptor the
// survey service is served behind.
//
// It is a function rather than eight lines inside run() because the wiring is
// the security boundary: which handler is wrapped in the gate's interceptor,
// and which routes are deliberately outside it. Inline, nothing could assert
// any of that without starting the whole daemon, so nothing did (#520).
func newMux(deps muxDeps) *http.ServeMux {
	mux := http.NewServeMux()
	server := newRPCServer(deps.gate)
	surveyv1connect.RegisterSurveyServiceHandler(server, deps.survey)
	daemonv1connect.RegisterDaemonServiceHandler(server, deps.daemon)
	mountRPC(mux, server)
	deps.gate.RegisterRoutes(mux)

	// Outside the gate on purpose: a deployment check reads the version and a
	// health probe reads /healthz without credentials, the operator has to be
	// able to load the setup and login pages, and the certificate a browser is
	// warned about has to be downloadable before anyone signs in.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle(buildinfo.Path, buildinfo.Handler(version.Build, func() map[string]string {
		return map[string]string{"tlsFingerprint": deps.tlsFingerprint(), buildinfo.StartedAtKey: deps.startedAt}
	}))
	mux.Handle("GET "+fleet.SiblingsPath, deps.gate.RequireSession(deps.siblings.Handler()))
	mux.Handle("GET "+api.ReadinessPath, deps.gate.RequireSession(deps.readiness))
	mux.Handle("GET "+certificatePath, certificateHandler(deps.certPath))
	mux.Handle("/", deps.ui)

	return mux
}

// newRPCServer is the Connect server the daemon dispatches RPCs on: inside the
// error interceptor, which logs and shapes every failure including the gate's,
// and behind the gate's interceptor. mountRPC serves it with the upload cap.
//
// They are named rather than inline so that a test can register a test-only
// procedure on a server built and mounted the way production's is. That is
// deliberately the only seam: a test still cannot supply interceptors or
// options of its own (#520), and a procedure registered through anything else
// would assert nothing about what the daemon actually serves.
func newRPCServer(gate *auth.Gate) *connect.Server {
	return connect.NewServer(rpcerr.Interceptor(slog.Default()), gate.Interceptor(hostActions...))
}

// hostActions are the RPCs that change the computer trellisd runs on rather
// than survey data. Each needs a password step-up on top of the session
// (msn-owner-decisions §29); the gate enforces it, this list is the policy.
var hostActions = []string{
	daemonv1connect.DaemonServiceRestartDaemonProcedure,
	daemonv1connect.DaemonServiceApproveCaptureAdapterProcedure,
	daemonv1connect.DaemonServiceWithdrawCaptureAdapterApprovalProcedure,
}

func mountRPC(mux *http.ServeMux, server *connect.Server) {
	connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(maxUploadBytes))
}
