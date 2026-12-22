import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  AuthError,
  changePassword,
  currentCsrfToken,
  DaemonUnreachableError,
  fetchRecoveryStatus,
  fetchSession,
  fetchSetupStatus,
  LogoutError,
  login,
  loginTotp,
  logout,
  onSessionLost,
  recover,
  resetCsrfToken,
  setup,
  withSession,
} from './auth';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('auth', () => {
  beforeEach(() => {
    resetCsrfToken();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('reads an unclaimed daemon as setup, never with a token', async () => {
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { claimed: false, authenticated: false }));
    vi.stubGlobal('fetch', send);
    await expect(fetchSession()).resolves.toEqual({ state: 'unclaimed' });
    expect(currentCsrfToken()).toBe('');
    expect(send.mock.calls[0]?.[0]).toBe('/api/v1/auth/session');
  });

  it('reads a claimed daemon without a session as sign-in', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse(200, { claimed: true, authenticated: false })),
    );
    await expect(fetchSession()).resolves.toEqual({ state: 'anonymous', renewable: false });
  });

  it('reads the setup status: the setup-code step, its expiry and the suggested name', async () => {
    const status = {
      needsSetup: true,
      defaultUsername: 'admin',
      setupCodeStep: {
        file: '/data/setup/setup-code',
        command: 'sudo -u surveyor cat /data/setup/setup-code',
        shell: 'posix',
      },
      expiresAt: '2026-11-28T12:00:00Z',
    };
    const send = vi.fn().mockResolvedValue(jsonResponse(200, status));
    vi.stubGlobal('fetch', send);
    await expect(fetchSetupStatus()).resolves.toEqual(status);
    expect(send.mock.calls[0]?.[0]).toBe('/api/v1/setup/status');
  });

  it('reads the recovery status: the trigger step, and the token step once one is out', async () => {
    const status = {
      active: true,
      triggerStep: {
        file: '/data/recovery/recover',
        command: 'sudo -u surveyor touch /data/recovery/recover',
        shell: 'posix',
      },
      tokenStep: {
        file: '/data/recovery/recovery-token',
        command: 'sudo -u surveyor cat /data/recovery/recovery-token',
        shell: 'posix',
      },
      expiresAt: '2026-11-28T12:00:00Z',
    };
    const send = vi.fn().mockResolvedValue(jsonResponse(200, status));
    vi.stubGlobal('fetch', send);
    await expect(fetchRecoveryStatus()).resolves.toEqual(status);
    expect(send.mock.calls[0]?.[0]).toBe('/api/v1/recovery/status');
  });

  // A body of another shape is a daemon fault, not a screen to draw.
  it.each([
    ['setup', fetchSetupStatus, { setupCodeStep: 'nope' }],
    ['recovery', fetchRecoveryStatus, { active: 'yes' }],
  ])('refuses a %s status of the wrong shape', async (_, read, body) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, body)));
    await expect(read()).rejects.toBeInstanceOf(AuthError);
  });

  it('recovers the CSRF token for a session that survived a reload', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: true,
          authenticated: true,
          username: 'surveyor',
          csrfToken: 'tok-1',
        }),
      ),
    );
    await expect(fetchSession()).resolves.toEqual({ state: 'authenticated', username: 'surveyor' });
    expect(currentCsrfToken()).toBe('tok-1');
  });

  // No response at all is neither "open" nor "sign in": the daemon is down.
  it('treats a fetch that gets no response as an unreachable daemon', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')));
    const failure = await fetchSession().catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(DaemonUnreachableError);
    expect(failure).toMatchObject({ code: 'network' });
  });

  // A daemon that answered is up. Its fault is reported with its own details,
  // not as an outage.
  it('reports a 500 with the daemon details, not as unreachable', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(500, {
          code: 'internal',
          message: 'The session store failed.',
          hint: 'Look in the log.',
          requestId: 'req-500',
        }),
      ),
    );
    const failure = await fetchSession().catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(AuthError);
    expect(failure).not.toBeInstanceOf(DaemonUnreachableError);
    expect(failure).toMatchObject({
      code: 'internal',
      message: 'The session store failed.',
      hint: 'Look in the log.',
      requestId: 'req-500',
    });
  });

  it('reports a 404 without a body as a fault with the status, not as unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 404 })));
    const failure = await fetchSession().catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(AuthError);
    expect(failure).not.toBeInstanceOf(DaemonUnreachableError);
    expect(failure).toMatchObject({ code: 'not_found', message: expect.stringContaining('404') });
  });

  it('reports an HTML page as a fault rather than as an unreachable daemon', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response('<!doctype html>', { status: 200 })),
    );
    const failure = await fetchSession().catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(AuthError);
    expect(failure).not.toBeInstanceOf(DaemonUnreachableError);
  });

  it('keeps the CSRF token from a successful login and sends the password only in the body', async () => {
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok-2' }));
    vi.stubGlobal('fetch', send);

    await expect(login('surveyor', 'a-long-passphrase')).resolves.toEqual({ status: 'signed-in' });
    expect(currentCsrfToken()).toBe('tok-2');

    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(init.credentials).toBe('same-origin');
    expect(url).not.toContain('a-long-passphrase');
  });

  // An enrolled authenticator app: the password opens no session yet, only
  // the challenge the code step redeems.
  it('returns the authenticator challenge without a session for an enrolled account', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse(200, { mfaRequired: true, mfaToken: 'mfa-1' })),
    );
    await expect(login('surveyor', 'a-long-passphrase')).resolves.toEqual({
      status: 'totp-required',
      challenge: 'mfa-1',
    });
    expect(currentCsrfToken()).toBe('');
  });

  it('completes the sign-in with the code and keeps the session it returns', async () => {
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok-mfa' }));
    vi.stubGlobal('fetch', send);

    await loginTotp('mfa-1', '123456');
    expect(currentCsrfToken()).toBe('tok-mfa');
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/auth/login/totp');
    expect(JSON.parse(init.body as string)).toEqual({ mfaToken: 'mfa-1', code: '123456' });
  });

  // A refused code is the sign-in's answer, not a lapsed session: nothing is
  // refreshed and nobody is told the session was lost.
  it('rejects a wrong code without renewing or ending a session', async () => {
    const send = vi.fn().mockResolvedValue(
      jsonResponse(401, {
        code: 'unauthenticated',
        message: 'That authenticator code is not correct.',
        field: 'code',
      }),
    );
    vi.stubGlobal('fetch', send);
    const lost = vi.fn();
    const stop = onSessionLost(lost);

    const failure = await loginTotp('mfa-1', '000000').catch((error: unknown) => error);
    stop();
    expect(failure).toMatchObject({ code: 'unauthenticated', field: 'code' });
    expect(send).toHaveBeenCalledTimes(1);
    expect(lost).not.toHaveBeenCalled();
  });

  it('changes the password with the CSRF token and keeps the new session token', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, { csrfToken: 'tok-old' })));
    await loginTotp('mfa-1', '123456');
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok-new' }));
    vi.stubGlobal('fetch', send);

    await expect(
      changePassword({ currentPassword: 'old passphrase', newPassword: 'new passphrase' }),
    ).resolves.toBe('signed-in');
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/auth/password');
    expect(new Headers(init.headers).get('X-CSRF-Token')).toBe('tok-old');
    expect(JSON.parse(init.body as string)).toEqual({
      currentPassword: 'old passphrase',
      newPassword: 'new passphrase',
    });
    expect(currentCsrfToken()).toBe('tok-new');
  });

  // The change stood but no new session could be opened: the daemon cleared
  // the cookies, and the token goes with them.
  it('drops the token when the password changed but the session did not survive', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, { csrfToken: 'tok-old' })));
    await loginTotp('mfa-1', '123456');
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));

    await expect(
      changePassword({ currentPassword: 'old passphrase', newPassword: 'new passphrase' }),
    ).resolves.toBe('signed-out');
    expect(currentCsrfToken()).toBe('');
  });

  it('claims the daemon with the setup code and keeps the session it returns', async () => {
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok-4' }));
    vi.stubGlobal('fetch', send);

    await expect(
      setup({
        code: 'ABCD-EFGH',
        username: 'surveyor',
        password: 'a-long-passphrase',
        updates: 'on',
      }),
    ).resolves.toBe('surveyor');
    expect(currentCsrfToken()).toBe('tok-4');
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/setup/complete');
    expect(JSON.parse(String(init.body))).toEqual({
      code: 'ABCD-EFGH',
      username: 'surveyor',
      password: 'a-long-passphrase',
      updates: 'on',
    });
  });

  it('turns a refusal into an AuthError with the daemon message, hint and request id', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(401, {
          code: 'unauthenticated',
          message: 'That username and password did not match.',
          hint: 'Check both and try again.',
          requestId: 'req-401',
        }),
      ),
    );
    const failure = await login('surveyor', 'pw').catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(AuthError);
    expect(failure).toMatchObject({
      code: 'unauthenticated',
      message: 'That username and password did not match.',
      hint: 'Check both and try again.',
      requestId: 'req-401',
      status: 401,
    });
  });

  it('keeps the field and retry-after of a refusal', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(429, {
          code: 'rate_limited',
          message: 'Too many attempts.',
          field: 'password',
          retryAfter: 30,
        }),
      ),
    );
    await expect(
      setup({ code: 'code', username: 'surveyor', password: 'pw', updates: 'on' }),
    ).rejects.toMatchObject({
      code: 'rate_limited',
      field: 'password',
      retryAfter: 30,
    });
  });

  it('reads a refusal without a body from its status', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 409 })));
    await expect(
      setup({ code: 'code', username: 'surveyor', password: 'pw', updates: 'on' }),
    ).rejects.toMatchObject({
      code: 'conflict',
      message: expect.stringContaining('409'),
    });
  });

  it('reports a fetch with no response as the network code, not as bad credentials', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')));
    const failure = await login('surveyor', 'pw').catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(AuthError);
    expect(failure).toMatchObject({ code: 'network' });
  });

  it('recovers without signing in', async () => {
    const send = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', send);
    await expect(
      recover({ token: 'TOKEN', password: 'a-long-passphrase' }),
    ).resolves.toBeUndefined();
    expect(currentCsrfToken()).toBe('');
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/recovery/complete');
    expect(JSON.parse(String(init.body))).toEqual({
      token: 'TOKEN',
      password: 'a-long-passphrase',
    });
  });

  it('drops the CSRF token on a confirmed logout', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: true,
          authenticated: true,
          username: 's',
          csrfToken: 'tok-3',
        }),
      ),
    );
    await fetchSession();
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    await logout();
    expect(currentCsrfToken()).toBe('');
  });

  it('keeps the session another tab renewed when its own renewal is refused', async () => {
    const lost = vi.fn();
    const stop = onSessionLost(lost);
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/refresh'
          ? jsonResponse(409, { code: 'conflict' })
          : jsonResponse(200, {
              claimed: true,
              authenticated: true,
              username: 'surveyor',
              csrfToken: 'tok-other-tab',
            }),
      ),
    );
    // The first request finds the old session gone; the second has the new one.
    let sent = 0;
    await withSession(
      async () => ++sent,
      () => sent === 1,
    );
    expect(sent).toBe(2);
    expect(currentCsrfToken()).toBe('tok-other-tab');
    expect(lost).not.toHaveBeenCalled();
    stop();
  });

  // Another tab's renewal replaced the CSRF token this tab holds.
  it('reads the session again and retries a refused logout', async () => {
    const tokens: (string | null)[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        if (url === '/api/v1/auth/session') {
          return jsonResponse(200, {
            claimed: true,
            authenticated: true,
            username: 's',
            csrfToken: 'fresh',
          });
        }
        const token = new Headers(init?.headers).get('X-CSRF-Token');
        tokens.push(token);
        return new Response(null, { status: token === 'fresh' ? 204 : 403 });
      }),
    );
    await logout();
    expect(tokens).toEqual([null, 'fresh']);
    expect(currentCsrfToken()).toBe('');
  });

  // Never report signed out while the daemon may still honour the session.
  it('rejects when the daemon never confirms the logout', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/session'
          ? jsonResponse(200, {
              claimed: true,
              authenticated: true,
              username: 's',
              csrfToken: 'fresh',
            })
          : new Response(null, { status: 403 }),
      ),
    );
    await expect(logout()).rejects.toBeInstanceOf(LogoutError);
  });

  it('rejects when the daemon cannot be reached', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: true,
          authenticated: true,
          username: 's',
          csrfToken: 'tok',
        }),
      ),
    );
    await fetchSession();
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')));
    await expect(logout()).rejects.toBeInstanceOf(LogoutError);
  });
});
