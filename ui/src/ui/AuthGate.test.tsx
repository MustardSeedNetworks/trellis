import { act, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLayoutEffect } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { currentCsrfToken } from '@/lib/auth';
import { fetchHealth } from '@/lib/health';
import { AuthGate, PROBE_RETRY_MS, useAuth } from './AuthGate';

function SignOutProbe() {
  const { signOut } = useAuth();
  return (
    <button type="button" data-testid="shell" onClick={signOut}>
      sign out
    </button>
  );
}

function RefusedAsItAppears() {
  useLayoutEffect(() => {
    void fetchHealth().then(undefined, () => undefined);
  }, []);
  return <div data-testid="shell" />;
}

function session(body: object): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });
}

const SIGNED_IN = { claimed: true, authenticated: true, username: 'surveyor', csrfToken: 'tok-1' };
const ANONYMOUS = { claimed: true, authenticated: false };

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

  describe('on an unclaimed daemon', () => {
    const PENDING = {
      needsSetup: true,
      defaultUsername: 'admin',
      defaultUpdates: 'on',
      setupCodeStep: {
        file: '/data/setup/setup-code',
        command: 'sudo -u surveyor cat /data/setup/setup-code',
        shell: 'posix',
      },
      expiresAt: '2026-11-28T12:00:00Z',
    };
    const READINESS = {
      ready: false,
      items: [
        { id: 'capture', state: 'ready', title: 'Wi-Fi capture' },
        {
          id: 'iperf3',
          state: 'missing',
          title: 'iperf3 for throughput tests',
          action: { installer: 'sudo apt install iperf3' },
        },
      ],
    };

    /**
     * An unclaimed daemon whose setup status is status and whose claim answers
     * complete. Once the claim succeeds, or the status says another browser
     * finished setup, the session probe reports a claimed daemon, as trellisd
     * does: signed in after this browser's claim, signed out after another's.
     */
    function unclaimed(status: () => Response, complete?: () => Response) {
      let claimed: 'no' | 'here' | 'elsewhere' = 'no';
      const send = vi.fn().mockImplementation(async (url: string) => {
        if (url === '/api/v1/setup/status') {
          const response = status();
          const body: unknown = await response.clone().json();
          if (
            typeof body === 'object' &&
            body !== null &&
            'needsSetup' in body &&
            !body.needsSetup
          ) {
            claimed = 'elsewhere';
          }
          return response;
        }
        if (url === '/api/v1/setup/complete' && complete) {
          const response = complete();
          if (response.ok) claimed = 'here';
          return response;
        }
        if (url === '/api/v1/readiness') return session(READINESS);
        if (claimed === 'here') return session(SIGNED_IN);
        if (claimed === 'elsewhere') return session(ANONYMOUS);
        return session({ claimed: false, authenticated: false });
      });
      vi.stubGlobal('fetch', send);
      return send;
    }

    function claimBody(send: ReturnType<typeof vi.fn>): unknown {
      const call = send.mock.calls.find(([url]) => url === '/api/v1/setup/complete');
      return call ? JSON.parse((call[1] as RequestInit).body as string) : undefined;
    }

    it('shows the setup wizard, with the command that reads the code', async () => {
      unclaimed(() => session(PENDING));
      render(
        <AuthGate>
          <div data-testid="shell" />
        </AuthGate>,
      );
      expect(await screen.findByTestId('setup-frame')).toHaveAccessibleName('Set up Trellis');
      expect(await screen.findByTestId('setup-code-step')).toHaveTextContent(
        'sudo -u surveyor cat /data/setup/setup-code',
      );
      expect(screen.getByTestId('setup-username')).toHaveValue('admin');
      expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
    });

    // The claim carries the update choice and signs the browser in; the app
    // appears only when the wizard finishes.
    it('claims the daemon with the code, the account and the update choice, then shows the app', async () => {
      const send = unclaimed(
        () => session(PENDING),
        () => session({ username: 'first-operator', csrfToken: 'tok-setup' }),
      );
      render(
        <AuthGate>
          <div data-testid="shell" />
        </AuthGate>,
      );
      await userEvent.type(await screen.findByTestId('setup-code'), 'ABCD-1234');
      await userEvent.clear(screen.getByTestId('setup-username'));
      await userEvent.type(screen.getByTestId('setup-username'), 'first-operator');
      await userEvent.type(screen.getByTestId('setup-password'), 'a long enough passphrase');
      await userEvent.click(screen.getByTestId('setup-account-continue'));
      expect(await screen.findByTestId('setup-updates-on')).toBeChecked();
      await userEvent.click(screen.getByTestId('setup-updates-off'));
      await userEvent.click(screen.getByTestId('setup-submit'));
      // The authenticator app is offered after the claim, and can wait.
      await userEvent.click(await screen.findByTestId('setup-secure-skip'));

      // The wizard ends on the host's readiness report, after the claim.
      const items = await screen.findAllByTestId('setup-readiness-item');
      expect(items.map((item) => item.dataset.itemId)).toEqual(['capture', 'iperf3']);
      expect(items[1]).toHaveAttribute('data-state', 'missing');
      expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
      await userEvent.click(screen.getByTestId('setup-readiness-continue'));

      expect(await screen.findByTestId('shell')).toBeInTheDocument();
      expect(claimBody(send)).toEqual({
        code: 'ABCD-1234',
        username: 'first-operator',
        password: 'a long enough passphrase',
        updates: 'off',
      });
      // The probe after the wizard hands the session's token back.
      expect(currentCsrfToken()).toBe('tok-1');
    });

    // The first-run link carried the code: there is no field to fill, and the
    // claim sends the link's code.
    it('uses the code from the first-run link', async () => {
      const send = unclaimed(
        () => session(PENDING),
        () => session({ username: 'admin', csrfToken: 'tok-link' }),
      );
      render(
        <AuthGate setupCode="LINK-CODE">
          <div data-testid="shell" />
        </AuthGate>,
      );
      await userEvent.type(await screen.findByTestId('setup-password'), 'a long enough passphrase');
      expect(screen.queryByTestId('setup-code')).not.toBeInTheDocument();
      await userEvent.click(screen.getByTestId('setup-account-continue'));
      await userEvent.click(await screen.findByTestId('setup-submit'));
      await userEvent.click(await screen.findByTestId('setup-secure-skip'));
      await userEvent.click(await screen.findByTestId('setup-readiness-continue'));

      expect(await screen.findByTestId('shell')).toBeInTheDocument();
      expect(claimBody(send)).toMatchObject({ code: 'LINK-CODE', username: 'admin' });
    });

    // A wrong code goes back on the code field; nothing is signed in.
    it('puts a refused code back on the code field', async () => {
      unclaimed(
        () => session(PENDING),
        () =>
          new Response(
            JSON.stringify({
              code: 'permission_denied',
              message: 'That setup code is not right.',
              field: 'code',
            }),
            { status: 403, headers: { 'Content-Type': 'application/json' } },
          ),
      );
      render(
        <AuthGate>
          <div data-testid="shell" />
        </AuthGate>,
      );
      await userEvent.type(await screen.findByTestId('setup-code'), 'WRONG');
      await userEvent.type(screen.getByTestId('setup-password'), 'a long enough passphrase');
      await userEvent.click(screen.getByTestId('setup-account-continue'));
      await userEvent.click(await screen.findByTestId('setup-submit'));

      expect(await screen.findByText('That setup code is not right.')).toBeInTheDocument();
      expect(screen.getByTestId('setup-code')).toBeInTheDocument();
      expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
    });

    // A daemon that cannot write its code answers 503 with what to fix;
    // Retry asks again without a restart (FR-F6).
    it('shows why the setup code is unavailable and retries', async () => {
      let ready = false;
      unclaimed(() =>
        ready
          ? session(PENDING)
          : new Response(
              JSON.stringify({
                code: 'unavailable',
                message: 'Trellis could not write the setup code.',
                hint: 'Fix the setup directory, then retry.',
              }),
              { status: 503, headers: { 'Content-Type': 'application/json' } },
            ),
      );
      render(
        <AuthGate>
          <div data-testid="shell" />
        </AuthGate>,
      );
      expect(await screen.findByTestId('setup-status-error')).toHaveTextContent(
        'Trellis could not write the setup code.',
      );
      expect(screen.getByTestId('setup-status-error')).toHaveTextContent(
        'Fix the setup directory, then retry.',
      );
      ready = true;
      await userEvent.click(screen.getByTestId('setup-retry'));
      expect(await screen.findByTestId('setup-code-step')).toBeInTheDocument();
    });

    // Setup finished in another browser while this one loaded: sign in.
    it('moves to sign-in when setup was already done', async () => {
      unclaimed(() => session({ needsSetup: false }));
      render(
        <AuthGate>
          <div data-testid="shell" />
        </AuthGate>,
      );
      expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    });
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

  it('says where passkeys work when the page is opened at another address', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(session({ ...ANONYMOUS, passkeyOrigin: 'https://localhost:8446' })),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('login-passkey-elsewhere')).toHaveTextContent(
      'https://localhost:8446',
    );
    expect(screen.queryByTestId('login-passkey')).not.toBeInTheDocument();
  });

  it('says nothing about passkeys on the address they work on', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(session({ ...ANONYMOUS, passkeyOrigin: window.location.origin })),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    expect(screen.queryByTestId('login-passkey-elsewhere')).not.toBeInTheDocument();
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

  // An enrolled authenticator app: the password earns the code step, and the
  // code opens the session.
  it('signs in through the authenticator code step', async () => {
    let signedIn = false;
    const send = vi.fn(async (url: string, _init?: RequestInit) => {
      if (url === '/api/v1/auth/login') return session({ mfaRequired: true, mfaToken: 'mfa-1' });
      if (url === '/api/v1/auth/login/totp') {
        signedIn = true;
        return session({ username: 'surveyor', csrfToken: 'tok-mfa' });
      }
      return session(signedIn ? SIGNED_IN : ANONYMOUS);
    });
    vi.stubGlobal('fetch', send);
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    await userEvent.type(await screen.findByTestId('login-username'), 'surveyor');
    await userEvent.type(screen.getByTestId('login-password'), 'a long enough passphrase');
    await userEvent.click(screen.getByTestId('login-submit'));
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
    await userEvent.type(await screen.findByTestId('login-totp-code'), '123456');
    await userEvent.click(screen.getByTestId('login-totp-submit'));

    expect(await screen.findByTestId('shell')).toBeInTheDocument();
    const totp = send.mock.calls.find(([url]) => url === '/api/v1/auth/login/totp');
    expect(JSON.parse(totp?.[1]?.body as string)).toEqual({ mfaToken: 'mfa-1', code: '123456' });
  });

  // The daemon spends the challenge on a wrong code, so the form goes back to
  // the password and says so, and the session is never reported lost.
  it('returns to the password after a refused code', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/api/v1/auth/login') return session({ mfaRequired: true, mfaToken: 'mfa-1' });
        if (url === '/api/v1/auth/login/totp') {
          return new Response(
            JSON.stringify({ code: 'unauthenticated', message: 'Wrong code.', field: 'code' }),
            { status: 401, headers: { 'Content-Type': 'application/json' } },
          );
        }
        return session(ANONYMOUS);
      }),
    );
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    await userEvent.type(await screen.findByTestId('login-username'), 'surveyor');
    await userEvent.type(screen.getByTestId('login-password'), 'a long enough passphrase');
    await userEvent.click(screen.getByTestId('login-submit'));
    await userEvent.type(await screen.findByTestId('login-totp-code'), '000000');
    await userEvent.click(screen.getByTestId('login-totp-submit'));

    expect(await screen.findByTestId('login-password')).toBeInTheDocument();
    expect(screen.getByTestId('login-error')).toHaveTextContent('That code was not accepted');
    expect(screen.queryByTestId('login-session-expired')).not.toBeInTheDocument();
  });

  // Recovery: the form behind "Forgot your password?" resets the password,
  // and sign-in then says it was reset.
  it('recovers a lost password and says so at sign-in', async () => {
    const send = vi.fn(async (url: string, _init?: RequestInit) => {
      if (url === '/api/v1/recovery/status') {
        return session({
          active: true,
          tokenStep: {
            file: '/data/recovery/recovery-token',
            command: 'cat token',
            shell: 'posix',
          },
          expiresAt: '2026-12-21T12:15:00Z',
        });
      }
      if (url === '/api/v1/recovery/complete') return new Response(null, { status: 204 });
      return session(ANONYMOUS);
    });
    vi.stubGlobal('fetch', send);
    render(
      <AuthGate>
        <div data-testid="shell" />
      </AuthGate>,
    );
    await userEvent.click(await screen.findByTestId('login-forgot'));
    expect(await screen.findByTestId('recovery-token-command')).toHaveTextContent('cat token');
    await userEvent.type(screen.getByTestId('recovery-token'), 'TOKEN');
    await userEvent.type(screen.getByTestId('recovery-password'), 'a new long passphrase');
    await userEvent.click(screen.getByTestId('recovery-submit'));
    await userEvent.click(await screen.findByTestId('recovery-sign-in'));

    expect(await screen.findByTestId('login-recovered')).toHaveTextContent('Password reset.');
    const complete = send.mock.calls.find(([url]) => url === '/api/v1/recovery/complete');
    expect(JSON.parse(complete?.[1]?.body as string)).toEqual({
      token: 'TOKEN',
      password: 'a new long passphrase',
    });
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
        if (url === '/api/v1/auth/refresh') {
          ended = true;
          return new Response(JSON.stringify({ error: 'invalid' }), { status: 401 });
        }
        if (url === '/api/v1/health') return new Response('{}', { status: 401 });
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
      await expect(fetchHealth()).rejects.toMatchObject({ status: 401 });
    });
    expect(await screen.findByTestId('login-form')).toBeInTheDocument();
    expect(screen.queryByTestId('shell')).not.toBeInTheDocument();
    expect(screen.getByTestId('login-session-expired')).toHaveTextContent(
      'Your session expired. Sign in again.',
    );
  });

  // The app is on screen before React runs its passive effects, so a refusal
  // that lands in between must already have a listener.
  it('returns to the login form when the session ends as the app appears', async () => {
    let ended = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/api/v1/auth/refresh') {
          ended = true;
          return new Response(JSON.stringify({ error: 'invalid' }), { status: 401 });
        }
        if (url === '/api/v1/health') return new Response('{}', { status: 401 });
        return session(ended ? ANONYMOUS : SIGNED_IN);
      }),
    );
    // Outside act, which would run the passive effects with the commit.
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', false);
    render(
      <AuthGate>
        <RefusedAsItAppears />
      </AuthGate>,
    );
    expect(await screen.findByTestId('login-session-expired')).toBeInTheDocument();
    expect(ended).toBe(true);
  });

  // Signing out on purpose is not an expiry; telling the operator their
  // session expired after they ended it would be wrong.
  it('does not claim the session expired when the operator signed out', async () => {
    // Signed in until the logout, anonymous after it, as the daemon answers.
    let loggedOut = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/api/v1/auth/logout') {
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
        if (url === '/api/v1/auth/logout') {
          return new Response(null, { status: 403 });
        }
        if (url === '/api/v1/auth/refresh') {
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
