import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { refreshSession } from '@/lib/auth';
import { AuthGate, PROBE_RETRY_MS, useAuth } from './AuthGate';

function SignOutProbe() {
  const { signOut } = useAuth();
  return (
    <button type="button" data-testid="shell" onClick={signOut}>
      sign out
    </button>
  );
}

function session(body: object): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });
}

const SIGNED_IN = { claimed: true, authenticated: true, username: 'surveyor', csrfToken: 'tok-1' };
const ANONYMOUS = {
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
};

describe('AuthGate', () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  // Blank is indistinguishable from broken: until the probe answers, the
  // screen says what it is waiting for.
  it('shows a checking state, not a blank screen, while the probe is pending', async () => {
    let answer: (response: Response) => void = () => {};
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise<Response>((resolve) => (answer = resolve))),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );

    expect(screen.getByTestId('auth-checking')).toHaveTextContent('Checking your session');
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();

    await act(async () => answer(session(SIGNED_IN)));
    expect(screen.queryByTestId('auth-checking')).not.toBeInTheDocument();
    expect(screen.getByTestId('shell')).toBeInTheDocument();
  });

  // There is no open mode any more (ADR-0012): a daemon answering 404 is not
  // one that wants no login. It answered, so it is a fault with its details,
  // and the app is never rendered.
  it('never renders the app for a 404, and shows the fault the daemon gave', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            code: 'not_found',
            message: 'No session endpoint here.',
            hint: 'Check the daemon version.',
            requestId: 'req-404',
          }),
          { status: 404, headers: { 'Content-Type': 'application/json' } },
        ),
      ),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('daemon-fault')).toBeInTheDocument();
    expect(screen.getByTestId('action-error')).toHaveTextContent('No session endpoint here.');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Check the daemon version.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-404');
    expect(screen.queryByTestId('daemon-unreachable')).not.toBeInTheDocument();
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
  });

  it('shows the setup form, with the code path, on an unclaimed daemon', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          session({
            claimed: false,
            setupCode: {
              file: '/data/setup/setup-code',
              command: 'sudo -u surveyor cat /data/setup/setup-code',
              shell: 'posix',
            },
          }),
        ),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('setup-form')).toBeInTheDocument();
    expect(screen.getByTestId('setup-code-command')).toHaveTextContent(
      'sudo -u surveyor cat /data/setup/setup-code',
    );
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
  });

  it('shows the login form when the daemon wants a session we do not have', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(session(ANONYMOUS)));
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
  });

  // An unreachable daemon is not an authentication answer: asking for a
  // password at nothing teaches the operator to type it anywhere, and a shell
  // of pages that all fail says nothing about why. It says so, and asks again.
  it('says the daemon is unreachable and retries until it answers, never asking for a password', async () => {
    vi.useFakeTimers();
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError('network'))
      .mockRejectedValueOnce(new TypeError('network'))
      .mockResolvedValue(session(ANONYMOUS));
    vi.stubGlobal('fetch', fetchMock);
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );

    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(screen.getByTestId('daemon-unreachable')).toHaveTextContent(
      "Can't reach the Trellis daemon",
    );
    expect(screen.queryByTestId('login-form')).not.toBeInTheDocument();
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();

    await act(() => vi.advanceTimersByTimeAsync(PROBE_RETRY_MS));
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(screen.getByTestId('daemon-unreachable')).toBeInTheDocument();

    await act(() => vi.advanceTimersByTimeAsync(PROBE_RETRY_MS));
    expect(screen.queryByTestId('daemon-unreachable')).not.toBeInTheDocument();
    expect(screen.getByTestId('login-form')).toBeInTheDocument();
  });

  // A refresh the daemon refuses (revoked, or past its week) means the session
  // is over; the operator must see the sign-in form, not a page of errors.
  it('returns to the login form when the session cannot be renewed', async () => {
    // The daemon has ended the session: the refresh is refused and the probe
    // that follows finds no session.
    let ended = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/auth/refresh') {
          ended = true;
          return new Response(JSON.stringify({ error: 'invalid' }), { status: 401 });
        }
        return session(ended ? ANONYMOUS : SIGNED_IN);
      }),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('shell')).toBeInTheDocument();

    await act(async () => {
      await refreshSession();
    });
    expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
    expect(screen.getByTestId('login-session-expired')).toHaveTextContent(
      'Your session expired. Sign in again.',
    );
  });

  // Signing out on purpose is not an expiry; telling the operator their
  // session expired after they ended it would be wrong.
  it('does not claim the session expired when the operator signed out', async () => {
    // Signed in until the logout, anonymous after it, as the daemon answers.
    let loggedOut = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/auth/logout') {
          loggedOut = true;
          return new Response(null, { status: 204 });
        }
        return session(loggedOut ? ANONYMOUS : SIGNED_IN);
      }),
    );
    render(
      <AuthGate>
        <SignOutProbe />
      </AuthGate>,
    );

    fireEvent.click(await screen.findByTestId('shell'));

    expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    expect(screen.queryByTestId('login-session-expired')).not.toBeInTheDocument();
  });

  it('keeps the app and warns when the daemon does not confirm a sign-out', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/auth/logout') {
          return new Response(null, { status: 403 });
        }
        if (url === '/auth/refresh') {
          return session({ username: 'surveyor', csrfToken: 'tok-2' });
        }
        return session(SIGNED_IN);
      }),
    );
    render(
      <AuthGate>
        <SignOutProbe />
      </AuthGate>,
    );

    fireEvent.click(await screen.findByTestId('shell'));

    expect(await screen.findByTestId('sign-out-failed')).toHaveTextContent('may still be active');
    expect(screen.getByTestId('shell')).toBeInTheDocument();
    expect(screen.queryByTestId('login-form')).not.toBeInTheDocument();
  });
});
