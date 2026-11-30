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

  it('reads an unclaimed daemon as setup, with the code path and never a token', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: false,
          authenticated: false,
          setupCodePath: '/data/setup/setup-code',
          setupCodeExpiresAt: '2026-11-28T12:00:00Z',
        }),
      ),
    );
    await expect(fetchSession()).resolves.toEqual({
      state: 'unclaimed',
      setupCodePath: '/data/setup/setup-code',
      setupCodeExpiresAt: '2026-11-28T12:00:00Z',
    });
    expect(currentCsrfToken()).toBe('');
  });

  it('reads a claimed daemon without a session as sign-in, with the recovery paths', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(200, {
          claimed: true,
          authenticated: false,
          recoveryTriggerPath: '/data/recovery/recover',
          recoveryTokenPath: '/data/recovery/recovery-token',
        }),
      ),
    );
    await expect(fetchSession()).resolves.toEqual({
      state: 'anonymous',
      recoveryTriggerPath: '/data/recovery/recover',
      recoveryTokenPath: '/data/recovery/recovery-token',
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

  // No answer is an authentication answer of either kind: not "open", which is
  // what a 404 used to mean, and not "sign in".
  it.each([
    ['a network failure', () => Promise.reject(new TypeError('network'))],
    ['a 404', () => Promise.resolve(new Response(null, { status: 404 }))],
    ['a 500', () => Promise.resolve(jsonResponse(500, { error: 'unavailable' }))],
    ['an HTML page', () => Promise.resolve(new Response('<!doctype html>', { status: 200 }))],
  ])('treats %s as an unreachable daemon', async (_, answer) => {
    vi.stubGlobal('fetch', vi.fn(answer));
    await expect(fetchSession()).rejects.toBeInstanceOf(DaemonUnreachableError);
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

  it.each([
    [401, { error: 'invalid' }, 'invalid'],
    [429, { error: 'rateLimited' }, 'rateLimited'],
    [400, { error: 'setupCode' }, 'setupCode'],
    [400, { error: 'tooWeak' }, 'tooWeak'],
    [409, { error: 'claimed' }, 'claimed'],
    [400, { error: 'something new' }, 'unavailable'],
  ])('maps HTTP %i %j to the %s failure', async (status, body, reason) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(status, body)));
    await expect(setup('code', 'surveyor', 'pw')).rejects.toMatchObject({ reason });
  });

  it('reports an unreachable daemon as unavailable, not as bad credentials', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')));
    await expect(login('surveyor', 'pw')).rejects.toBeInstanceOf(AuthError);
    await expect(login('surveyor', 'pw')).rejects.toMatchObject({ reason: 'unavailable' });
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
