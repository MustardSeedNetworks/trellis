// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/authlog"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/csrf"
	"github.com/MustardSeedNetworks/roots/pkg/lockout"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/passwordchange"
	"github.com/MustardSeedNetworks/roots/pkg/ratelimit"
	"github.com/MustardSeedNetworks/roots/pkg/recovery"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/session"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/roots/pkg/stepup"
	"github.com/MustardSeedNetworks/roots/pkg/totp"
	"github.com/MustardSeedNetworks/roots/pkg/update"
)

// HeaderCSRFToken is the header carrying the per-session CSRF token, the same
// name Seed, Stem and NIAC use.
const HeaderCSRFToken = "X-CSRF-Token"

// Authentication attempt budget: five tries per quarter hour per client,
// matching the fleet's auth limiter. Every unauthenticated route that checks
// a caller-supplied secret (login, refresh, setup, recovery) spends from it.
// A success returns the budget, so a browser refreshing on a timer never
// spends it.
const (
	LoginAttemptLimit  = 5
	LoginAttemptWindow = 15 * time.Minute
)

// Session and lockout policy.
const (
	// SessionLifetime is how long a login lasts, however often it refreshes.
	// It is the week the refresh token used to live.
	SessionLifetime = 7 * 24 * time.Hour

	// Five consecutive wrong passwords lock password logins for a quarter
	// hour, the same window as the per-client budget.
	maxFailures  = 5
	lockDuration = 15 * time.Minute
	// A password hash holds 64 MiB. Trellis runs on a surveyor's laptop, so
	// the global cap is four (256 MiB worst case) and one client gets two.
	maxVerifiesPerClient  = 2
	maxConcurrentVerifies = 4
	verifyWait            = 5 * time.Second

	sessionIssuer = "trellis"
	cookiePrefix  = "trellis"
)

var (
	// ErrUnauthenticated indicates the request carried no usable session.
	ErrUnauthenticated = errors.New("not authenticated")
	// ErrCSRF indicates a session without a valid CSRF token for it.
	ErrCSRF = errors.New("missing or invalid CSRF token")
)

// Gate is the daemon's authentication surface: setup, login, refresh,
// logout and recovery, and the check every RPC goes through afterwards.
type Gate struct {
	// dataDir is where the setup choice for updates is saved.
	dataDir  string
	store    *credstore.Store
	sessions *session.Manager
	csrf     *csrf.Manager
	limiter  *ratelimit.Limiter
	guard    *lockout.Guard
	setup    *setupcode.Manager
	recovery *recovery.Manager
	stepups  *stepup.Store
	totp     *totp.Authenticator
	// passwords changes the signed-in operator's password.
	passwords *passwordchange.Changer
	// passkeys is nil until EnablePasskeys, and stays nil when they are off.
	passkeys *passkeys
	// grants are the password resets passkey proofs earned.
	grants *recovery.Grants
	// now is the clock the authenticator checks codes against; a test sets it.
	now func() time.Time
	// hash is password.Hash; a test swaps it to count and time what reaches
	// it. Setup and recovery call it through cappedHash.
	hash func(string) (string, error)
	// faultHint is the next step for a failure of the daemon's own: the log
	// that holds the cause under the request ID.
	faultHint string
}

// NewGate returns the gate for the account in store, keeping its setup code
// and recovery token under dataDir. An unclaimed store gets a setup code at
// once, and its path is logged, so the operator starting the daemon can find
// it. A setup code that cannot be written does not stop the daemon: the setup
// page explains it through setup/status, and its Retry writes one as soon as
// the directory is repaired. logFile is where the daemon logs, named in the next step of a fault on
// the auth routes; "" means its own output.
func NewGate(dataDir string, store *credstore.Store, trust securedir.Options, logFile string) (*Gate, error) {
	paths := PathsFor(dataDir)
	setup, err := setupcode.New(paths.Setup, setupcode.DefaultTTL, setupcode.Options{Trust: trust})
	if err != nil {
		return nil, err
	}
	rec, err := recovery.New(paths.Recovery, recovery.DefaultTTL, recovery.Options{Trust: trust})
	if err != nil {
		return nil, fmt.Errorf("prepare the recovery directory: %w", err)
	}
	guard, err := lockout.New(lockout.Config{
		MaxFailures:           maxFailures,
		LockDuration:          lockDuration,
		MaxVerifiesPerClient:  maxVerifiesPerClient,
		MaxConcurrentVerifies: maxConcurrentVerifies,
		VerifyWait:            verifyWait,
	})
	if err != nil {
		return nil, err
	}
	key, err := session.NewKey()
	if err != nil {
		return nil, err
	}
	csrfManager := csrf.NewManager()
	sessions, err := session.New(session.Config{
		Key:          key,
		Issuer:       sessionIssuer,
		CookiePrefix: cookiePrefix,
		Lifetime:     SessionLifetime,
		Epoch:        accountEpoch(store),
		CSRF:         csrfManager,
	})
	if err != nil {
		csrfManager.Stop()
		return nil, err
	}

	g := &Gate{
		dataDir:   dataDir,
		store:     store,
		sessions:  sessions,
		csrf:      csrfManager,
		limiter:   ratelimit.New(ratelimit.Config{Limit: LoginAttemptLimit, Window: LoginAttemptWindow}),
		guard:     guard,
		setup:     setup,
		recovery:  rec,
		grants:    recovery.NewGrants(),
		stepups:   stepup.New(guard, nil),
		now:       time.Now,
		hash:      password.Hash,
		faultHint: faultHint(logFile),
	}
	g.passwords = &passwordchange.Changer{
		Guard: guard, Store: store, Sessions: sessions, UserInputs: []string{policyProductInput},
	}
	g.totp = totp.New(store, totpIssuer, func() time.Time { return g.now() })
	claimed, err := Claimed(store)
	if err != nil {
		g.Close()
		return nil, err
	}
	if !claimed {
		// A failure is logged by setupCode; setup/status tries again.
		_, _ = g.setupCode()
	}
	return g, nil
}

// accountEpoch is the session epoch for a name: the account's own, or 0, which
// no token matches, for any other name or an unclaimed store. An error means
// that the store could not be read, which says nothing about the account.
func accountEpoch(store *credstore.Store) func(ctx context.Context, name string) (uint64, error) {
	return func(_ context.Context, name string) (uint64, error) {
		account, err := store.Account()
		switch {
		case errors.Is(err, credstore.ErrUnclaimed):
			return 0, nil
		case err != nil:
			return 0, err
		case !sameUsername(name, account.Username):
			return 0, nil
		}
		return account.Epoch, nil
	}
}

// Close releases the gate's background workers.
func (g *Gate) Close() { g.csrf.Stop() }

// RegisterRoutes adds the auth surface to mux, on the first-run and session
// routes every product serves. These routes are the only ones reachable
// without a session, along with the UI itself, /health/live, /health/ready and
// /__version: the operator has to be able to load the setup and login pages,
// and a deployment check has to be able to read the version.
func (g *Gate) RegisterRoutes(mux *http.ServeMux) {
	for _, rt := range g.routes() {
		mux.Handle(rt.pattern, rt.handler)
	}
}

type authRoute struct {
	pattern string
	handler http.Handler
}

func (g *Gate) routes() []authRoute {
	return []authRoute{
		{"GET /api/v1/setup/status", http.HandlerFunc(g.handleSetupStatus)},
		{"POST /api/v1/setup/complete", http.HandlerFunc(g.handleSetup)},
		{"GET /api/v1/recovery/status", http.HandlerFunc(g.handleRecoveryStatus)},
		{"POST /api/v1/recovery/complete", http.HandlerFunc(g.handleRecover)},
		{"POST /api/v1/recovery/passkey/begin", http.HandlerFunc(g.handleRecoveryPasskeyBegin)},
		{"POST /api/v1/recovery/passkey/finish", http.HandlerFunc(g.handleRecoveryPasskeyFinish)},
		{"POST /api/v1/recovery/passkey/complete", http.HandlerFunc(g.handleRecoveryPasskeyComplete)},
		{"GET /api/v1/auth/session", http.HandlerFunc(g.handleSession)},
		{"POST /api/v1/auth/login", http.HandlerFunc(g.handleLogin)},
		{"POST /api/v1/auth/logout", http.HandlerFunc(g.handleLogout)},
		{"POST /api/v1/auth/refresh", http.HandlerFunc(g.handleRefresh)},
		{"POST /api/v1/auth/step-up", g.limited(g.signedIn(g.handleStepUp))},
		{"POST /api/v1/auth/login/totp", http.HandlerFunc(g.handleLoginTOTP)},
		{"GET /api/v1/auth/totp", g.RequireSession(http.HandlerFunc(g.handleTOTPStatus))},
		{"POST /api/v1/auth/totp/begin", g.signedIn(g.handleTOTPBegin)},
		{"POST /api/v1/auth/totp/confirm", g.limited(g.signedIn(g.handleTOTPConfirm))},
		{"POST /api/v1/auth/totp/remove", g.limited(g.signedIn(g.handleTOTPRemove))},
		{"POST /api/v1/auth/password", g.limited(g.signedIn(g.handlePasswordChange))},
		{"POST /api/v1/auth/login/passkey/begin", http.HandlerFunc(g.handleLoginPasskeyBegin)},
		{"POST /api/v1/auth/login/passkey/finish", http.HandlerFunc(g.handleLoginPasskeyFinish)},
		{"GET /api/v1/auth/passkeys", g.RequireSession(http.HandlerFunc(g.handlePasskeyList))},
		{"POST /api/v1/auth/passkeys/begin", g.signedIn(g.handlePasskeyBegin)},
		{"POST /api/v1/auth/passkeys/finish", g.signedIn(g.handlePasskeyFinish)},
		{"PATCH /api/v1/auth/passkeys/{id}", g.signedIn(g.handlePasskeyRename)},
		{"DELETE /api/v1/auth/passkeys/{id}", g.signedIn(g.handlePasskeyRemove)},
	}
}

// Authenticate checks the session a request carries and returns its claims.
//
// It takes the header rather than an *http.Request so the Connect
// interceptor, which sees only headers, can call the same code the HTTP routes
// do.
func (g *Gate) Authenticate(h http.Header) (session.Claims, error) {
	access, ok := g.sessions.AccessToken(&http.Request{Header: h})
	if !ok {
		return session.Claims{}, ErrUnauthenticated
	}
	claims, err := g.sessions.Authenticate(access)
	if errors.Is(err, session.ErrUnavailable) {
		return session.Claims{}, err
	}
	if err != nil {
		return session.Claims{}, ErrUnauthenticated
	}
	if err := g.csrf.Validate(csrf.SessionKey(access), h.Get(HeaderCSRFToken)); err != nil {
		return session.Claims{}, ErrCSRF
	}
	return claims, nil
}

// RequireSession serves next only to a request carrying a live session. It is
// for safe-method routes: it does not check a CSRF token, which a GET neither
// changes state with nor needs to send.
func (g *Gate) RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		access, ok := g.sessions.AccessToken(r)
		if !ok {
			writeError(w, r, errSessionEnded)
			return
		}
		if _, err := g.sessions.Authenticate(access); err != nil {
			writeError(w, r, sessionRefusal(err))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sessionResponse is what /api/v1/auth/session answers. How to read the setup
// code or ask for a recovery token is the business of the setup and recovery
// status routes. PasskeyOrigin is the one origin passkeys work on, absent when
// they are off, so a page loaded from another name or an IP address can say
// why it offers none. Renewable says the caller has no live access token but
// does hold the refresh token of a live session, so the page renews the session
// before it asks for a sign-in. The cookie alone says nothing: it can outlive
// its session.
type sessionResponse struct {
	Claimed       bool   `json:"claimed"`
	Authenticated bool   `json:"authenticated"`
	Renewable     bool   `json:"renewable,omitempty"`
	Username      string `json:"username,omitempty"`
	CSRFToken     string `json:"csrfToken,omitempty"`
	PasskeyOrigin string `json:"passkeyOrigin,omitempty"`
}

// handleSession tells the UI which screen to show: setup on an unclaimed
// daemon, login on a claimed one without a session, the app otherwise. A
// reload keeps the cookies but loses the CSRF token the login response
// returned, so a live session gets its token back here.
func (g *Gate) handleSession(w http.ResponseWriter, r *http.Request) {
	claimed, err := Claimed(g.store)
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	if !claimed {
		apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, sessionResponse{PasskeyOrigin: g.passkeyOrigin()})
		return
	}

	access, ok := g.sessions.AccessToken(r)
	if ok {
		if claims, err := g.sessions.Authenticate(access); err == nil {
			token, err := g.csrf.GetOrCreate(csrf.SessionKey(access))
			if err != nil {
				writeError(w, r, g.fault(err, "The daemon could not renew this session's security token."))
				return
			}
			apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, sessionResponse{
				Claimed: true, Authenticated: true, Username: claims.Username, CSRFToken: token,
				PasskeyOrigin: g.passkeyOrigin(),
			})
			return
		}
	}
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK,
		sessionResponse{Claimed: true, Renewable: g.sessions.Renewable(r), PasskeyOrigin: g.passkeyOrigin()})
}

// handleSetupStatus says how the operator, on the host, reads the setup code:
// the file, the exact command for this platform and account, and the shell it
// runs in. The code itself never travels over the network, and a claimed
// daemon answers only {"needsSetup":false}, never the operator's name.
func (g *Gate) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	claimed, err := Claimed(g.store)
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	if claimed {
		apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, setupcode.Status{})
		return
	}
	issued, err := g.setupCode()
	if err != nil {
		writeError(w, r, setupcode.Unavailable("trellisd", err))
		return
	}
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, setupcode.PendingStatus(issued))
}

// handleRecoveryStatus is where a locked-out operator's request is noticed:
// the open recovery form asks every few seconds, and each answer looks for
// the trigger file and says how to read the token it produced.
func (g *Gate) handleRecoveryStatus(w http.ResponseWriter, r *http.Request) {
	claimed, err := Claimed(g.store)
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	if !claimed {
		apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, recovery.Status{})
		return
	}
	before, hadToken := g.recovery.Outstanding()
	status, err := g.recovery.Status()
	switch {
	case err != nil:
		// A refused trigger (a link, a file in an untrusted directory) is the
		// operator's to fix on the host; the form still shows how to ask.
		slog.Warn("recovery request refused", "error", err)
	case status.Active && (!hadToken || !before.ExpiresAt.Equal(*status.ExpiresAt)):
		slog.Info("password recovery token written; read it on this host",
			"path", status.TokenStep.File, "expires", status.ExpiresAt.Format(time.RFC3339))
	}
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, status)
}

// allowAttempt spends one of client's attempts and, when none is left, writes
// the 429 with the wait until the next one frees up.
func (g *Gate) allowAttempt(w http.ResponseWriter, r *http.Request, client string) bool {
	d := g.limiter.Allow(client)
	if !d.Allowed {
		writeError(w, r, errRateLimited.WithRetryAfter(d.RetryAfter))
	}
	return d.Allowed
}

// limited serves next within the attempt budget of the caller's address.
func (g *Gate) limited(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if g.allowAttempt(w, r, clientAddr(r)) {
			next.ServeHTTP(w, r)
		}
	})
}

func (g *Gate) handleSetup(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		return
	}
	if g.claimed() {
		writeError(w, r, errClaimed)
		return
	}
	var body setupcode.CompleteRequest
	if !decode(w, r, &body) {
		return
	}
	if err := body.Updates.Validate(); err != nil {
		writeError(w, r, errSetupUpdates.WithCause(err))
		return
	}

	err := g.setup.Redeem(r.Context(), body.Code, func(ctx context.Context) error {
		// Saved before the claim: until it is, a missing choice reads as on,
		// and an install set up with updates off must never call out.
		if err := update.SaveSetupChoice(g.dataDir, body.Updates); err != nil {
			return fmt.Errorf("save the update choice: %w", err)
		}
		return Claim(ctx, g.store, body.Username, body.Password, g.cappedHash(ctx, client))
	})
	switch {
	case err == nil, errors.Is(err, setupcode.ErrLeftover):
		if err != nil {
			slog.Warn("setup completed but the code file was not removed", "error", err)
		}
		slog.Info("trellis set up", "username", body.Username)
		g.guard.Reset()
		g.issueSession(w, r, body.Username, client)
	case errors.Is(err, credstore.ErrClaimed):
		writeError(w, r, errClaimed)
	case errors.Is(err, setupcode.ErrExpired):
		// The expired code discarded itself; the operator needs a new one.
		if _, issueErr := g.setupCode(); issueErr != nil {
			writeError(w, r, g.fault(issueErr, "The setup code expired and the daemon could not write a new one."))
			return
		}
		writeError(w, r, errSetupCodeExpired)
	case errors.Is(err, setupcode.ErrMismatch), errors.Is(err, setupcode.ErrNoCode):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errSetupCode)
	default:
		writeError(w, r, g.choiceError(err))
	}
}

func (g *Gate) handleLogin(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		// Deliberately not reset on success: a client inside a rate-limited
		// window is refused even with the right password, or the limit only
		// slows an attacker until they guess.
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}

	var hash, username string
	account, err := g.store.Account()
	switch {
	case err == nil:
		hash, username = account.PasswordHash, account.Username
	case errors.Is(err, credstore.ErrUnclaimed):
	default:
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	isAccount := hash != "" && sameUsername(body.Username, username)
	// A failed login logs the name only when it is the account's: an
	// unmatched one is whatever was typed, and people type passwords there.
	var logged string
	if isAccount {
		logged = username
	}

	switch err := g.guard.CheckPassword(r.Context(), client, isAccount, hash, body.Password); {
	case err == nil && account.TOTPSecret != "":
		// The lock and the attempt budget stay as they are until the code
		// step completes the sign-in.
		pending, err := g.sessions.BeginSecondFactor(username)
		if err != nil {
			writeError(w, r, g.fault(err, "The daemon could not start the authenticator step."))
			return
		}
		apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, mfaChallenge{MFARequired: true, MFAToken: pending.Token})
	case err == nil:
		g.guard.Reset()
		authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventLogin, client, username)
		g.issueSession(w, r, username, client)
	case errors.Is(err, lockout.ErrBusy):
		writeError(w, r, errRateLimited.WithRetryAfter(verifyWait))
	case errors.Is(err, lockout.ErrLocked):
		// Answered exactly like a wrong password; only the log tells them apart.
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonLocked, client, logged)
		writeError(w, r, errCredentials)
	default:
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, logged)
		writeError(w, r, errCredentials)
	}
}

func (g *Gate) handleRefresh(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		return
	}
	// Each refresh token works once: the session hands back a new pair and
	// retires the CSRF token of the access token it replaces.
	tokens, err := g.sessions.RefreshCookies(w, r)
	switch {
	case err == nil:
	case errors.Is(err, session.ErrRotated):
		// Two tabs share the cookie, so the slower one can present a token the
		// other has just spent. A 401 would show it sign-in.
		writeError(w, r, errSessionRenewed)
		return
	case errors.Is(err, session.ErrInvalidToken), errors.Is(err, session.ErrNoToken):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errSessionEnded)
		return
	default:
		writeError(w, r, g.fault(err, "The daemon could not renew this session."))
		return
	}
	claims, err := g.sessions.Authenticate(tokens.Access)
	if err != nil {
		writeError(w, r, sessionRefusal(err))
		return
	}
	g.answerSession(w, r, tokens, claims.Username, client)
}

// handleLogout ends the session rather than only the browser's copy of it.
//
// A request whose access token is live must pass the same CSRF check as any
// RPC: a page on another origin can get the browser to post here, and only the
// page holding the session's token can add it (#576). A refused logout sets no
// cookies, because clearing them is itself what a forged request is after. A
// request with no live access token (the operator's own after an idle spell,
// once the browser has dropped the access cookie and holds only the refresh
// one) has no session key to check a token against, and it can only end a
// session, never obtain one, so it is honoured.
func (g *Gate) handleLogout(w http.ResponseWriter, r *http.Request) {
	claims, err := g.Authenticate(r.Header)
	if errors.Is(err, ErrCSRF) {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, clientAddr(r), "")
		writeError(w, r, errLogoutForged)
		return
	}
	// The security token was not checked either.
	if errors.Is(err, session.ErrUnavailable) {
		writeError(w, r, sessionRefusal(err))
		return
	}
	g.sessions.Logout(w, r)
	authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventLogout, clientAddr(r), claims.Username)
	w.WriteHeader(http.StatusNoContent)
}

// handleRecover resets a forgotten password with a token the operator read
// from the recovery directory on the host. It clears every second factor and
// ends every session.
func (g *Gate) handleRecover(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.allowAttempt(w, r, client) {
		return
	}
	var body recovery.CompleteRequest
	if !decode(w, r, &body) {
		return
	}
	account, err := g.store.Account()
	switch {
	case errors.Is(err, credstore.ErrUnclaimed):
		writeError(w, r, errUnclaimed)
		return
	case err != nil:
		writeError(w, r, g.fault(err, "The daemon could not read its account store."))
		return
	}
	// Recover checks the token first and runs this only for the outstanding
	// one, so a caller without it never reaches zxcvbn or Argon2; the hash
	// itself runs under the login's hashing caps.
	err = g.recovery.Recover(r.Context(), body.Token, func(ctx context.Context) error {
		if err := CheckPassword(ctx, account.Username, body.Password); err != nil {
			return err
		}
		hash, err := g.cappedHash(ctx, client)(body.Password)
		if err != nil {
			return err
		}
		return g.store.ResetPassword(hash)
	})
	switch {
	case err == nil, errors.Is(err, recovery.ErrLeftover):
		if err != nil {
			slog.Warn("recovery completed but the token file was not removed", "error", err)
		}
		authlog.Succeeded(r.Context(), slog.Default(), r, authlog.EventRecovery, client, account.Username)
		g.sessions.RevokeAll()
		// The passkeys are gone: neither a ceremony nor a grant from one
		// begun before may finish after.
		g.grants.Clear()
		if g.passkeys != nil {
			g.passkeys.ceremonies.Clear()
		}
		g.guard.Reset()
		g.limiter.Reset(client)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, recovery.ErrMismatch), errors.Is(err, recovery.ErrNoToken), errors.Is(err, recovery.ErrExpired):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeError(w, r, errRecoveryToken)
	default:
		// A refused password leaves the token valid for another try.
		writeError(w, r, g.choiceError(err))
	}
}

// cappedHash derives a password hash under the lockout guard's per-client and
// global caps: setup and recovery are reachable before anyone signs in, so
// they share the login's bound on concurrent 64 MiB derivations.
func (g *Gate) cappedHash(ctx context.Context, client string) func(string) (string, error) {
	return func(plaintext string) (string, error) {
		var hash string
		err := g.guard.Hash(ctx, client, func() (err error) {
			hash, err = g.hash(plaintext)
			return err
		})
		return hash, err
	}
}

// setupCode returns the outstanding setup code, issuing one when there is
// none. A desktop app can sit unclaimed past the fifteen-minute lifetime, so
// the setup screen asking again is what renews it.
func (g *Gate) setupCode() (setupcode.Issued, error) {
	if issued, ok := g.setup.Outstanding(); ok {
		return issued, nil
	}
	issued, err := g.setup.Issue()
	if err != nil {
		slog.Error("could not write the setup code", "error", err)
		return setupcode.Issued{}, err
	}
	slog.Info("trellis is not set up; enter the setup code from this file to create the operator account",
		"path", issued.Path, "expires", issued.ExpiresAt.UTC().Format(time.RFC3339))
	return issued, nil
}

func (g *Gate) claimed() bool {
	claimed, err := Claimed(g.store)
	return err == nil && claimed
}

// issueSession opens a session after a completed login or setup.
func (g *Gate) issueSession(w http.ResponseWriter, r *http.Request, username, client string) {
	tokens, err := g.sessions.Start(username)
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not start a session."))
		return
	}
	g.sendSession(w, r, tokens, username, client)
}

// sendSession sets the cookies of a new session and answers with it.
func (g *Gate) sendSession(w http.ResponseWriter, r *http.Request, tokens session.Tokens, username, client string) {
	g.sessions.SetCookies(w, tokens)
	g.answerSession(w, r, tokens, username, client)
}

// answerSession returns the CSRF token the UI must echo on every RPC.
func (g *Gate) answerSession(w http.ResponseWriter, r *http.Request, tokens session.Tokens, username, client string) {
	csrfToken, err := g.csrf.Generate(csrf.SessionKey(tokens.Access))
	if err != nil {
		writeError(w, r, g.fault(err, "The daemon could not issue this session's security token."))
		return
	}
	g.limiter.Reset(client)
	apierr.WriteJSON(w, r, slog.Default(), http.StatusOK, map[string]string{"username": username, "csrfToken": csrfToken})
}

// faultHint names where the cause of a daemon fault is: the log file when the
// daemon writes one (a bundled macOS launch, the Windows service), its own
// output otherwise.
func faultHint(logFile string) string {
	if logFile == "" {
		return "Check the trellisd output for the line with this request ID."
	}
	return "Check trellisd.log for the line with this request ID: " + logFile
}
