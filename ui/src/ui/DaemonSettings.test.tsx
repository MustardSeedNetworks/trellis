import { Code } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { connectFailure } from '@/test/connectFailure';
import { DaemonSettings } from './DaemonSettings';

const getConfig = vi.fn();

vi.mock('@/lib/readiness', () => ({
  createReadiness: () => ({
    load: () => Promise.resolve({ ready: true, items: [] }),
    approve: () => Promise.resolve(),
  }),
}));

vi.mock('@/lib/client', () => ({
  daemonClient: {
    getConfig: (req: unknown) => getConfig(req),
    listCaptureAdapters: () => Promise.resolve({ adapters: [] }),
  },
}));

function renderTab() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <DaemonSettings />
    </QueryClientProvider>,
  );
}

const config = {
  listenAddr: '0.0.0.0:8446',
  dataDir: '/srv/trellis',
  captureMode: 'monitor',
  logFile: '/var/log/trellis.log',
};

beforeEach(() => getConfig.mockReset());

describe('DaemonSettings', () => {
  it('shows the daemon configuration it was sent', async () => {
    getConfig.mockResolvedValue(config);
    renderTab();

    expect(await screen.findByText('0.0.0.0:8446')).toBeInTheDocument();
    expect(screen.getByText('/srv/trellis')).toBeInTheDocument();
    expect(screen.getByText('Monitor mode')).toBeInTheDocument();
    expect(screen.getByText('/var/log/trellis.log')).toBeInTheDocument();
  });

  it('says standard output when the daemon logs to no file', async () => {
    getConfig.mockResolvedValue({
      ...config,
      captureMode: 'scan',
      logFile: '',
    });
    renderTab();

    expect(await screen.findByText('Standard output')).toBeInTheDocument();
    expect(screen.getByText('OS scan')).toBeInTheDocument();
  });

  it('says so when the daemon does not answer rather than showing nothing', async () => {
    getConfig.mockRejectedValueOnce(
      connectFailure('the config store is offline', Code.Unavailable, {
        code: 'unavailable',
        hint: 'Restart trellisd.',
        requestId: 'req-config',
      }),
    );
    renderTab();

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Daemon settings are not arriving: the config store is offline',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Restart trellisd.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-config');
    expect(screen.getByTestId('action-error-retry')).toBeInTheDocument();
  });
});
