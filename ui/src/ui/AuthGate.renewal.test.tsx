import { act, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthGate, PROBE_RETRY_MS } from './AuthGate';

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
    vi.useRealTimers();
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
          // The daemon clears a dead session's cookies with the refusal.
          cookies = false;
          return new Response(JSON.stringify({ code: 'unauthenticated' }), { status: 401 });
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
    // Signing out could end the session another tab was just given.
    expect(calls).not.toContain('/api/v1/auth/logout');
  });

  it('says why when the daemon is too busy to renew, then carries on by itself', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let busy = true;
    let renewed = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/api/v1/auth/refresh') {
          if (busy) {
            return new Response(JSON.stringify({ code: 'rate_limited', message: 'Slow down.' }), {
              status: 429,
            });
          }
          renewed = true;
        }
        return session(renewed ? SIGNED_IN : { ...ANONYMOUS, renewable: true });
      }),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('daemon-fault')).toHaveTextContent('Slow down.');
    expect(screen.queryByTestId('login-form')).not.toBeInTheDocument();

    busy = false;
    await act(() => vi.advanceTimersByTimeAsync(PROBE_RETRY_MS));
    expect(await screen.findByTestId('shell')).toBeInTheDocument();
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
