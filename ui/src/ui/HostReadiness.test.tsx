import type { ReadinessReport } from '@mustardseednetworks/auth-ui/readiness';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthError } from '@/lib/auth';
import { createReadiness } from '@/lib/readiness';
import { HostReadiness } from './HostReadiness';

vi.mock('@/lib/readiness', () => ({ createReadiness: vi.fn() }));

const approveItem: ReadinessReport = {
  ready: false,
  items: [
    {
      id: 'capture-adapter',
      state: 'approve',
      title: 'Capture adapter',
      detail: 'Approve wlan1 in monitor mode.',
      action: { procedure: '/trellis.daemon.v1.DaemonService/ApproveCaptureAdapter' },
    },
  ],
};
const ready: ReadinessReport = {
  ready: true,
  items: [{ id: 'capture-adapter', state: 'ready', title: 'Capture adapter' }],
};

const load = vi.fn<(signal: AbortSignal) => Promise<ReadinessReport>>();
const approve = vi.fn<() => Promise<void>>();

function renderSection() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  render(
    <QueryClientProvider client={client}>
      <HostReadiness />
    </QueryClientProvider>,
  );
  return invalidate;
}

beforeEach(() => {
  load.mockReset();
  approve.mockReset();
  vi.mocked(createReadiness).mockReturnValue({ load, approve });
});

describe('HostReadiness', () => {
  it('shows the open items with the Settings wording', async () => {
    load.mockResolvedValue(approveItem);
    renderSection();

    const row = await screen.findByTestId('settings-readiness-item');
    expect(row).toHaveAttribute('data-state', 'approve');
    expect(screen.getByText('Approve wlan1 in monitor mode.')).toBeInTheDocument();
    expect(screen.getByText('Some items still need attention.')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Host readiness' })).toBeInTheDocument();
  });

  it('approves through the shared readiness, then reloads what the approval changed', async () => {
    load.mockResolvedValueOnce(approveItem).mockResolvedValueOnce(ready);
    approve.mockResolvedValue();
    const invalidate = renderSection();

    fireEvent.click(await screen.findByTestId('settings-readiness-approve'));
    fireEvent.change(screen.getByTestId('settings-readiness-password'), {
      target: { value: 'pw' },
    });
    fireEvent.click(screen.getByTestId('settings-readiness-approve-submit'));

    expect(await screen.findByText('This computer is ready to survey.')).toBeInTheDocument();
    expect(approve).toHaveBeenCalledWith(
      { procedure: '/trellis.daemon.v1.DaemonService/ApproveCaptureAdapter' },
      'pw',
      expect.any(AbortSignal),
    );
    for (const queryKey of [['capture-adapters'], ['daemon-config'], ['capture-capability']]) {
      expect(invalidate).toHaveBeenCalledWith({ queryKey });
    }
  });

  it('reloads nothing when the approval is refused', async () => {
    load.mockResolvedValue(approveItem);
    approve.mockRejectedValue(new AuthError({ code: 'precondition', message: 'Adapter changed.' }));
    const invalidate = renderSection();

    fireEvent.click(await screen.findByTestId('settings-readiness-approve'));
    fireEvent.change(screen.getByTestId('settings-readiness-password'), {
      target: { value: 'pw' },
    });
    fireEvent.click(screen.getByTestId('settings-readiness-approve-submit'));

    expect(await screen.findByTestId('settings-readiness-error')).toHaveTextContent(
      'Adapter changed.',
    );
    expect(invalidate).not.toHaveBeenCalled();
  });
});
