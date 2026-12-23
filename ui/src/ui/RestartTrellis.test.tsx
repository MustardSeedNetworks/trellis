import { Code, ConnectError } from '@connectrpc/connect';
import { act, render, screen } from '@testing-library/react';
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

  // The version probes see the run before the restart, then nothing at all,
  // then the run it started.
  function daemonAcrossARestart() {
    let probes = 0;
    return vi.fn((url: string) => {
      if (url === '/api/v1/auth/step-up') return Promise.resolve(json(200, GRANT));
      probes += 1;
      if (probes === 2) return Promise.reject(new TypeError('connection refused'));
      return Promise.resolve(json(200, { startedAt: probes < 4 ? 'old' : 'new' }));
    });
  }

  async function confirmAndWait(onRestarted: () => void) {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      render(<RestartTrellis onRestarted={onRestarted} />);
      await openAndConfirm('right-password');
      await act(() => vi.advanceTimersByTimeAsync(10_000));
      expect(onRestarted).toHaveBeenCalledTimes(1);
    } finally {
      vi.useRealTimers();
    }
  }

  it('steps up, restarts with the token and waits for the new run', async () => {
    const send = daemonAcrossARestart();
    vi.stubGlobal('fetch', send);
    restartDaemon.mockResolvedValue({ startedAt: 'old' });
    const onRestarted = vi.fn();
    await confirmAndWait(onRestarted);

    expect(send.mock.calls[0]?.[0]).toBe('/api/v1/auth/step-up');
    expect(restartDaemon).toHaveBeenCalledWith(
      {},
      expect.objectContaining({ headers: { 'X-Trellis-Step-Up': GRANT.token } }),
    );
  });

  // The restart closes the connection its answer rides on; WebKit then
  // rejects the call with "Load failed" though the daemon is restarting.
  it('waits for the new run when the restart answer is lost', async () => {
    vi.stubGlobal('fetch', daemonAcrossARestart());
    restartDaemon.mockRejectedValue(
      new ConnectError(
        'Load failed',
        Code.Unknown,
        undefined,
        undefined,
        new TypeError('Load failed'),
      ),
    );
    const onRestarted = vi.fn();
    await confirmAndWait(onRestarted);
  });

  it('shows a restart the daemon refused', async () => {
    vi.stubGlobal('fetch', daemonAcrossARestart());
    restartDaemon.mockRejectedValue(
      new ConnectError('Trellis cannot restart itself.', Code.Unavailable),
    );
    const onRestarted = vi.fn();
    render(<RestartTrellis onRestarted={onRestarted} />);
    await openAndConfirm('right-password');

    expect(await screen.findByTestId('restart-trellis-error')).toBeVisible();
    expect(onRestarted).not.toHaveBeenCalled();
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
