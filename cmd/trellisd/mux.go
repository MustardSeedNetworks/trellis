// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"log/slog"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/MustardSeedNetworks/roots/pkg/apierr"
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
	// health serves the liveness and readiness probes and the signed-in
	// health report.
	health *api.Health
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
	// service manager the liveness and readiness probes without credentials,
	// the operator has to be able to load the setup and login pages, and the
	// certificate a browser is warned about has to be downloadable before
	// anyone signs in.
	mux.Handle(api.LivePath, getOnly(deps.health.LiveHandler()))
	mux.Handle(api.ReadyPath, getOnly(deps.health.ReadyHandler()))
	mux.Handle(buildinfo.Path, buildinfo.Handler(version.Build, func() map[string]string {
		return map[string]string{"tlsFingerprint": deps.tlsFingerprint(), buildinfo.StartedAtKey: deps.startedAt}
	}))
	mux.Handle("GET "+fleet.SiblingsPath, deps.gate.RequireSession(deps.siblings.Handler()))
	mux.Handle("GET "+api.ReadinessPath, deps.gate.RequireSession(deps.readiness))
	mux.Handle(api.HealthPath, getOnly(deps.gate.RequireSession(deps.health.Handler())))
	mux.Handle("GET "+certificatePath, certificateHandler(deps.certPath))
	mux.HandleFunc("/api/", handleUnknownAddress)
	mux.Handle("/", deps.ui)

	return mux
}

// handleUnknownAddress answers an API address without a route. The UI's catch-all
// would answer it with the page and a 200, which a script takes for success.
func handleUnknownAddress(w http.ResponseWriter, r *http.Request) {
	apierr.Write(w, r, slog.Default(), apierr.New(apierr.NotFound,
		"Trellis has nothing at this address for this kind of request.",
		"Check the address and the method for a typo."))
}

// getOnly refuses every method but GET and HEAD with a 405, ahead of any
// session check, so a probe sending the wrong verb learns that rather than
// being sent to log in. A "GET " pattern cannot do it here: the UI's catch-all
// would answer the other methods.
func getOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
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
	daemonv1connect.DaemonServiceSetUpdateModeProcedure,
	daemonv1connect.DaemonServiceRequestUpdateInstallProcedure,
	daemonv1connect.DaemonServiceRequestUpdateRollbackProcedure,
}

func mountRPC(mux *http.ServeMux, server *connect.Server) {
	connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(maxUploadBytes))
}
