/**
 * Health leads with a verdict on the daemon, so what matters is that the
 * verdict follows the report: ready reads ok, a failed check reads critical and
 * names its error, and a report that could not be read is unknown rather than
 * a reassuring ok.
 */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { HealthSettings } from './HealthSettings';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const ready = {
  status: 'ready',
  version: '0.42.0',
  commit: '3058d2a0f1e2d3c4b5a6',
  product: 'trellis',
  uptime: 93_784,
  startedAt: '2026-12-20T10:00:00Z',
  platform: { os: 'linux', arch: 'amd64', goVersion: 'go1.26.0' },
  checks: { surveyStore: { status: 'ok' }, operatorAccount: { status: 'ok' } },
};

const notReady = {
  ...ready,
  status: 'not_ready',
  checks: {
    surveyStore: { status: 'ok' },
    operatorAccount: {
      status: 'error',
      error: 'no operator account has been set up',
    },
  },
};

function renderPage() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  function wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  }
  return render(<HealthSettings />, { wrapper });
}

async function rollupState(): Promise<string | null> {
  const rollup = screen.getByTestId('health-rollup');
  await waitFor(() => expect(rollup).not.toHaveAttribute('data-state', 'unknown'));
  return rollup.getAttribute('data-state');
}

function check(name: string): HTMLElement {
  const row = screen
    .getAllByTestId('health-check')
    .find((element) => element.getAttribute('data-check') === name);
  if (!row) {
    throw new Error(`no ${name} check`);
  }
  return row;
}

describe('HealthSettings', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('reads ok for a ready daemon and shows its build', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, ready)));
    renderPage();

    expect(await rollupState()).toBe('ok');
    expect(screen.getByTestId('health-rollup')).toHaveTextContent('Trellis is ready.');
    const daemon = screen.getByTestId('health-daemon');
    expect(daemon).toHaveTextContent('0.42.0');
    expect(daemon).toHaveTextContent('3058d2a');
    expect(daemon).not.toHaveTextContent('3058d2a0f');
    expect(daemon).toHaveTextContent('1 d 2 h');
    expect(daemon).toHaveTextContent('linux/amd64');
    expect(daemon).toHaveTextContent('go1.26.0');
    expect(check('surveyStore')).toHaveAttribute('data-status', 'ok');
    expect(check('operatorAccount')).toHaveAttribute('data-status', 'ok');
    expect(screen.getByTestId('health-support-bundle')).toHaveTextContent(
      'trellisd support-bundle',
    );
  });

  it('reads critical when a check fails, and names the error', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, notReady)));
    renderPage();

    expect(await rollupState()).toBe('crit');
    expect(check('surveyStore')).toHaveAttribute('data-status', 'ok');
    const failed = check('operatorAccount');
    expect(failed).toHaveAttribute('data-status', 'error');
    expect(within(failed).getByText(/no operator account has been set up/)).toBeInTheDocument();
    expect(within(failed).getByText('Operator account')).toBeInTheDocument();
  });

  it('reads unknown, not ok, when the report cannot be read', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));
    renderPage();

    const rollup = screen.getByTestId('health-rollup');
    await waitFor(() => expect(rollup).toHaveTextContent("Could not read this daemon's health."));
    expect(rollup).toHaveAttribute('data-state', 'unknown');
    expect(screen.queryByTestId('health-check')).not.toBeInTheDocument();
  });

  it('drops the last report when a refresh fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce(jsonResponse(200, ready))
        .mockRejectedValueOnce(new TypeError('Failed to fetch')),
    );
    renderPage();

    expect(await rollupState()).toBe('ok');
    const refresh = screen.getByTestId('health-refresh');
    await waitFor(() => expect(refresh).not.toBeDisabled());
    fireEvent.click(refresh);

    await waitFor(() =>
      expect(screen.getByTestId('health-rollup')).toHaveAttribute('data-state', 'unknown'),
    );
    expect(screen.queryByTestId('health-check')).not.toBeInTheDocument();
    expect(screen.getByTestId('health-daemon')).not.toHaveTextContent('0.42.0');
  });

  it('reads the report again on Refresh', async () => {
    const send = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse(200, notReady))
      .mockResolvedValueOnce(jsonResponse(200, ready));
    vi.stubGlobal('fetch', send);
    renderPage();

    expect(await rollupState()).toBe('crit');
    const refresh = screen.getByTestId('health-refresh');
    await waitFor(() => expect(refresh).not.toBeDisabled());
    fireEvent.click(refresh);

    await waitFor(() =>
      expect(screen.getByTestId('health-rollup')).toHaveAttribute('data-state', 'ok'),
    );
    expect(send).toHaveBeenCalledTimes(2);
  });
});
