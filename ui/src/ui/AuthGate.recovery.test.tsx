import { RECOVERY_POLL_MS } from '@mustardseednetworks/auth-ui/signin';
import { act, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthGate } from './AuthGate';

function session(body: object): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });
}

const ANONYMOUS = { claimed: true, authenticated: false };

describe('AuthGate recovery', () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  // The form keeps asking, so an answer that repeats must not start it anew.
  it('says why a recovery request made no token, without asking in a loop', async () => {
    const send = vi.fn(async (url: string) =>
      url === '/api/v1/recovery/status'
        ? new Response(
            JSON.stringify({
              code: 'unavailable',
              message: 'English.',
              hint: 'English.',
              text: { code: 'recovery_file_untrusted' },
            }),
            { status: 503, headers: { 'Content-Type': 'application/json' } },
          )
        : session(ANONYMOUS),
    );
    vi.stubGlobal('fetch', send);
    vi.useFakeTimers();
    render(<AuthGate>app</AuthGate>);
    await act(() => vi.advanceTimersByTimeAsync(0));
    fireEvent.click(screen.getByTestId('login-forgot'));
    await act(() => vi.advanceTimersByTimeAsync(0));
    expect(screen.getByTestId('recovery-poll-error')).toHaveTextContent(
      'delete the recovery file and create it again',
    );
    const asked = () => send.mock.calls.filter(([url]) => url === '/api/v1/recovery/status').length;
    // The first answer brings the sentence in, which starts the form's reading once more.
    expect(asked()).toBe(2);
    await act(() => vi.advanceTimersByTimeAsync(RECOVERY_POLL_MS - 1));
    expect(asked()).toBe(2);
    await act(() => vi.advanceTimersByTimeAsync(1));
    expect(asked()).toBe(3);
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
});
