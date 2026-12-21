# ADR-0012 — Every daemon signs in, over TLS; the account lives in roots' credstore

Status: Accepted · Date: 2026-11-28 · Amends
[ADR-0010](ADR-0010-auth-gated-routable-bind-keeps-0007.md) (decision 1 and 3)
and the Windows amendment of
[ADR-0007](ADR-0007-linux-packaging-and-service-contract.md); adopts roots
ADR 0005 ("design B", plan row AUTHB-TRL)

## Context

The owner approved fleet auth "design B" on 2026-11-27 and 2026-11-28: no
default credential anywhere, first run proved by a one-time setup code in a
private file, the password-in-an-environment-variable setup removed once a
CLI replacement exists, stem and trellis single-admin, the online breach check
off by default, and recovery clearing every second factor. The mechanism lives
in roots (`pkg/credstore`, `pkg/setupcode`, `pkg/recovery`,
`pkg/passwordpolicy`, `pkg/lockout`, `pkg/session`, `pkg/authlog`); each
product keeps its policy.

Trellis had two modes. Without `TRELLIS_AUTH_USERNAME`/`PASSWORD` it served
plain HTTP on loopback with no login (ADR-0010 decision 1); with them it
installed a login gate and TLS, and only then allowed a routable bind. Design B
removes the environment credential and the no-login mode.

Removing the no-login mode forces TLS on loopback too. The session cookies are
`Secure` (fixed in `pkg/session`, not a knob), and WebKit withholds a `Secure`
cookie from `http://127.0.0.1` (measured in stem#959). Trellis.app opens the
default browser, which on a Mac is often Safari, so a plain-HTTP loopback
daemon could never keep that operator signed in.

## Decision

1. **One mode.** Every `trellisd` serves HTTPS (the shared roots listener:
   an operator certificate or a generated self-signed one, and the same-port
   plaintext 308) and authenticates every RPC with a session and its CSRF
   token. There is no unauthenticated mode and no host-header guard: the guard
   existed because the loopback daemon had no credential, and a DNS-rebound page
   now meets both a certificate for the wrong name and a login.
2. **The account is in a sealed credstore** under `<data>/auth`. A fresh
   daemon is unclaimed: it writes a one-time setup code (15 minutes, renewed
   when the setup page asks after it lapses) to `<data>/setup/setup-code`, logs
   the path, and shows the path on the setup page. The page takes the code, a
   username and a password and signs the browser in. The routes are the
   fleet's first-run contract from roots (`GET /api/v1/setup/status`,
   `POST /api/v1/setup/complete`, `GET /api/v1/recovery/status`,
   `POST /api/v1/recovery/complete`), and the session routes sit beside them
   under `/api/v1/auth/`. `trellisd setup [--username NAME, default admin]
   --generate-password|--password-stdin` does the same headless, holding the
   instance lock so it cannot race a running daemon.
   `TRELLIS_AUTH_USERNAME`/`TRELLIS_AUTH_PASSWORD` are removed outright
   (pre-1.0, no compatibility path).
3. **The bind gate keeps its shape.** The default stays `127.0.0.1:8446`. A
   routable `TRELLIS_ADDR` is refused until the account is claimed, checked
   after the instance lock and the store are opened and before the survey
   store, the radio or the listener.
4. **Recovery** is roots' file-trigger flow under `<data>/recovery`: the
   operator creates `recover`, the daemon writes `recovery-token`, and the token
   plus a new password replaces the hash and clears the TOTP secret and every
   passkey in one store write; every session ends. The token is checked before
   the password is scored or hashed.
5. **Policy kept here:** a five-per-quarter-hour per-client attempt budget on
   setup, login, refresh and recovery; a five-failure, fifteen-minute account
   lockout; two concurrent hashes per client and four in all; seven-day
   sessions; no breach lookup (no outbound call).

Trellis enrols an authenticator app (TOTP) through roots `pkg/totp`, with
enrolment bound to the browser session whose step-up began it, and changes a
signed-in operator's password through roots `pkg/passwordchange`. It has no
passkey enrolment yet. The store's fields for passkeys exist and recovery
clears them, so adding enrolment later needs no store change.

## Consequences

- **Operator impact.** Every install, including an upgrade, starts unclaimed:
  the old environment credential is not read. The browser shows a certificate
  warning for the self-signed certificate on `https://127.0.0.1:8446` until
  the operator trusts it or configures `TRELLIS_TLS_CERT`/`TRELLIS_TLS_KEY`.
- The fleet port table's trellis row ("plain HTTP on loopback until a
  credential is configured") is superseded: trellis is HTTPS-only like seed,
  stem and niac.
- The Windows service no longer refuses a credential in the installing shell;
  there is none. It starts unclaimed, writes its setup code under
  `%ProgramData%\Trellis\data\setup`, and a routable `TRELLIS_ADDR` is still
  refused at install.
- `DaemonService.GetConfig` drops `tls_enabled` and `auth_required` (fields 4
  and 5 reserved): they could only say "true".
