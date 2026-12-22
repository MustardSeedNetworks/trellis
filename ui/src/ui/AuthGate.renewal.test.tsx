import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthGate } from './AuthGate';

function session(body: object): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });
}

const SIGNED_IN = { claimed: true, authenticated: true, username: 'surveyor', csrfToken: 'tok-1' };
const ANONYMOUS = { claimed: true, authenticated: false };

describe('AuthGate on a load with a lapsed access token', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  // The access cookie is gone after fifteen minutes; the refresh cookie is not.
  // Every such reload used to end at the sign-in form (#1440).
  it('renews a lapsed session on load instead of asking for a sign-in', async () => {
    let renewed = false;
    const calls: string[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        calls.push(url);
        if (url === '/api/v1/auth/refresh') {
          renewed = true;
          return session(SIGNED_IN);
        }
        return session(renewed ? SIGNED_IN : { ...ANONYMOUS, renewable: true });
      }),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('shell')).toBeInTheDocument();
    expect(calls.filter((url) => url === '/api/v1/auth/refresh')).toHaveLength(1);
  });

  it('asks for a sign-in once when the renewal on load is refused', async () => {
    let cookies = true;
    const calls: string[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        calls.push(url);
        if (url === '/api/v1/auth/refresh') {
          return new Response(JSON.stringify({ code: 'unauthenticated' }), { status: 401 });
        }
        if (url === '/api/v1/auth/logout') {
          cookies = false;
          return new Response(null, { status: 204 });
        }
        return session({ ...ANONYMOUS, renewable: cookies });
      }),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('login-session-expired')).toBeInTheDocument();
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
    expect(calls.filter((url) => url === '/api/v1/auth/refresh')).toHaveLength(1);
    // The dead cookies are dropped, so the next load does not try them again.
    expect(cookies).toBe(false);
  });

  it('does not try a renewal for a visitor who has no session', async () => {
    const fetchMock = vi.fn(async (_url: string) => session(ANONYMOUS));
    vi.stubGlobal('fetch', fetchMock);
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    expect(screen.queryByTestId('login-session-expired')).not.toBeInTheDocument();
    expect(fetchMock.mock.calls.map(([url]) => url)).not.toContain('/api/v1/auth/refresh');
  });
});
