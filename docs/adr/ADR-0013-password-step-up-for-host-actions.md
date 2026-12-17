# ADR-0013 — Host actions need a password step-up; Restart Trellis is the first

Status: Accepted · Date: 2026-12-14 · Adopts foundation `pkg/stepup` (F-24) and
`pkg/reexec` (F-26); fleet policy msn-owner-decisions §29

## Context

§29 moves privileged host steps out of the terminal and into the UI, behind a
re-entered password, so a stolen session cookie alone cannot change the
computer trellisd runs on. niac-go did it first (its ADR 0010); the mechanism
now lives in foundation. Trellis serves its API over Connect, not REST, so
foundation's `Store.Require` HTTP middleware does not fit the RPCs directly.

## Decision

1. **Step-up route.** `POST /api/v1/auth/step-up` takes the password from a signed-in
   browser session (CSRF-checked, on the auth attempt budget) and returns one
   token: bound to that session, good for five minutes, spent on first use. A
   wrong password counts toward the sign-in lock and is a 403 on the
   `password` field, never a 401. A right one does not clear the lock count.
2. **Host actions are a list of RPCs.** `cmd/trellisd` names them
   (`hostActions`); the gate's Connect interceptor, after the session and CSRF
   check, redeems the `X-Trellis-Step-Up` token for exactly those procedures
   (`stepup.Store.Redeem`). Policy in the product, mechanism in the gate and
   foundation. Everything else needs only the session.
3. **Restart Trellis** (`DaemonService.RestartDaemon`) is the first host
   action. It cancels the run with `reexec.ErrRestart`; `run` shuts down
   gracefully (closing a walk's stream if it outlives the grace period, since
   the operator was warned), releases the port, lock and store, and
   `reexec.Run` starts the same executable again in place: same PID on macOS
   and Linux, so launchd and systemd count no restart; a fresh run inside the
   service on Windows. `/__version` reports `startedAt`; the UI waits for it to
   change, then reloads onto sign-in, since sessions live in memory and end
   with the run. `TRELLIS_RESTARTED` keeps a bundle launch from opening a
   second browser tab.

## Consequences

- Trellis is single-operator (ADR-0012), so "admin only" is the operator, with
  the step-up as the added proof.
- A new host action is one line in `hostActions` plus its handler; the mux
  composition test covers every listed procedure.
