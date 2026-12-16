import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  AuthError,
  currentCsrfToken,
  DaemonUnreachableError,
  fetchSession,
  LogoutError,
  login,
  logout,
  recover,
  resetCsrfToken,
  setup,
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

  it('reads an unclaimed daemon as setup, with the setup-code step and never a token', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: false,
          authenticated: false,
          setupCode: {
            file: '/data/setup/setup-code',
            command: 'sudo -u surveyor cat /data/setup/setup-code',
            shell: 'posix',
          },
          setupCodeExpiresAt: '2026-11-28T12:00:00Z',
        }),
      ),
    );
    await expect(fetchSession()).resolves.toEqual({
      state: 'unclaimed',
      setupCode: {
        file: '/data/setup/setup-code',
        command: 'sudo -u surveyor cat /data/setup/setup-code',
        shell: 'posix',
      },
      setupCodeExpiresAt: '2026-11-28T12:00:00Z',
    });
    expect(currentCsrfToken()).toBe('');
  });

  it('reads a claimed daemon without a session as sign-in, with the recovery steps', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: true,
          authenticated: false,
          recoveryTrigger: {
            file: '/data/recovery/recover',
            command: 'sudo -u surveyor touch /data/recovery/recover',
            shell: 'posix',
          },
          recoveryToken: {
            file: '/data/recovery/recovery-token',
            command: 'sudo -u surveyor cat /data/recovery/recovery-token',
            shell: 'posix',
          },
        }),
      ),
    );
    await expect(fetchSession()).resolves.toEqual({
      state: 'anonymous',
      recoveryTrigger: {
        file: '/data/recovery/recover',
        command: 'sudo -u surveyor touch /data/recovery/recover',
        shell: 'posix',
      },
      recoveryToken: {
        file: '/data/recovery/recovery-token',
        command: 'sudo -u surveyor cat /data/recovery/recovery-token',
        shell: 'posix',
      },
    });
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

    await expect(login('surveyor', 'a-long-passphrase')).resolves.toBe('surveyor');
    expect(currentCsrfToken()).toBe('tok-2');

    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(init.credentials).toBe('same-origin');
    expect(url).not.toContain('a-long-passphrase');
  });

  it('claims the daemon with the setup code and keeps the session it returns', async () => {
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok-4' }));
    vi.stubGlobal('fetch', send);

    await expect(setup('ABCD-EFGH', 'surveyor', 'a-long-passphrase')).resolves.toBe('surveyor');
    expect(currentCsrfToken()).toBe('tok-4');
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/auth/setup');
    expect(JSON.parse(String(init.body))).toEqual({
      code: 'ABCD-EFGH',
      username: 'surveyor',
      password: 'a-long-passphrase',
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
    await expect(setup('code', 'surveyor', 'pw')).rejects.toMatchObject({
      code: 'rate_limited',
      field: 'password',
      retryAfter: 30,
    });
  });

  it('reads a refusal without a body from its status', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 409 })));
    await expect(setup('code', 'surveyor', 'pw')).rejects.toMatchObject({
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
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    await expect(recover('TOKEN', 'a-long-passphrase')).resolves.toBeUndefined();
    expect(currentCsrfToken()).toBe('');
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

  // A stale CSRF token makes the daemon refuse the logout; one refresh renews
  // it and the logout goes again, so the session really ends.
  it('refreshes once and retries a refused logout', async () => {
    const calls: string[] = [];
    let refreshed = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        calls.push(url);
        if (url === '/auth/refresh') {
          refreshed = true;
          return jsonResponse(200, { username: 's', csrfToken: 'fresh' });
        }
        return new Response(null, { status: refreshed ? 204 : 403 });
      }),
    );
    await logout();
    expect(calls).toEqual(['/auth/logout', '/auth/refresh', '/auth/logout']);
    expect(currentCsrfToken()).toBe('');
  });

  // Never report signed out while the daemon may still honour the session.
  it('rejects when the daemon never confirms the logout', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/auth/refresh'
          ? jsonResponse(200, { username: 's', csrfToken: 'fresh' })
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
