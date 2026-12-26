import { Code } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import { resetCsrfToken } from '@/lib/auth';
import { connectFailure } from '@/test/connectFailure';
import { CaptureAdapters } from './CaptureAdapters';

const listCaptureAdapters = vi.fn();
const selectCaptureAdapter = vi.fn();
const approveCaptureAdapter = vi.fn();
const withdrawCaptureAdapterApproval = vi.fn();
vi.mock('@/lib/client', () => ({
  daemonClient: {
    listCaptureAdapters: (req: unknown) => listCaptureAdapters(req),
    selectCaptureAdapter: (req: unknown) => selectCaptureAdapter(req),
    approveCaptureAdapter: (req: unknown, opts: unknown) => approveCaptureAdapter(req, opts),
    withdrawCaptureAdapterApproval: (req: unknown, opts: unknown) =>
      withdrawCaptureAdapterApproval(req, opts),
  },
}));

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const GRANT = { token: 'step-up-token', expiresAt: '2026-12-16T21:00:00Z' };

function mode(name: string, selected: boolean, needsApproval: boolean, approved = false) {
  return { mode: name, approved, needsApproval, selected };
}

const before = {
  adapters: [
    {
      name: 'wlan0',
      label: 'wlan0',
      autoDetected: true,
      unsupportedReason: '',
      modes: [mode('scan', true, false), mode('monitor', false, true)],
    },
    {
      name: 'wlan1',
      label: 'wlan1',
      autoDetected: false,
      unsupportedReason: '',
      modes: [mode('scan', false, true), mode('monitor', false, true)],
    },
    {
      name: 'en1',
      label: 'en1',
      autoDetected: false,
      unsupportedReason: 'adapter_not_default',
      modes: [],
    },
  ],
};

const after = {
  adapters: [
    { ...before.adapters[0], modes: [mode('scan', false, false), mode('monitor', false, true)] },
    { ...before.adapters[1], modes: [mode('scan', true, false), mode('monitor', false, true)] },
    before.adapters[2],
  ],
  captureMode: 'scan',
};

function renderPicker() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <CaptureAdapters />
    </QueryClientProvider>,
  );
}

async function choose(testId: string, password: string) {
  await userEvent.click(await screen.findByTestId(testId));
  await userEvent.type(screen.getByTestId('capture-adapter-password'), password);
  await userEvent.click(screen.getByTestId('capture-adapter-confirm'));
}

describe('CaptureAdapters', () => {
  beforeEach(() => {
    resetCsrfToken();
    listCaptureAdapters.mockReset().mockResolvedValue(before);
    selectCaptureAdapter.mockReset();
    approveCaptureAdapter.mockReset();
    withdrawCaptureAdapterApproval.mockReset();
  });
  afterEach(() => vi.unstubAllGlobals());

  it('lists every adapter, marks the one in use and what needs approval', async () => {
    renderPicker();
    expect(await screen.findByTestId('capture-adapter-wlan0-scan-selected')).toHaveTextContent(
      'In use: OS scan',
    );
    expect(screen.getByTestId('capture-adapter-wlan1-scan')).toHaveTextContent(
      'Use for OS scan (needs approval)',
    );
    expect(screen.getByTestId('capture-adapter-en1')).toHaveTextContent(
      'macOS scans with the default Wi-Fi adapter only',
    );
    expect(screen.queryByTestId('capture-adapter-wlan1-withdraw')).not.toBeInTheDocument();
  });

  it('says in Spanish why an adapter cannot be chosen', async () => {
    await i18n.changeLanguage('es');
    try {
      renderPicker();
      expect(await screen.findByTestId('capture-adapter-en1')).toHaveTextContent(
        'Trellis no puede hacer estudios con en1: macOS solo escanea con el adaptador Wi-Fi predeterminado.',
      );
    } finally {
      await i18n.changeLanguage('en');
    }
  });

  it('asks to allow an unapproved adapter, steps up and approves it', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, GRANT)));
    approveCaptureAdapter.mockResolvedValue(after);
    renderPicker();

    await userEvent.click(await screen.findByTestId('capture-adapter-wlan1-scan'));
    expect(screen.getByTestId('capture-adapter-dialog')).toHaveTextContent(
      'Allow Trellis to survey with wlan1?',
    );
    await userEvent.type(screen.getByTestId('capture-adapter-password'), 'right-password');
    await userEvent.click(screen.getByTestId('capture-adapter-confirm'));

    expect(await screen.findByTestId('capture-adapter-wlan1-scan-selected')).toBeInTheDocument();
    expect(approveCaptureAdapter).toHaveBeenCalledWith(
      { name: 'wlan1', mode: 'scan' },
      { headers: { 'X-Trellis-Step-Up': GRANT.token } },
    );
    expect(selectCaptureAdapter).not.toHaveBeenCalled();
    expect(screen.queryByTestId('capture-adapter-dialog')).not.toBeInTheDocument();
  });

  it('switches to an adapter that needs no approval without asking for the password', async () => {
    const send = vi.fn();
    vi.stubGlobal('fetch', send);
    listCaptureAdapters.mockResolvedValue(after);
    selectCaptureAdapter.mockResolvedValue(before);
    renderPicker();

    await userEvent.click(await screen.findByTestId('capture-adapter-wlan0-scan'));

    expect(await screen.findByTestId('capture-adapter-wlan0-scan-selected')).toBeInTheDocument();
    expect(selectCaptureAdapter).toHaveBeenCalledWith({ name: 'wlan0', mode: 'scan' });
    expect(screen.queryByTestId('capture-adapter-dialog')).not.toBeInTheDocument();
    expect(send).not.toHaveBeenCalled();
    expect(approveCaptureAdapter).not.toHaveBeenCalled();
  });

  it('warns that monitor mode takes the adapter off its network', async () => {
    renderPicker();
    await userEvent.click(await screen.findByTestId('capture-adapter-wlan0-monitor'));
    expect(screen.getByTestId('capture-adapter-dialog')).toHaveTextContent(
      /takes wlan0 off its network/,
    );
  });

  it('keeps the dialog and the adapter unapproved on a wrong password', async () => {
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
    renderPicker();
    await choose('capture-adapter-wlan1-scan', 'wrong');

    expect(await screen.findByTestId('capture-adapter-error')).toHaveTextContent(
      'That password is not correct.',
    );
    expect(screen.getByTestId('capture-adapter-password')).toHaveValue('');
    expect(approveCaptureAdapter).not.toHaveBeenCalled();
  });

  it('shows a refusal with the step that fixes it', async () => {
    const remedy =
      "The trellisd service's unit grants these. Use Trellis from the trellisd service rather than a trellisd started by hand, then choose the adapter again.";
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, GRANT)));
    approveCaptureAdapter.mockRejectedValue(
      connectFailure(
        'Trellis does not have the Linux capabilities monitor mode needs (CAP_NET_RAW).',
        Code.PermissionDenied,
        {
          code: 'permission_denied',
          hint: remedy,
          requestId: 'req-select',
        },
      ),
    );
    renderPicker();
    await choose('capture-adapter-wlan1-monitor', 'right-password');

    expect(await screen.findByTestId('capture-adapter-error')).toHaveTextContent(
      'needs (CAP_NET_RAW)',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(remedy);
    expect(screen.getByTestId('capture-adapter-dialog')).toBeInTheDocument();
  });

  describe('withdrawing an approval', () => {
    // wlan1 is approved for monitor mode, which covers scan, and in use.
    const approved = {
      adapters: [
        {
          ...before.adapters[0],
          modes: [mode('scan', false, false), mode('monitor', false, true)],
        },
        {
          ...before.adapters[1],
          modes: [mode('scan', false, false, true), mode('monitor', true, false, true)],
        },
        before.adapters[2],
      ],
    };

    it('offers it once per approved adapter and nowhere else', async () => {
      listCaptureAdapters.mockResolvedValue(approved);
      renderPicker();
      expect(await screen.findByTestId('capture-adapter-wlan1-withdraw')).toHaveTextContent(
        'Withdraw approval',
      );
      expect(screen.getAllByRole('button', { name: 'Withdraw approval' })).toHaveLength(1);
    });

    it('steps up, withdraws and shows the list the daemon answers with', async () => {
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(200, GRANT)));
      listCaptureAdapters.mockResolvedValue(approved);
      withdrawCaptureAdapterApproval.mockResolvedValue({ ...before, captureMode: 'scan' });
      renderPicker();

      await userEvent.click(await screen.findByTestId('capture-adapter-wlan1-withdraw'));
      const dialog = screen.getByTestId('capture-adapter-dialog');
      expect(dialog).toHaveTextContent('Withdraw the approval of wlan1?');
      expect(dialog).not.toHaveTextContent(/takes wlan1 off its network/);
      expect(screen.getByTestId('capture-adapter-confirm')).toHaveTextContent('Withdraw');
      await userEvent.type(screen.getByTestId('capture-adapter-password'), 'right-password');
      await userEvent.click(screen.getByTestId('capture-adapter-confirm'));

      expect(await screen.findByTestId('capture-adapter-wlan0-scan-selected')).toBeInTheDocument();
      expect(withdrawCaptureAdapterApproval).toHaveBeenCalledWith(
        { name: 'wlan1' },
        { headers: { 'X-Trellis-Step-Up': GRANT.token } },
      );
      expect(approveCaptureAdapter).not.toHaveBeenCalled();
      expect(screen.queryByTestId('capture-adapter-wlan1-withdraw')).not.toBeInTheDocument();
      expect(screen.queryByTestId('capture-adapter-dialog')).not.toBeInTheDocument();
    });

    it('withdraws nothing on a wrong password', async () => {
      vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue(
          json(403, {
            code: 'permission_denied',
            message: 'That password is not correct.',
            requestId: 'req-step',
          }),
        ),
      );
      listCaptureAdapters.mockResolvedValue(approved);
      renderPicker();
      await choose('capture-adapter-wlan1-withdraw', 'wrong');

      expect(await screen.findByTestId('capture-adapter-error')).toHaveTextContent(
        'That password is not correct.',
      );
      expect(withdrawCaptureAdapterApproval).not.toHaveBeenCalled();
      expect(screen.getByTestId('capture-adapter-wlan1-withdraw')).toBeInTheDocument();
    });
  });
});
