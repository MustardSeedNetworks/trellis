import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { resetCsrfToken } from '@/lib/auth';
import { RestartTrellis } from './RestartTrellis';

const restartDaemon = vi.fn();
vi.mock('@/lib/client', () => ({
  daemonClient: { restartDaemon: (req: unknown, opts: unknown) => restartDaemon(req, opts) },
}));

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const GRANT = { token: 'step-up-token', expiresAt: '2026-12-14T21:00:00Z' };

async function openAndConfirm(password: string) {
  await userEvent.click(screen.getByTestId('restart-trellis-open'));
  await userEvent.type(screen.getByTestId('restart-trellis-password'), password);
  await userEvent.click(screen.getByTestId('restart-trellis-confirm'));
}

describe('RestartTrellis', () => {
  beforeEach(() => {
    resetCsrfToken();
    restartDaemon.mockReset();
  });
  afterEach(() => vi.unstubAllGlobals());

  it('warns that everyone is signed out before it asks for the password', async () => {
    render(<RestartTrellis onRestarted={vi.fn()} />);
    await userEvent.click(screen.getByTestId('restart-trellis-open'));
    expect(screen.getByTestId('restart-trellis-dialog')).toHaveTextContent(/signs everyone out/);
    expect(screen.getByTestId('restart-trellis-confirm')).toBeDisabled();
  });

  it('steps up, restarts with the token and waits for the new run', async () => {
    let version = 0;
    const send = vi.fn((url: string) => {
      if (url === '/auth/step-up') return Promise.resolve(json(200, GRANT));
      version += 1;
      // The first probes still see the old run, or nothing at all.
      if (version === 1) return Promise.reject(new TypeError('connection refused'));
      return Promise.resolve(json(200, { startedAt: version < 3 ? 'old' : 'new' }));
    });
    vi.stubGlobal('fetch', send);
    restartDaemon.mockResolvedValue({ startedAt: 'old' });
    const onRestarted = vi.fn();
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      render(<RestartTrellis onRestarted={onRestarted} />);
      await openAndConfirm('right-password');
      await vi.waitFor(() => expect(onRestarted).toHaveBeenCalledTimes(1), { timeout: 10_000 });
    } finally {
      vi.useRealTimers();
    }

    expect(send.mock.calls[0]?.[0]).toBe('/auth/step-up');
    expect(restartDaemon).toHaveBeenCalledWith(
      {},
      { headers: { 'X-Trellis-Step-Up': GRANT.token } },
    );
  });

  // A wrong password keeps the operator signed in and the daemon untouched.
  it('shows a refused password and never restarts', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        json(403, {
          code: 'permission_denied',
          message: 'That password is not correct.',
          hint: 'Re-enter your password.',
          field: 'password',
          requestId: 'req-step',
        }),
      ),
    );
    const onRestarted = vi.fn();
    render(<RestartTrellis onRestarted={onRestarted} />);
    await openAndConfirm('wrong');

    expect(await screen.findByTestId('restart-trellis-error')).toHaveTextContent(
      'That password is not correct.',
    );
    expect(screen.getByTestId('restart-trellis-password')).toHaveValue('');
    expect(restartDaemon).not.toHaveBeenCalled();
    expect(onRestarted).not.toHaveBeenCalled();
  });
});
