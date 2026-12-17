import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import { resetCsrfToken } from '@/lib/auth';
import { LoginPage, RECOVERY_POLL_MS } from './LoginPage';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const refused = () =>
  jsonResponse(401, {
    code: 'unauthenticated',
    message: 'That username and password did not match.',
    hint: 'Check both and try again.',
    requestId: 'req-login',
  });
const rateLimited = () =>
  jsonResponse(429, {
    code: 'rate_limited',
    message: 'Too many sign-in attempts.',
    hint: 'Wait a minute, then try again.',
    requestId: 'req-rate',
    retryAfter: 60,
  });

const TRIGGER = {
  file: '/data/recovery/recover',
  command: 'sudo -u surveyor touch /data/recovery/recover',
  shell: 'posix',
} as const;
const TOKEN = {
  file: '/data/recovery/recovery-token',
  command: 'sudo -u surveyor cat /data/recovery/recovery-token',
  shell: 'posix',
} as const;
const EXPIRES_AT = '2026-11-28T12:00:00Z';
const idle = { active: false, triggerStep: TRIGGER };
const active = { active: true, triggerStep: TRIGGER, tokenStep: TOKEN, expiresAt: EXPIRES_AT };

const RECOVERY_STATUS_URL = '/api/v1/recovery/status';

/**
 * daemon answers the recovery status with status and anything else with
 * answer, and records every call.
 */
function daemon(answer: () => Response, status: () => object = () => active) {
  const send = vi
    .fn()
    .mockImplementation(async (url: string) =>
      url === RECOVERY_STATUS_URL ? jsonResponse(200, status()) : answer(),
    );
  vi.stubGlobal('fetch', send);
  return send;
}

function posts(send: ReturnType<typeof vi.fn>) {
  return send.mock.calls.filter(([url]) => url !== RECOVERY_STATUS_URL);
}

describe('LoginPage', () => {
  beforeEach(() => resetCsrfToken());
  afterEach(() => vi.unstubAllGlobals());

  it('names the product before it asks for credentials', () => {
    render(<LoginPage onAuthenticated={vi.fn()} />);

    expect(screen.getByRole('heading', { level: 1, name: 'Trellis' })).toBeInTheDocument();
    expect(screen.getByText('Wi-Fi survey and planning')).toBeInTheDocument();
    expect(screen.getByTestId('login-form')).toHaveAccessibleName('Sign in');
  });

  it('reports the operator in on a successful login', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok' })),
    );
    const onAuthenticated = vi.fn();
    render(<LoginPage onAuthenticated={onAuthenticated} />);

    await userEvent.type(screen.getByTestId('login-username'), 'surveyor');
    await userEvent.type(screen.getByTestId('login-password'), 'correct-horse-battery');
    await userEvent.click(screen.getByTestId('login-submit'));

    await waitFor(() => expect(onAuthenticated).toHaveBeenCalledWith('surveyor'));
  });

  it('says the credentials were wrong and clears only the password', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () => refused()),
    );
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.type(screen.getByTestId('login-username'), 'surveyor');
    await userEvent.type(screen.getByTestId('login-password'), 'wrong');
    await userEvent.click(screen.getByTestId('login-submit'));

    expect(await screen.findByTestId('login-error')).toHaveTextContent(
      'That username and password do not match.',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Check the username');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-login');
    expect(screen.getByTestId('login-password')).toHaveValue('');
    expect(screen.getByTestId('login-username')).toHaveValue('surveyor');
  });

  it('links the failure to both fields so a screen reader hears why', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () => refused()),
    );
    render(<LoginPage onAuthenticated={vi.fn()} />);

    const username = screen.getByTestId('login-username');
    const password = screen.getByTestId('login-password');
    expect(username).not.toHaveAttribute('aria-describedby');

    await userEvent.type(username, 'surveyor');
    await userEvent.type(password, 'wrong');
    await userEvent.click(screen.getByTestId('login-submit'));

    await screen.findByTestId('login-error');
    const message = expect.stringContaining('That username and password do not match.');
    expect(username).toHaveAccessibleDescription(message);
    expect(password).toHaveAccessibleDescription(message);
    expect(username).toHaveAttribute('aria-invalid', 'true');
    expect(password).toHaveAttribute('aria-invalid', 'true');
  });

  it('describes a rate-limited refusal without marking the fields invalid', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () => rateLimited()),
    );
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.type(screen.getByTestId('login-username'), 'surveyor');
    await userEvent.type(screen.getByTestId('login-password'), 'correct-horse-battery');
    await userEvent.click(screen.getByTestId('login-submit'));

    await screen.findByTestId('login-error');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Wait a few minutes');
    expect(screen.getByTestId('login-password')).toHaveAccessibleDescription(
      expect.stringContaining('Too many sign-in attempts from this address.'),
    );
    // Nothing typed was wrong; the daemon asked the operator to wait.
    expect(screen.getByTestId('login-password')).toHaveAttribute('aria-invalid', 'false');
  });

  it('words a rate-limited refusal differently from a wrong password', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () => rateLimited()),
    );
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.type(screen.getByTestId('login-username'), 'surveyor');
    await userEvent.type(screen.getByTestId('login-password'), 'correct-horse-battery');
    await userEvent.click(screen.getByTestId('login-submit'));

    const waitText = (await screen.findByTestId('login-error')).textContent;

    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () => refused()),
    );
    await userEvent.type(screen.getByTestId('login-password'), 'correct-horse-battery');
    await userEvent.click(screen.getByTestId('login-submit'));

    await waitFor(() => expect(screen.getByTestId('login-error').textContent).not.toBe(waitText));
  });

  describe('in Spanish', () => {
    beforeEach(() => i18n.changeLanguage('es'));
    afterEach(() => i18n.changeLanguage('en'));

    async function signInAgainst(response: Response) {
      vi.stubGlobal(
        'fetch',
        vi.fn().mockImplementation(async () => response.clone()),
      );
      render(<LoginPage onAuthenticated={vi.fn()} />);
      await userEvent.type(screen.getByTestId('login-username'), 'surveyor');
      await userEvent.type(screen.getByTestId('login-password'), 'wrong');
      await userEvent.click(screen.getByTestId('login-submit'));
      return screen.findByTestId('login-error');
    }

    it('words a refused sign-in in Spanish and keeps the request ID', async () => {
      const error = await signInAgainst(refused());
      expect(error).toHaveTextContent('El usuario y la contraseña no coinciden.');
      expect(error).not.toHaveTextContent('did not match');
      expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Comprueba el usuario');
      expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-login');
    });

    it('words a rate-limited refusal in Spanish', async () => {
      const error = await signInAgainst(rateLimited());
      expect(error).toHaveTextContent('Demasiados intentos de inicio de sesión');
      expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Espera unos minutos');
    });

    it('words a daemon fault in Spanish', async () => {
      const error = await signInAgainst(
        jsonResponse(500, {
          code: 'internal',
          message: 'The daemon could not read its account store.',
          requestId: 'req-fault',
        }),
      );
      expect(error).toHaveTextContent('El daemon no pudo completar el inicio de sesión.');
      expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-fault');
    });
  });

  it('does not call the daemon with an empty field', async () => {
    const send = vi.fn();
    vi.stubGlobal('fetch', send);
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.click(screen.getByTestId('login-submit'));

    expect(send).not.toHaveBeenCalled();
    expect(await screen.findByTestId('login-error')).toBeInTheDocument();
  });

  // Recovery needs the host, so the form gives the exact commands to run there.
  it('shows the recovery commands and resets the password with the token', async () => {
    const send = daemon(() => new Response(null, { status: 204 }));
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.click(screen.getByTestId('login-forgot'));
    expect(await screen.findByTestId('recovery-trigger-command')).toHaveTextContent(
      TRIGGER.command,
    );
    expect(screen.getByTestId('recovery-token-command')).toHaveTextContent(TOKEN.command);
    expect(screen.getByTestId('recovery-trigger-command-shell')).toHaveTextContent(/terminal/);
    expect(screen.getByTestId('recovery-token-expires')).toHaveTextContent(
      new Date(EXPIRES_AT).toLocaleTimeString(),
    );

    await userEvent.type(screen.getByTestId('recovery-token'), 'TOKEN-1234');
    await userEvent.type(screen.getByTestId('recovery-password'), 'a-new-long-passphrase');
    await userEvent.type(screen.getByTestId('recovery-confirm'), 'a-new-long-passphrase');
    await userEvent.click(screen.getByTestId('recovery-submit'));

    expect(await screen.findByTestId('login-recovered')).toBeInTheDocument();
    const [url, init] = posts(send)[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/recovery/complete');
    expect(JSON.parse(String(init.body))).toEqual({
      token: 'TOKEN-1234',
      password: 'a-new-long-passphrase',
    });
  });

  // Before the trigger there is no token to read, so the form shows only how
  // to ask; the token's step and expiry arrive with the poll that finds it.
  it('shows the token step once the daemon has written a token', async () => {
    vi.useFakeTimers();
    try {
      let reads = 0;
      daemon(
        () => jsonResponse(500, {}),
        () => {
          reads += 1;
          return reads === 1 ? idle : active;
        },
      );
      render(<LoginPage onAuthenticated={vi.fn()} />);

      fireEvent.click(screen.getByTestId('login-forgot'));
      await act(() => vi.advanceTimersByTimeAsync(0));
      expect(screen.getByTestId('recovery-trigger-command')).toHaveTextContent(TRIGGER.command);
      expect(screen.queryByTestId('recovery-token-command')).not.toBeInTheDocument();
      expect(screen.queryByTestId('recovery-token-expires')).not.toBeInTheDocument();

      await act(() => vi.advanceTimersByTimeAsync(RECOVERY_POLL_MS));
      expect(screen.getByTestId('recovery-token-command')).toHaveTextContent(TOKEN.command);
      expect(screen.getByTestId('recovery-token-expires')).toBeInTheDocument();
    } finally {
      vi.useRealTimers();
    }
  });

  it('refuses mismatched recovery passwords without calling the daemon', async () => {
    const send = daemon(() => jsonResponse(500, {}));
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.click(screen.getByTestId('login-forgot'));
    await userEvent.type(screen.getByTestId('recovery-token'), 'TOKEN');
    await userEvent.type(screen.getByTestId('recovery-password'), 'one-long-passphrase');
    await userEvent.type(screen.getByTestId('recovery-confirm'), 'another-passphrase');
    await userEvent.click(screen.getByTestId('recovery-submit'));

    expect(await screen.findByTestId('recovery-error')).toHaveTextContent('do not match');
    expect(posts(send)).toHaveLength(0);
  });

  it('says a recovery token is wrong', async () => {
    daemon(() =>
      jsonResponse(400, {
        code: 'invalid_input',
        message: 'That recovery token is not valid.',
        hint: 'Read it again from the token file.',
        field: 'token',
        requestId: 'req-recover',
      }),
    );
    render(<LoginPage onAuthenticated={vi.fn()} />);

    await userEvent.click(screen.getByTestId('login-forgot'));
    await userEvent.type(screen.getByTestId('recovery-token'), 'WRONG');
    await userEvent.type(screen.getByTestId('recovery-password'), 'a-new-long-passphrase');
    await userEvent.type(screen.getByTestId('recovery-confirm'), 'a-new-long-passphrase');
    await userEvent.click(screen.getByTestId('recovery-submit'));

    expect(await screen.findByTestId('recovery-error')).toHaveTextContent(
      'That recovery token is not valid.',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Read it again from the token file.',
    );
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-recover');
  });

  // The daemon only notices the trigger file when it is asked, so the open
  // form asks at once and keeps asking, and stops when it closes.
  it('asks the daemon to look for the trigger while the recovery form is open', async () => {
    vi.useFakeTimers();
    try {
      const send = daemon(
        () => jsonResponse(500, {}),
        () => idle,
      );
      render(<LoginPage onAuthenticated={vi.fn()} />);

      fireEvent.click(screen.getByTestId('login-forgot'));
      await act(() => vi.advanceTimersByTimeAsync(RECOVERY_POLL_MS * 2));
      expect(send.mock.calls.filter(([url]) => url === RECOVERY_STATUS_URL)).toHaveLength(3);

      fireEvent.click(screen.getByTestId('recovery-cancel'));
      await act(() => vi.advanceTimersByTimeAsync(RECOVERY_POLL_MS * 2));
      expect(send).toHaveBeenCalledTimes(3);
    } finally {
      vi.useRealTimers();
    }
  });
});
