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

const paths = {
  recoveryTrigger: {
    file: '/data/recovery/recover',
    command: 'sudo -u surveyor touch /data/recovery/recover',
    shell: 'posix',
  } as const,
  recoveryToken: {
    file: '/data/recovery/recovery-token',
    command: 'sudo -u surveyor cat /data/recovery/recovery-token',
    shell: 'posix',
  } as const,
};

describe('LoginPage', () => {
  beforeEach(() => resetCsrfToken());
  afterEach(() => vi.unstubAllGlobals());

  it('names the product before it asks for credentials', () => {
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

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
    render(<LoginPage onAuthenticated={onAuthenticated} {...paths} />);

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
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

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
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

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
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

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
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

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
      render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);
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
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

    await userEvent.click(screen.getByTestId('login-submit'));

    expect(send).not.toHaveBeenCalled();
    expect(await screen.findByTestId('login-error')).toBeInTheDocument();
  });

  // Recovery needs the host, so the form gives the exact commands to run there.
  it('shows the recovery commands and resets the password with the token', async () => {
    const send = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', send);
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

    await userEvent.click(screen.getByTestId('login-forgot'));
    expect(screen.getByTestId('recovery-trigger-command')).toHaveTextContent(
      paths.recoveryTrigger.command,
    );
    expect(screen.getByTestId('recovery-token-command')).toHaveTextContent(
      paths.recoveryToken.command,
    );
    expect(screen.getByTestId('recovery-trigger-command-shell')).toHaveTextContent(/terminal/);

    await userEvent.type(screen.getByTestId('recovery-token'), 'TOKEN-1234');
    await userEvent.type(screen.getByTestId('recovery-password'), 'a-new-long-passphrase');
    await userEvent.type(screen.getByTestId('recovery-confirm'), 'a-new-long-passphrase');
    await userEvent.click(screen.getByTestId('recovery-submit'));

    expect(await screen.findByTestId('login-recovered')).toBeInTheDocument();
    const [url, init] = send.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/auth/recover');
    expect(JSON.parse(String(init.body))).toEqual({
      token: 'TOKEN-1234',
      password: 'a-new-long-passphrase',
    });
  });

  it('refuses mismatched recovery passwords without calling the daemon', async () => {
    const send = vi.fn();
    vi.stubGlobal('fetch', send);
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

    await userEvent.click(screen.getByTestId('login-forgot'));
    await userEvent.type(screen.getByTestId('recovery-token'), 'TOKEN');
    await userEvent.type(screen.getByTestId('recovery-password'), 'one-long-passphrase');
    await userEvent.type(screen.getByTestId('recovery-confirm'), 'another-passphrase');
    await userEvent.click(screen.getByTestId('recovery-submit'));

    expect(await screen.findByTestId('recovery-error')).toHaveTextContent('do not match');
    expect(send).not.toHaveBeenCalled();
  });

  it('says a recovery token is wrong', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () =>
        jsonResponse(400, {
          code: 'invalid_input',
          message: 'That recovery token is not valid.',
          hint: 'Read it again from the token file.',
          field: 'token',
          requestId: 'req-recover',
        }),
      ),
    );
    render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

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
  // form keeps asking.
  it('asks the daemon to look for the trigger while the recovery form is open', async () => {
    vi.useFakeTimers();
    try {
      const send = vi.fn().mockResolvedValue(jsonResponse(200, { claimed: true }));
      vi.stubGlobal('fetch', send);
      render(<LoginPage onAuthenticated={vi.fn()} {...paths} />);

      fireEvent.click(screen.getByTestId('login-forgot'));
      await act(() => vi.advanceTimersByTimeAsync(RECOVERY_POLL_MS * 2));
      expect(send.mock.calls.filter(([url]) => url === '/auth/session')).toHaveLength(2);

      fireEvent.click(screen.getByTestId('recovery-cancel'));
      await act(() => vi.advanceTimersByTimeAsync(RECOVERY_POLL_MS * 2));
      expect(send).toHaveBeenCalledTimes(2);
    } finally {
      vi.useRealTimers();
    }
  });
});
