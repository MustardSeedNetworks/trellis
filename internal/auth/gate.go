// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/MustardSeedNetworks/foundation/pkg/authlog"
	"github.com/MustardSeedNetworks/foundation/pkg/credstore"
	"github.com/MustardSeedNetworks/foundation/pkg/csrf"
	"github.com/MustardSeedNetworks/foundation/pkg/lockout"
	"github.com/MustardSeedNetworks/foundation/pkg/password"
	"github.com/MustardSeedNetworks/foundation/pkg/recovery"
	"github.com/MustardSeedNetworks/foundation/pkg/securedir"
	"github.com/MustardSeedNetworks/foundation/pkg/session"
	"github.com/MustardSeedNetworks/foundation/pkg/setupcode"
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

// Refusal reasons the UI words differently. They are machine codes, not copy.
const (
	reasonInvalid         = "invalid"
	reasonRateLimited     = "rateLimited"
	reasonSetupCode       = "setupCode"
	reasonSetupCodeExpiry = "setupCodeExpired"
	reasonClaimed         = "claimed"
	reasonUsername        = "username"
	reasonTooShort        = "tooShort"
	reasonTooLong         = "tooLong"
	reasonTooWeak         = "tooWeak"
	reasonRecoveryToken   = "recoveryToken"
	reasonUnavailable     = "unavailable"
)

// Gate is the daemon's authentication surface: setup, login, refresh,
// logout and recovery, and the check every RPC goes through afterwards.
type Gate struct {
	store    *credstore.Store
	sessions *session.Manager
	csrf     *csrf.Manager
	limiter  *RateLimiter
	guard    *lockout.Guard
	setup    *setupcode.Manager
	recovery *recovery.Manager
	paths    Paths
	// hash is password.Hash; a test swaps it to count and time what reaches
	// it. Setup and recovery call it through cappedHash.
	hash func(string) (string, error)
}

// NewGate returns the gate for the account in store, keeping its setup code
// and recovery token under dataDir. An unclaimed store gets a setup code at
// once, and its path is logged, so the operator starting the daemon can find
// it.
func NewGate(dataDir string, store *credstore.Store, trust securedir.Options) (*Gate, error) {
	paths := PathsFor(dataDir)
	setup, err := setupcode.New(paths.Setup, setupcode.DefaultTTL, setupcode.Options{Trust: trust})
	if err != nil {
		return nil, fmt.Errorf("prepare the setup code directory: %w", err)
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
		Epoch: func() uint64 {
			// 0 matches no token, which is what an unreadable store must mean.
			account, err := store.Account()
			if err != nil {
				return 0
			}
			return account.Epoch
		},
		CSRF: csrfManager,
	})
	if err != nil {
		csrfManager.Stop()
		return nil, err
	}

	g := &Gate{
		store:    store,
		sessions: sessions,
		csrf:     csrfManager,
		limiter:  NewRateLimiter(LoginAttemptLimit, LoginAttemptWindow),
		guard:    guard,
		setup:    setup,
		recovery: rec,
		paths:    paths,
		hash:     password.Hash,
	}
	claimed, err := Claimed(store)
	if err != nil {
		g.Close()
		return nil, err
	}
	if !claimed {
		if _, err := g.setupCode(); err != nil {
			g.Close()
			return nil, err
		}
	}
	return g, nil
}

// Close releases the gate's background workers.
func (g *Gate) Close() { g.csrf.Stop() }

// RegisterRoutes adds the auth surface to mux. These routes are the only ones
// reachable without a session, along with the UI itself, /healthz and
// /__version: the operator has to be able to load the setup and login pages
// and a deployment check has to be able to read the version.
func (g *Gate) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/session", g.handleSession)
	mux.HandleFunc("POST /auth/setup", g.handleSetup)
	mux.HandleFunc("POST /auth/login", g.handleLogin)
	mux.HandleFunc("POST /auth/logout", g.handleLogout)
	mux.HandleFunc("POST /auth/refresh", g.handleRefresh)
	mux.HandleFunc("POST /auth/recover", g.handleRecover)
}

// Authenticate checks the session a request carries and returns its username.
//
// It takes the header rather than an *http.Request so the Connect
// interceptor, which sees only headers, can call the same code the HTTP routes
// do.
func (g *Gate) Authenticate(h http.Header) (string, error) {
	access, ok := g.sessions.AccessToken(&http.Request{Header: h})
	if !ok {
		return "", ErrUnauthenticated
	}
	claims, err := g.sessions.Authenticate(access)
	if err != nil {
		return "", ErrUnauthenticated
	}
	if err := g.csrf.Validate(csrf.SessionKey(access), h.Get(HeaderCSRFToken)); err != nil {
		return "", ErrCSRF
	}
	return claims.Username, nil
}

// sessionResponse is what /auth/session answers. The paths are where the
// operator, on the host, finds the setup code or asks for a recovery token;
// the secrets themselves never travel over the network.
type sessionResponse struct {
	Claimed             bool   `json:"claimed"`
	Authenticated       bool   `json:"authenticated"`
	Username            string `json:"username,omitempty"`
	CSRFToken           string `json:"csrfToken,omitempty"`
	SetupCodePath       string `json:"setupCodePath,omitempty"`
	SetupCodeExpiresAt  string `json:"setupCodeExpiresAt,omitempty"`
	RecoveryTriggerPath string `json:"recoveryTriggerPath,omitempty"`
	RecoveryTokenPath   string `json:"recoveryTokenPath,omitempty"`
}

// handleSession tells the UI which screen to show: setup on an unclaimed
// daemon, login on a claimed one without a session, the app otherwise. A
// reload keeps the cookies but loses the CSRF token the login response
// returned, so a live session gets its token back here.
func (g *Gate) handleSession(w http.ResponseWriter, r *http.Request) {
	claimed, err := Claimed(g.store)
	if err != nil {
		slog.Error("credential store unreadable", "error", err)
		writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
		return
	}
	if !claimed {
		issued, err := g.setupCode()
		if err != nil {
			writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, sessionResponse{
			SetupCodePath:      issued.Path,
			SetupCodeExpiresAt: issued.ExpiresAt.UTC().Format(time.RFC3339),
		})
		return
	}

	access, ok := g.sessions.AccessToken(r)
	if ok {
		if claims, err := g.sessions.Authenticate(access); err == nil {
			token, err := g.csrf.GetOrCreate(csrf.SessionKey(access))
			if err != nil {
				slog.Error("could not recover CSRF token", "error", err)
				writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
				return
			}
			writeJSON(w, http.StatusOK, sessionResponse{
				Claimed: true, Authenticated: true, Username: claims.Username, CSRFToken: token,
			})
			return
		}
	}

	// The login page is where a locked-out operator looks, so this is where a
	// recovery request is noticed.
	if issued, requested, err := g.recovery.Poll(); err != nil {
		slog.Warn("recovery request refused", "error", err)
	} else if requested {
		slog.Info("password recovery token written; read it on this host",
			"path", issued.Path, "expires", issued.ExpiresAt.UTC().Format(time.RFC3339))
	}
	writeJSON(w, http.StatusOK, sessionResponse{
		Claimed:             true,
		RecoveryTriggerPath: g.recovery.TriggerPath(),
		RecoveryTokenPath:   g.recoveryTokenPath(),
	})
}

func (g *Gate) handleSetup(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.limiter.Allow(client) {
		writeAuthError(w, http.StatusTooManyRequests, reasonRateLimited)
		return
	}
	if g.claimed() {
		writeAuthError(w, http.StatusConflict, reasonClaimed)
		return
	}
	var body struct {
		Code     string `json:"code"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}

	err := g.setup.Redeem(r.Context(), body.Code, func(ctx context.Context) error {
		return Claim(ctx, g.store, body.Username, body.Password, g.cappedHash(ctx, client))
	})
	switch {
	case err == nil, errors.Is(err, setupcode.ErrLeftover):
		if err != nil {
			slog.Warn("setup completed but the code file was not removed", "error", err)
		}
		slog.Info("trellis set up", "username", body.Username)
		g.guard.Reset()
		g.issueSession(w, body.Username, client)
	case errors.Is(err, ErrAlreadyClaimed):
		writeAuthError(w, http.StatusConflict, reasonClaimed)
	case errors.Is(err, setupcode.ErrExpired):
		// The expired code discarded itself; the operator needs a new one.
		if _, issueErr := g.setupCode(); issueErr != nil {
			writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
			return
		}
		writeAuthError(w, http.StatusBadRequest, reasonSetupCodeExpiry)
	case errors.Is(err, setupcode.ErrMismatch), errors.Is(err, setupcode.ErrNoCode):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeAuthError(w, http.StatusBadRequest, reasonSetupCode)
	default:
		writeChoiceError(w, err)
	}
}

func (g *Gate) handleLogin(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.limiter.Allow(client) {
		// Deliberately not reset on success: a client inside a rate-limited
		// window is refused even with the right password, or the limit only
		// slows an attacker until they guess.
		writeAuthError(w, http.StatusTooManyRequests, reasonRateLimited)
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
		slog.Error("credential store unreadable", "error", err)
		writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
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
	case err == nil:
		g.guard.Reset()
		g.issueSession(w, username, client)
	case errors.Is(err, lockout.ErrBusy):
		w.Header().Set("Retry-After", strconv.Itoa(int(verifyWait.Seconds())))
		writeAuthError(w, http.StatusTooManyRequests, reasonRateLimited)
	case errors.Is(err, lockout.ErrLocked):
		// Answered exactly like a wrong password; only the log tells them apart.
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonLocked, client, logged)
		writeAuthError(w, http.StatusUnauthorized, reasonInvalid)
	default:
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, logged)
		writeAuthError(w, http.StatusUnauthorized, reasonInvalid)
	}
}

func (g *Gate) handleRefresh(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.limiter.Allow(client) {
		writeAuthError(w, http.StatusTooManyRequests, reasonRateLimited)
		return
	}
	token, _ := g.sessions.RefreshToken(r)
	// Each refresh token works once: the session hands back a new pair and
	// retires the CSRF token of the access token it replaces.
	tokens, err := g.sessions.Refresh(token)
	if err != nil {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeAuthError(w, http.StatusUnauthorized, reasonInvalid)
		return
	}
	claims, err := g.sessions.Authenticate(tokens.Access)
	if err != nil {
		writeAuthError(w, http.StatusUnauthorized, reasonInvalid)
		return
	}
	g.sendSession(w, tokens, claims.Username, client)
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
	if _, err := g.Authenticate(r.Header); errors.Is(err, ErrCSRF) {
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, clientAddr(r), "")
		writeAuthError(w, http.StatusForbidden, reasonInvalid)
		return
	}
	g.sessions.Logout(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// handleRecover resets a forgotten password with a token the operator read
// from the recovery directory on the host. It clears every second factor and
// ends every session.
func (g *Gate) handleRecover(w http.ResponseWriter, r *http.Request) {
	client := clientAddr(r)
	if !g.limiter.Allow(client) {
		writeAuthError(w, http.StatusTooManyRequests, reasonRateLimited)
		return
	}
	var body struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}
	account, err := g.store.Account()
	if err != nil {
		writeAuthError(w, http.StatusConflict, reasonUnavailable)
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
		return resetPassword(g.store, hash)
	})
	switch {
	case err == nil, errors.Is(err, recovery.ErrLeftover):
		if err != nil {
			slog.Warn("recovery completed but the token file was not removed", "error", err)
		}
		slog.Info("password recovered; second factors cleared and sessions ended", "username", account.Username)
		g.sessions.RevokeAll()
		g.guard.Reset()
		g.limiter.Reset(client)
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, recovery.ErrMismatch), errors.Is(err, recovery.ErrNoToken), errors.Is(err, recovery.ErrExpired):
		authlog.Forbidden(r.Context(), slog.Default(), r, authlog.ReasonCredentials, client, "")
		writeAuthError(w, http.StatusBadRequest, reasonRecoveryToken)
	default:
		// A refused password leaves the token valid for another try.
		writeChoiceError(w, err)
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

func (g *Gate) recoveryTokenPath() string {
	return filepath.Join(g.paths.Recovery, recovery.TokenName)
}

// issueSession opens a session after a completed login or setup.
func (g *Gate) issueSession(w http.ResponseWriter, username, client string) {
	tokens, err := g.sessions.Start(username)
	if err != nil {
		slog.Error("could not issue session", "error", err)
		writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
		return
	}
	g.sendSession(w, tokens, username, client)
}

// sendSession sets the cookies and returns the CSRF token the UI must echo on
// every RPC.
func (g *Gate) sendSession(w http.ResponseWriter, tokens session.Tokens, username, client string) {
	csrfToken, err := g.csrf.Generate(csrf.SessionKey(tokens.Access))
	if err != nil {
		slog.Error("could not mint CSRF token", "error", err)
		writeAuthError(w, http.StatusInternalServerError, reasonUnavailable)
		return
	}
	g.limiter.Reset(client)
	g.sessions.SetCookies(w, tokens)
	writeJSON(w, http.StatusOK, map[string]string{"username": username, "csrfToken": csrfToken})
}
