/**
 * The commands have to be right for the computer Trellis runs on, which a
 * remote browser cannot tell from itself: they follow the daemon's own report.
 */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BackupSettings } from './BackupSettings';

function stubHealth(status: number, os: string) {
  const body = {
    status: 'ready',
    version: '0.42.0',
    commit: '3058d2a0f1e2d3c4b5a6',
    product: 'trellis',
    uptime: 60,
    startedAt: '2026-12-20T10:00:00Z',
    platform: { os, arch: 'arm64', goVersion: 'go1.27.0' },
    checks: {},
  };
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(JSON.stringify(body), { status })),
  );
}

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <BackupSettings />
    </QueryClientProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('BackupSettings', () => {
  it.each([
    ['linux', 'sudo systemctl stop trellisd', 'sudo trellisd', 'sudo systemctl start trellisd'],
    ['windows', 'trellisd service stop', 'trellisd', 'trellisd service start'],
    [
      'darwin',
      'pkill -x trellisd',
      '/Applications/Trellis.app/Contents/MacOS/trellisd',
      'open -a Trellis',
    ],
  ])('stops, runs and starts Trellis on %s', async (os, stop, binary, start) => {
    stubHealth(200, os);
    renderPage();

    const create = await screen.findByTestId('backup-create');
    expect(create.querySelector('pre')?.textContent).toBe(`${stop}\n${binary} backup\n${start}`);
    expect(screen.getByTestId('backup-restore').querySelector('pre')?.textContent).toBe(
      `${stop}\n${binary} restore ARCHIVE\n${start}`,
    );
  });

  it('shows no commands when the daemon did not say what it runs on', async () => {
    stubHealth(500, 'linux');
    renderPage();

    expect(await screen.findByTestId('backup-unreadable')).toBeInTheDocument();
    expect(screen.queryByTestId('backup-create')).not.toBeInTheDocument();
  });
});
