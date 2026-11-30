/**
 * The operator's session with trellisd.
 *
 * Every daemon asks for one (ADR-0012): there is no default credential and no
 * unauthenticated mode. A fresh daemon is unclaimed and asks for the one-time
 * setup code it wrote to a private file on its host; a claimed one asks the
 * operator to sign in.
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
const SESSION_URL = '/auth/session';
const SETUP_URL = '/auth/setup';
const LOGIN_URL = '/auth/login';
const LOGOUT_URL = '/auth/logout';
const REFRESH_URL = '/auth/refresh';
const RECOVER_URL = '/auth/recover';

/**
 * What the daemon says about the caller. The three states carry only what is
 * true of them, so a screen cannot read a setup path off a signed-in session.
 */
export type Session =
  | {
      state: 'unclaimed';
      /** The file on the daemon's host that holds the setup code. Never the code. */
      setupCodePath: string;
      setupCodeExpiresAt: string;
    }
  | {
      state: 'anonymous';
      /** The file the operator creates on the host to ask for a recovery token. */
      recoveryTriggerPath: string;
      /** Where the daemon then writes the token. */
      recoveryTokenPath: string;
    }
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
  username?: string;
  csrfToken?: string;
  setupCodePath?: string;
  setupCodeExpiresAt?: string;
  recoveryTriggerPath?: string;
  recoveryTokenPath?: string;
}

/**
 * DaemonUnreachableError is a probe that got no session answer: the request
 * failed, or the reply was not one the daemon sends. It is not an
 * authentication answer, so callers must not treat it as one in either
 * direction.
 */
export class DaemonUnreachableError extends Error {
  constructor() {
    super('daemon unreachable');
    this.name = 'DaemonUnreachableError';
  }
}

function toSession(body: SessionResponse): Session {
  if (!body.claimed) {
    return {
      state: 'unclaimed',
      setupCodePath: body.setupCodePath ?? '',
      setupCodeExpiresAt: body.setupCodeExpiresAt ?? '',
    };
  }
  if (body.authenticated && body.username) {
    return { state: 'authenticated', username: body.username };
  }
  return {
    state: 'anonymous',
    recoveryTriggerPath: body.recoveryTriggerPath ?? '',
    recoveryTokenPath: body.recoveryTokenPath ?? '',
  };
}

/**
 * fetchSession asks the daemon which screen to show. It rejects with
 * DaemonUnreachableError when there is no session answer to be had.
 */
export async function fetchSession(): Promise<Session> {
  let body: SessionResponse;
  try {
    const response = await fetch(SESSION_URL, { credentials: 'same-origin' });
    if (!response.ok) {
      throw new DaemonUnreachableError();
    }
    body = (await response.json()) as SessionResponse;
  } catch {
    throw new DaemonUnreachableError();
  }
  csrfToken = body.csrfToken ?? '';
  return toSession(body);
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
  let response: Response;
  try {
    response = await fetch(REFRESH_URL, { method: 'POST', credentials: 'same-origin' });
  } catch {
    // An unreachable daemon has not refused the session; as in AuthGate, the
    // page's own error state says what is wrong, not a sign-in form.
    return false;
  }
  if (response.ok) {
    await readIssued(response);
    return true;
  }
  csrfToken = '';
  for (const listener of sessionLost) {
    listener();
  }
  return false;
}

/**
 * Why the daemon refused a setup, login or recovery. These are the machine
 * reasons it sends; the forms word them.
 */
export type AuthFailure =
  | 'invalid'
  | 'rateLimited'
  | 'unavailable'
  | 'setupCode'
  | 'setupCodeExpired'
  | 'claimed'
  | 'username'
  | 'tooShort'
  | 'tooLong'
  | 'tooWeak'
  | 'recoveryToken';

const FAILURES: ReadonlySet<string> = new Set<AuthFailure>([
  'invalid',
  'rateLimited',
  'unavailable',
  'setupCode',
  'setupCodeExpired',
  'claimed',
  'username',
  'tooShort',
  'tooLong',
  'tooWeak',
  'recoveryToken',
]);

function isFailure(value: unknown): value is AuthFailure {
  return typeof value === 'string' && FAILURES.has(value);
}

export class AuthError extends Error {
  // Declared rather than a constructor parameter property: tsconfig sets
  // erasableSyntaxOnly, which refuses syntax that emits runtime code.
  readonly reason: AuthFailure;

  constructor(reason: AuthFailure) {
    super(reason);
    this.name = 'AuthError';
    this.reason = reason;
  }
}

/** send posts body to url, throwing AuthError with the daemon's reason. */
async function send(url: string, body: object): Promise<Response> {
  let response: Response;
  try {
    response = await fetch(url, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
  } catch {
    throw new AuthError('unavailable');
  }
  if (response.ok) {
    return response;
  }
  if (response.status === 429) {
    throw new AuthError('rateLimited');
  }
  let reason: unknown;
  try {
    reason = ((await response.json()) as { error?: unknown }).error;
  } catch {
    reason = undefined;
  }
  throw new AuthError(isFailure(reason) ? reason : 'unavailable');
}

/** readIssued keeps the CSRF token a new session came with. */
async function readIssued(response: Response): Promise<string> {
  const body = (await response.json()) as { username?: string; csrfToken?: string };
  csrfToken = body.csrfToken ?? '';
  return body.username ?? '';
}

/** login signs in and resolves the operator's username. */
export async function login(username: string, password: string): Promise<string> {
  return readIssued(await send(LOGIN_URL, { username, password }));
}

/** setup claims an unclaimed daemon and signs the browser in. */
export async function setup(code: string, username: string, password: string): Promise<string> {
  return readIssued(await send(SETUP_URL, { code, username, password }));
}

/**
 * recover sets a new password with a token read from the daemon's host. It
 * signs nobody in: every session ends, and the operator signs in afresh.
 */
export async function recover(token: string, password: string): Promise<void> {
  await send(RECOVER_URL, { token, password });
}

/** LogoutError means the daemon did not confirm the session ended. */
export class LogoutError extends Error {
  constructor() {
    super('sign-out not confirmed');
    this.name = 'LogoutError';
  }
}

async function postLogout(): Promise<boolean> {
  try {
    const response = await fetch(LOGOUT_URL, {
      method: 'POST',
      credentials: 'same-origin',
      headers: csrfToken ? { 'X-CSRF-Token': csrfToken } : {},
    });
    return response.ok;
  } catch {
    return false;
  }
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
