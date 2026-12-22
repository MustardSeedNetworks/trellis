import {
  type ApiError,
  apiErrorFromBody,
  responseToApiError,
  toApiError,
} from '@mustardseednetworks/auth-ui/errors';
import {
  isRecoveryStatus,
  isSetupStatus,
  type RecoveryCompleteRequest,
  type RecoveryStatus,
  type SetupCompleteRequest,
  type SetupStatus,
} from '@mustardseednetworks/auth-ui/firstrun';
import type { PasswordSignIn } from '@mustardseednetworks/auth-ui/signin';

/**
 * The operator's session with trellisd.
 *
 * Every daemon asks for one (ADR-0012): there is no default credential and no
 * unauthenticated mode. A fresh daemon is unclaimed and asks for the one-time
 * setup code it wrote to a private file on its host; a claimed one asks the
 * operator to sign in.
 *
 * The routes are the fleet's: the first-run setup and recovery contract from
 * roots, and the session routes beside it under /api/v1/auth.
 *
 * The CSRF token lives in memory rather than in storage. It is re-fetched from
 * the session probe on every load, so keeping a copy on disk would add a way
 * for it to be stale or stolen without adding a way for it to be useful.
 *
 * The access token lasts fifteen minutes. The transport renews it through
 * refreshSession when an RPC is refused as unauthenticated, and a renewal the
 * daemon refuses is reported to onSessionLost, which puts the operator back
 * on the sign-in form.
 */
const SESSION_URL = '/api/v1/auth/session';
const LOGIN_URL = '/api/v1/auth/login';
const LOGIN_TOTP_URL = '/api/v1/auth/login/totp';
const PASSWORD_URL = '/api/v1/auth/password';
const LOGOUT_URL = '/api/v1/auth/logout';
const REFRESH_URL = '/api/v1/auth/refresh';
const SETUP_STATUS_URL = '/api/v1/setup/status';
const SETUP_URL = '/api/v1/setup/complete';
const RECOVERY_STATUS_URL = '/api/v1/recovery/status';
const RECOVER_URL = '/api/v1/recovery/complete';

/** What the daemon says about the caller: which screen to show. */
export type Session =
  | { state: 'unclaimed' }
  /** renewable: the access token lapsed, but there is a refresh token to try. */
  | { state: 'anonymous'; renewable: boolean }
  | { state: 'authenticated'; username: string };

let csrfToken = '';

/** currentCsrfToken returns the token the transport must echo, '' if none. */
export function currentCsrfToken(): string {
  return csrfToken;
}

/** Exported for tests, which need to start from a known state. */
export function resetCsrfToken(): void {
  csrfToken = '';
}

interface SessionResponse {
  claimed?: boolean;
  authenticated?: boolean;
  renewable?: boolean;
  username?: string;
  csrfToken?: string;
  passkeyOrigin?: string;
}

let passkeyOrigin = '';

/**
 * currentPasskeyOrigin is the one origin the daemon's passkeys work on, as
 * the last session probe reported it; '' when passkeys are off.
 */
export function currentPasskeyOrigin(): string {
  return passkeyOrigin;
}

/**
 * AuthError is a refusal or a fault the daemon answered with, in the fleet's
 * error shape: its sentence, the next step, the field at fault and the request
 * ID that finds the cause in the daemon's log. It is an ApiError, so
 * toApiError passes it through as it is. A fetch that got no response is one
 * too, with the code "network".
 */
export class AuthError extends Error implements ApiError {
  readonly code: ApiError['code'];
  readonly hint?: string;
  readonly field?: string;
  readonly requestId?: string;
  readonly retryAfter?: number;
  readonly status?: number;

  constructor(failure: ApiError) {
    super(failure.message);
    this.name = 'AuthError';
    this.code = failure.code;
    this.hint = failure.hint;
    this.field = failure.field;
    this.requestId = failure.requestId;
    this.retryAfter = failure.retryAfter;
    this.status = failure.status;
  }
}

/**
 * DaemonUnreachableError is a probe that got no response at all. It is not an
 * authentication answer, so callers must not treat it as one in either
 * direction.
 */
export class DaemonUnreachableError extends AuthError {
  constructor() {
    super({ code: 'network', message: 'Could not reach the daemon.' });
    this.name = 'DaemonUnreachableError';
  }
}

function toSession(body: SessionResponse): Session {
  if (!body.claimed) {
    return { state: 'unclaimed' };
  }
  if (body.authenticated && body.username) {
    return { state: 'authenticated', username: body.username };
  }
  return { state: 'anonymous', renewable: body.renewable === true };
}

/**
 * getJSON reads one of the daemon's GET routes. It rejects
 * with DaemonUnreachableError when there is no response at all, and with
 * AuthError when the daemon answered with a fault or a body of another shape:
 * a daemon that is up and failing is a different problem, with a different
 * next step, from one that is down.
 */
export async function getJSON<T>(
  url: string,
  valid: (value: unknown) => value is T,
  signal?: AbortSignal,
): Promise<T> {
  let response: Response;
  try {
    response = await fetch(url, { credentials: 'same-origin', signal });
  } catch (error) {
    if (signal?.aborted) {
      throw new AuthError(toApiError(error));
    }
    throw new DaemonUnreachableError();
  }
  if (!response.ok) {
    throw new AuthError(await responseToApiError(response));
  }
  let body: unknown;
  try {
    body = await response.json();
  } catch {
    throw new AuthError(apiErrorFromBody(response.status, undefined, response.headers));
  }
  if (!valid(body)) {
    throw new AuthError(apiErrorFromBody(response.status, undefined, response.headers));
  }
  return body;
}

function isSessionResponse(value: unknown): value is SessionResponse {
  return typeof value === 'object' && value !== null;
}

/** fetchSession asks the daemon which screen to show. */
export async function fetchSession(signal?: AbortSignal): Promise<Session> {
  const body = await getJSON(SESSION_URL, isSessionResponse, signal);
  csrfToken = body.csrfToken ?? '';
  passkeyOrigin = typeof body.passkeyOrigin === 'string' ? body.passkeyOrigin : '';
  return toSession(body);
}

/**
 * fetchSetupStatus asks how the operator, on the daemon's host, reads the
 * setup code, and until when it works. Asking after the code lapsed is what
 * renews it.
 */
export function fetchSetupStatus(signal?: AbortSignal): Promise<SetupStatus> {
  return getJSON(SETUP_STATUS_URL, isSetupStatus, signal);
}

/**
 * fetchRecoveryStatus asks how to request a recovery token on the daemon's
 * host and, once one is outstanding, how to read it. Asking is what makes the
 * daemon notice the request.
 */
export function fetchRecoveryStatus(signal?: AbortSignal): Promise<RecoveryStatus> {
  return getJSON(RECOVERY_STATUS_URL, isRecoveryStatus, signal);
}

const sessionLost = new Set<() => void>();

/** onSessionLost calls listener when the daemon refuses to renew the session. */
export function onSessionLost(listener: () => void): () => void {
  sessionLost.add(listener);
  return () => {
    sessionLost.delete(listener);
  };
}

let refreshing: Promise<boolean> | null = null;

/**
 * refreshSession exchanges the refresh cookie for a new session and resolves
 * true once the new CSRF token is in hand.
 *
 * Callers share one attempt. The daemon rotates on every refresh and treats a
 * spent refresh token as stolen, so a second refresh racing the first would
 * end the session the first caller is about to retry with.
 */
export function refreshSession(): Promise<boolean> {
  refreshing ??= renew().finally(() => {
    refreshing = null;
  });
  return refreshing;
}

async function renew(): Promise<boolean> {
  const response = await fetch(REFRESH_URL, {
    method: 'POST',
    credentials: 'same-origin',
    // A reload must not lose the answer: the daemon has already spent the old
    // refresh token, and the new one comes in this response's cookies.
    keepalive: true,
  }).catch((error: unknown) => toApiError(error));
  if (!(response instanceof Response)) {
    // An unreachable daemon has not refused the session; as in AuthGate, the
    // RPC's own failure, which the page shows, says what is wrong, not a
    // sign-in form.
    return false;
  }
  if (response.ok) {
    await readIssued(response);
    return true;
  }
  // Another tab may have spent the refresh token first; the cookies the tabs
  // share then already hold the session it got. A read that fails finds none,
  // and the refusal stands.
  const session = await fetchSession().catch((error: unknown) => toApiError(error));
  if ('state' in session && session.state === 'authenticated') {
    return true;
  }
  if (response.status === 401) {
    // The browser would keep the dead session's cookies for up to a week and
    // try them on every load, and each refusal counts toward the daemon's
    // limit on sign-in attempts. Signing out drops them.
    await postLogout();
  }
  csrfToken = '';
  for (const listener of sessionLost) {
    listener();
  }
  return false;
}

/**
 * send posts body to url, throwing AuthError with the daemon's answer. A
 * cancelled request rejects as aborted, never as an unreachable daemon.
 */
async function send(
  url: string,
  body: object,
  signal?: AbortSignal,
  headers: Record<string, string> = {},
  method: 'POST' | 'PATCH' | 'DELETE' = 'POST',
): Promise<Response> {
  let response: Response;
  try {
    response = await fetch(url, {
      method,
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', ...headers },
      body: JSON.stringify(body),
      signal,
    });
  } catch (error) {
    throw new AuthError(toApiError(error));
  }
  if (!response.ok) {
    throw new AuthError(await responseToApiError(response));
  }
  return response;
}

/**
 * sendSigned sends for the signed-in session, carrying its CSRF token and any
 * headers the route asks for besides (a step-up token).
 */
export function sendSigned(
  url: string,
  body: object,
  signal?: AbortSignal,
  headers: Record<string, string> = {},
  method: 'POST' | 'PATCH' | 'DELETE' = 'POST',
): Promise<Response> {
  return send(url, body, signal, { 'X-CSRF-Token': csrfToken, ...headers }, method);
}

/**
 * sendAnonymous posts a pre-session step (a passkey sign-in or recovery). It
 * carries no CSRF token: there is no session yet.
 */
export function sendAnonymous(url: string, body: object, signal?: AbortSignal): Promise<Response> {
  return send(url, body, signal);
}

/** signInWith keeps the session a completed sign-in issued. */
export async function signInWith(url: string, body: object, signal?: AbortSignal): Promise<void> {
  await readIssued(await send(url, body, signal));
}

/** readIssued keeps the CSRF token a new session came with. */
async function readIssued(response: Response): Promise<string> {
  const body = (await response.json()) as { username?: string; csrfToken?: string };
  csrfToken = body.csrfToken ?? '';
  return body.username ?? '';
}

interface LoginResponse {
  mfaRequired?: boolean;
  mfaToken?: string;
  csrfToken?: string;
}

/**
 * login checks the username and password. With no second factor it signs in;
 * with an authenticator app enrolled the daemon opens no session yet and
 * answers with the one-time challenge the code step redeems.
 */
export async function login(
  username: string,
  password: string,
  signal?: AbortSignal,
): Promise<PasswordSignIn> {
  const response = await send(LOGIN_URL, { username, password }, signal);
  const body = (await response.json()) as LoginResponse;
  if (body.mfaRequired && body.mfaToken) {
    return { status: 'totp-required', challenge: body.mfaToken };
  }
  csrfToken = body.csrfToken ?? '';
  return { status: 'signed-in' };
}

/**
 * loginTotp completes a sign-in with the authenticator code. A refusal is the
 * sign-in's, not a lapsed session's: it never renews or ends anything.
 */
export async function loginTotp(
  challenge: string,
  code: string,
  signal?: AbortSignal,
): Promise<void> {
  await readIssued(await send(LOGIN_TOTP_URL, { mfaToken: challenge, code }, signal));
}

/**
 * changePassword replaces the operator's password. Every other session ends;
 * this one is replaced by a new one, whose CSRF token it keeps. It resolves
 * 'signed-out' when the change stood but the daemon could not open that new
 * session, so the operator signs in again with the new password.
 */
export async function changePassword(
  input: { currentPassword: string; newPassword: string },
  signal?: AbortSignal,
): Promise<'signed-in' | 'signed-out'> {
  const response = await sendSigned(PASSWORD_URL, input, signal);
  if (response.status === 204) {
    csrfToken = '';
    return 'signed-out';
  }
  await readIssued(response);
  return 'signed-in';
}

/** setup claims an unclaimed daemon and signs the browser in. */
export async function setup(request: SetupCompleteRequest, signal?: AbortSignal): Promise<string> {
  return readIssued(await send(SETUP_URL, request, signal));
}

/**
 * recover sets a new password with a token read from the daemon's host. It
 * signs nobody in: every session ends, and the operator signs in afresh.
 */
export async function recover(
  request: RecoveryCompleteRequest,
  signal?: AbortSignal,
): Promise<void> {
  await send(RECOVER_URL, request, signal);
}

/** LogoutError means the daemon did not confirm the session ended. */
export class LogoutError extends Error {
  constructor() {
    super('sign-out not confirmed');
    this.name = 'LogoutError';
  }
}

async function postLogout(): Promise<boolean> {
  const response = await fetch(LOGOUT_URL, {
    method: 'POST',
    credentials: 'same-origin',
    headers: csrfToken ? { 'X-CSRF-Token': csrfToken } : {},
  }).catch((error: unknown) => toApiError(error));
  // No response is an unconfirmed sign-out, which logout reports.
  return response instanceof Response && response.ok;
}

/**
 * logout ends the session on the daemon, not only in this tab. A refusal
 * usually means the CSRF token went stale with an access token that lapsed;
 * one refresh renews both and the logout is sent again. It rejects with
 * LogoutError when the daemon still has not confirmed, so the shell never
 * shows "signed out" over a session that is still live. A refresh the daemon
 * refuses means the session is already over, which is what was wanted.
 */
export async function logout(): Promise<void> {
  if (await postLogout()) {
    csrfToken = '';
    return;
  }
  const renewed = await refreshSession();
  if (renewed && (await postLogout())) {
    csrfToken = '';
    return;
  }
  if (!renewed && currentCsrfToken() === '') {
    // refreshSession cleared the token because the daemon refused the
    // refresh: there is no session left to end.
    return;
  }
  throw new LogoutError();
}
