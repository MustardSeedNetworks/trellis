import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { currentCsrfToken, resetCsrfToken } from '@/lib/auth';
import { SetupPage } from './SetupPage';

const CODE_PATH = '/data/setup/setup-code';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

async function fill(code: string, username: string, password: string, confirm = password) {
  await userEvent.type(screen.getByTestId('setup-code'), code);
  await userEvent.type(screen.getByTestId('setup-username'), username);
  await userEvent.type(screen.getByTestId('setup-password'), password);
  await userEvent.type(screen.getByTestId('setup-confirm'), confirm);
  await userEvent.click(screen.getByTestId('setup-submit'));
}

describe('SetupPage', () => {
  beforeEach(() => resetCsrfToken());
  afterEach(() => vi.unstubAllGlobals());

  // The operator has to find the file on the host; the page names it.
  it('shows where the setup code is', () => {
    render(<SetupPage setupCodePath={CODE_PATH} onAuthenticated={vi.fn()} />);
    expect(screen.getByTestId('setup-form')).toHaveAccessibleName('Set up Trellis');
    expect(screen.getByTestId('setup-code-path')).toHaveTextContent(CODE_PATH);
  });

  it('claims the daemon and signs the operator in', async () => {
    const send = vi
      .fn()
      .mockResolvedValue(jsonResponse(200, { username: 'surveyor', csrfToken: 'tok' }));
    vi.stubGlobal('fetch', send);
    const onAuthenticated = vi.fn();
    render(<SetupPage setupCodePath={CODE_PATH} onAuthenticated={onAuthenticated} />);

    await fill('ABCD-EFGH', 'surveyor', 'a-long-passphrase');

    await waitFor(() => expect(onAuthenticated).toHaveBeenCalledWith('surveyor'));
    expect(currentCsrfToken()).toBe('tok');
    const [url] = send.mock.calls[0] as [string];
    expect(url).toBe('/auth/setup');
  });

  it('refuses mismatched passwords without calling the daemon', async () => {
    const send = vi.fn();
    vi.stubGlobal('fetch', send);
    render(<SetupPage setupCodePath={CODE_PATH} onAuthenticated={vi.fn()} />);

    await fill('ABCD', 'surveyor', 'a-long-passphrase', 'a-different-one');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent('do not match');
    expect(send).not.toHaveBeenCalled();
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
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () => jsonResponse(status, body)),
    );
    render(<SetupPage setupCodePath={CODE_PATH} onAuthenticated={vi.fn()} />);

    await fill('ABCD', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent(body.message);
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(body.hint);
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent(body.requestId);
    // The code is only dropped when the daemon says it is dead.
    expect(screen.getByTestId('setup-code')).toHaveValue('ABCD');
  });

  // The daemon replaced an expired code in the same file; the typed one is dead.
  it('clears an expired code and shows the daemon message that a new one is in the file', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation(async () =>
        jsonResponse(422, {
          code: 'precondition',
          message: 'That setup code expired.',
          hint: 'A new one is in the same file.',
          field: 'code',
          requestId: 'req-expired',
        }),
      ),
    );
    render(<SetupPage setupCodePath={CODE_PATH} onAuthenticated={vi.fn()} />);

    await fill('OLD-CODE', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent('That setup code expired.');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'A new one is in the same file.',
    );
    expect(screen.getByTestId('setup-code')).toHaveValue('');
    expect(screen.getByTestId('setup-username')).toHaveValue('surveyor');
  });

  it('keeps the code when a precondition refusal is about another field', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockImplementation(async () =>
          jsonResponse(422, { code: 'precondition', message: 'Not yet.', field: 'password' }),
        ),
    );
    render(<SetupPage setupCodePath={CODE_PATH} onAuthenticated={vi.fn()} />);

    await fill('KEEP-ME', 'surveyor', 'a-long-passphrase');

    expect(await screen.findByTestId('setup-error')).toHaveTextContent('Not yet.');
    expect(screen.getByTestId('setup-code')).toHaveValue('KEEP-ME');
  });
});
