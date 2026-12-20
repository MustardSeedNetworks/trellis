import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { currentCsrfToken, resetCsrfToken } from '@/lib/auth';
import { SetupPage } from './SetupPage';

const SETUP_CODE = {
  file: '/data/setup/setup-code',
  command: 'sudo -u surveyor cat /data/setup/setup-code',
  shell: 'posix',
} as const;

const EXPIRES_AT = '2026-11-28T12:00:00Z';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function pending(step: object = SETUP_CODE, expiresAt = EXPIRES_AT) {
  return {
    needsSetup: true,
    defaultUsername: 'admin',
    defaultUpdates: 'on',
    setupCodeStep: step,
    expiresAt,
  };
}

/**
 * daemon answers the setup status with status and the setup itself with
 * complete, and records every call.
 */
function daemon(complete: () => Response, status: () => object = () => pending()) {
  const send = vi
    .fn()
    .mockImplementation(async (url: string) =>
      url === '/api/v1/setup/status' ? jsonResponse(200, status()) : complete(),
    );
  vi.stubGlobal('fetch', send);
  return send;
}

function posts(send: ReturnType<typeof vi.fn>) {
  return send.mock.calls.filter(([url]) => url !== '/api/v1/setup/status');
}

async function fill(code: string, username: string, password: string, confirm = password) {
  await userEvent.type(screen.getByTestId('setup-code'), code);
  await userEvent.clear(screen.getByTestId('setup-username'));
  await userEvent.type(screen.getByTestId('setup-username'), username);
  await userEvent.type(screen.getByTestId('setup-password'), password);
  await userEvent.type(screen.getByTestId('setup-confirm'), confirm);
  await userEvent.click(screen.getByTestId('setup-submit'));
}

describe('SetupPage', () => {
  beforeEach(() => resetCsrfToken());
  afterEach(() => vi.unstubAllGlobals());

  // The operator has to read the file on the host; the page gives the command
  // and how long the code works.
  it('shows the command that reads the setup code, and when the code expires', async () => {
    daemon(() => jsonResponse(500, {}));
    render(<SetupPage onAuthenticated={vi.fn()} />);
    expect(screen.getByTestId('setup-form')).toHaveAccessibleName('Set up Trellis');
    expect(await screen.findByTestId('setup-code-command')).toHaveTextContent(SETUP_CODE.command);
    expect(screen.getByTestId('setup-code-command-shell')).toHaveTextContent(/terminal/);
    expect(screen.getByTestId('setup-code-expires')).toHaveTextContent(
      new Date(EXPIRES_AT).toLocaleTimeString(),
    );
  });

  it('starts the username at the name the daemon suggests', async () => {
    daemon(() => jsonResponse(500, {}));
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await waitFor(() => expect(screen.getByTestId('setup-username')).toHaveValue('admin'));
  });

  // A Windows daemon's command runs in an elevated PowerShell, and the page says so.
  it('says where a Windows command runs', async () => {
    daemon(
      () => jsonResponse(500, {}),
      () =>
        pending({
          file: 'C:\\ProgramData\\Trellis\\setup\\setup-code',
          command: "Get-Content -LiteralPath 'C:\\ProgramData\\Trellis\\setup\\setup-code'",
          shell: 'powershell-admin',
        }),
    );
    render(<SetupPage onAuthenticated={vi.fn()} />);
    expect(await screen.findByTestId('setup-code-command-shell')).toHaveTextContent(
      /PowerShell as administrator/,
    );
  });

  it('shows why the setup status could not be read', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(500, {
          code: 'internal',
          message: 'The daemon could not write the setup code.',
          hint: 'Check the trellisd output.',
          requestId: 'req-status',
        }),
      ),
    );
    render(<SetupPage onAuthenticated={vi.fn()} />);
    expect(await screen.findByTestId('setup-status-error')).toHaveTextContent(
      'The daemon could not write the setup code.',
    );
  });

  it('copies the command', async () => {
    daemon(() => jsonResponse(500, {}));
    const writeText = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } });
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await userEvent.click(await screen.findByTestId('setup-code-command-copy'));
    expect(writeText).toHaveBeenCalledWith(SETUP_CODE.command);
    expect(await screen.findByTestId('setup-code-command-copy')).toHaveTextContent('Copied');
  });

  it('claims the daemon and signs the operator in', async () => {
    const send = daemon(() => jsonResponse(200, { username: 'surveyor', csrfToken: 'tok' }));
    const onAuthenticated = vi.fn();
    render(<SetupPage onAuthenticated={onAuthenticated} />);
    await screen.findByTestId('setup-code-command');

    await fill('ABCD-EFGH', 'surveyor', 'a-long-passphrase');

    await waitFor(() => expect(onAuthenticated).toHaveBeenCalledWith('surveyor'));
    expect(currentCsrfToken()).toBe('tok');
    const [url, init] = posts(send)[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/setup/complete');
    expect(JSON.parse(String(init.body))).toEqual({
      code: 'ABCD-EFGH',
      username: 'surveyor',
      password: 'a-long-passphrase',
      updates: 'on',
    });
  });

  // An air-gapped site turns updates off at setup, before anything can call out.
  it('sends the update choice the operator picks', async () => {
    const send = daemon(() => jsonResponse(200, { username: 'surveyor', csrfToken: 'tok' }));
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await waitFor(() => expect(screen.getByTestId('setup-updates-on')).toBeChecked());

    await userEvent.click(screen.getByTestId('setup-updates-off'));
    await fill('ABCD-EFGH', 'surveyor', 'a-long-passphrase');

    await waitFor(() => expect(posts(send)).toHaveLength(1));
    const [, init] = posts(send)[0] as [string, RequestInit];
    expect(JSON.parse(String(init.body))).toMatchObject({ updates: 'off' });
  });

  // A daemon that names no default leaves the choice to the operator; the
  // page never sends one the operator was not shown.
  it('refuses to submit until an update choice is made', async () => {
    const { defaultUpdates: _, ...noDefault } = pending();
    const send = daemon(
      () => jsonResponse(200, { username: 'surveyor', csrfToken: 'tok' }),
      () => noDefault,
    );
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await screen.findByTestId('setup-code-command');
    expect(screen.getByTestId('setup-updates-on')).not.toBeChecked();

    await fill('ABCD-EFGH', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toBeInTheDocument();
    expect(posts(send)).toHaveLength(0);
  });

  it('refuses mismatched passwords without calling the daemon', async () => {
    const send = daemon(() => jsonResponse(500, {}));
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await screen.findByTestId('setup-code-command');

    await fill('ABCD', 'surveyor', 'a-long-passphrase', 'a-different-one');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent('do not match');
    expect(posts(send)).toHaveLength(0);
  });
  it.each([
    [
      'a wrong setup code',
      400,
      {
        code: 'invalid_input',
        message: 'That setup code does not match the one in the file.',
        hint: 'Read it again from the setup file.',
        field: 'code',
        requestId: 'req-code',
      },
    ],
    [
      'a weak password',
      400,
      {
        code: 'invalid_input',
        message: 'That password is too easy to guess.',
        hint: 'Use a longer passphrase.',
        field: 'password',
        requestId: 'req-weak',
      },
    ],
    [
      'a claimed daemon',
      409,
      {
        code: 'conflict',
        message: 'This daemon is already set up.',
        hint: 'Sign in instead.',
        requestId: 'req-claimed',
      },
    ],
  ])('shows the daemon message, hint and request id for %s', async (_, status, body) => {
    daemon(() => jsonResponse(status, body));
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await screen.findByTestId('setup-code-command');

    await fill('ABCD', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent(body.message);
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(body.hint);
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent(body.requestId);
    // The code is only dropped when the daemon says it is dead.
    expect(screen.getByTestId('setup-code')).toHaveValue('ABCD');
  });

  // The daemon replaced an expired code in the same file; the typed one is dead.
  it('clears an expired code, shows the daemon message and the new code expiry', async () => {
    const RENEWED_AT = '2026-11-28T12:30:00Z';
    let statusReads = 0;
    daemon(
      () =>
        jsonResponse(422, {
          code: 'precondition',
          message: 'That setup code expired.',
          hint: 'A new one is in the same file.',
          field: 'code',
          requestId: 'req-expired',
        }),
      () => {
        statusReads += 1;
        return pending(SETUP_CODE, statusReads === 1 ? EXPIRES_AT : RENEWED_AT);
      },
    );
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await screen.findByTestId('setup-code-expires');

    await fill('OLD-CODE', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent('That setup code expired.');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'A new one is in the same file.',
    );
    expect(screen.getByTestId('setup-code')).toHaveValue('');
    expect(screen.getByTestId('setup-username')).toHaveValue('surveyor');
    await waitFor(() =>
      expect(screen.getByTestId('setup-code-expires')).toHaveTextContent(
        new Date(RENEWED_AT).toLocaleTimeString(),
      ),
    );
  });

  it('keeps the code when a precondition refusal is about another field', async () => {
    daemon(() =>
      jsonResponse(422, { code: 'precondition', message: 'Not yet.', field: 'password' }),
    );
    render(<SetupPage onAuthenticated={vi.fn()} />);
    await screen.findByTestId('setup-code-command');

    await fill('KEEP-ME', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent('Not yet.');
    expect(screen.getByTestId('setup-code')).toHaveValue('KEEP-ME');
  });
});
