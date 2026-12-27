import { create } from '@bufbuild/protobuf';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { UpdateStatusSchema } from '@/gen/trellis/daemon/v1/daemon_pb';
import { resetCsrfToken } from '@/lib/auth';
import { PENDING_POLL_MS, RELEASES_URL, UpdateSettings } from './UpdateSettings';

const getUpdateStatus = vi.fn();
const checkForUpdates = vi.fn();
const setUpdateMode = vi.fn();
const requestUpdateInstall = vi.fn();
const requestUpdateRollback = vi.fn();
const getUndoneUpdateLog = vi.fn();
vi.mock('@/lib/client', () => ({
  daemonClient: {
    getUpdateStatus: (req: unknown) => getUpdateStatus(req),
    checkForUpdates: (req: unknown) => checkForUpdates(req),
    setUpdateMode: (req: unknown, opts: unknown) => setUpdateMode(req, opts),
    requestUpdateInstall: (req: unknown, opts: unknown) => requestUpdateInstall(req, opts),
    requestUpdateRollback: (req: unknown, opts: unknown) => requestUpdateRollback(req, opts),
    getUndoneUpdateLog: (req: unknown) => getUndoneUpdateLog(req),
  },
}));

const GRANT = { token: 'step-up-token', expiresAt: '2026-12-16T21:00:00Z' };
const STEP_UP = { headers: { 'X-Trellis-Step-Up': GRANT.token } };

function grantStepUp() {
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue(
      new Response(JSON.stringify(GRANT), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    ),
  );
}

const NOTES_URL = 'https://github.com/MustardSeedNetworks/trellis/releases/tag/v1.1.0';

function status(overrides: Record<string, unknown> = {}) {
  return {
    mode: 'check',
    source: 'github',
    runningVersion: '1.0.0',
    availability: undefined,
    lastAttempt: undefined,
    pendingAction: '',
    rollback: undefined,
    installSupported: true,
    runActive: false,
    ...overrides,
  };
}

const newer = {
  checkedAt: '2026-12-01T00:00:00Z',
  latestVersion: '1.1.0',
  available: true,
  notesUrl: NOTES_URL,
  error: '',
  changelog: [
    {
      version: '1.1.0',
      body: '<b>Faster</b> heatmaps.',
      publishedAt: '',
      truncated: false,
    },
  ],
  changelogError: '',
};

function renderUpdates() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <UpdateSettings />
    </QueryClientProvider>,
  );
}

async function confirmWith(password: string) {
  await userEvent.type(screen.getByTestId('updates-password'), password);
  await userEvent.click(screen.getByTestId('updates-confirm'));
}

describe('UpdateSettings', () => {
  beforeEach(() => {
    resetCsrfToken();
    for (const fn of [
      getUpdateStatus,
      checkForUpdates,
      setUpdateMode,
      requestUpdateInstall,
      requestUpdateRollback,
      getUndoneUpdateLog,
    ]) {
      fn.mockReset();
    }
  });
  afterEach(() => vi.unstubAllGlobals());

  it('shows the mode, the running version and that Trellis is up to date', async () => {
    getUpdateStatus.mockResolvedValue({
      status: status({
        availability: { ...newer, available: false, latestVersion: '1.0.0' },
      }),
    });
    renderUpdates();

    expect(await screen.findByTestId('updates-mode')).toHaveValue('check');
    expect(screen.getByTestId('settings-updates')).toHaveTextContent('1.0.0');
    expect(screen.getByTestId('updates-current')).toHaveTextContent('Trellis is up to date.');
    expect(screen.queryByTestId('updates-install')).not.toBeInTheDocument();
  });

  const down = {
    missing: { state: 'missing', name: 'trellisd-update.path', fix: '', log: '', shell: '' },
    off: {
      state: 'off',
      name: 'trellisd-update.path',
      fix: 'sudo enable-it',
      log: '',
      shell: 'posix',
    },
    failed: {
      state: 'failed',
      name: 'Trellis Update',
      fix: 'schtasks /Run',
      log: 'schtasks /Query',
      shell: 'powershell-admin',
    },
  } as const;
  const rollback = { version: '0.9.0', replacedBy: '1.0.0', at: '2026-12-01T00:00:00Z' };

  it.each([
    ['missing', /is missing \(trellisd-update\.path\)\. Install the newest Trellis package again/],
    ['off', /is switched off \(trellisd-update\.path\).*In a terminal.*sudo enable-it/],
    ['failed', /To see why:.*administrator.*schtasks \/Query.*start it again:.*schtasks \/Run/],
  ] as const)('says that the updater is %s, and what helps', async (which, text) => {
    getUpdateStatus.mockResolvedValue({
      status: status({ availability: newer, updater: down[which] }),
    });
    renderUpdates();

    expect(await screen.findByTestId('updates-updater-down')).toHaveTextContent(text);
    // It is asked anew at the next press, so nobody has to reload the page.
    expect(screen.getByTestId('updates-install')).toBeEnabled();
  });

  it.each([
    ['install', 'updates-install', requestUpdateInstall],
    ['rollback', 'updates-rollback-open', requestUpdateRollback],
  ] as const)('gives a refused %s one message, the notice', async (_, open, call) => {
    const ready = { availability: newer, rollback };
    getUpdateStatus
      .mockResolvedValueOnce({ status: status(ready) })
      .mockResolvedValue({ status: status({ ...ready, updater: down.off }) });
    call.mockRejectedValue(new Error('The updater is switched off'));
    grantStepUp();
    renderUpdates();
    await userEvent.click(await screen.findByTestId(open));
    await confirmWith('right-password');

    expect(await screen.findByTestId('updates-updater-down')).toBeVisible();
    expect(screen.queryByTestId('updates-dialog')).not.toBeInTheDocument();
    expect(screen.queryByText('The updater is switched off')).not.toBeInTheDocument();
  });

  it('does not bother anyone who has nothing to install', async () => {
    getUpdateStatus.mockResolvedValue({ status: status({ updater: down.off }) });
    renderUpdates();

    await screen.findByTestId('updates-mode');
    expect(screen.queryByTestId('updates-updater-down')).not.toBeInTheDocument();
  });

  it('changes the mode only after the password is confirmed', async () => {
    getUpdateStatus.mockResolvedValue({ status: status() });
    setUpdateMode.mockResolvedValue({ status: status({ mode: 'off' }) });
    grantStepUp();
    renderUpdates();

    await userEvent.selectOptions(await screen.findByTestId('updates-mode'), 'off');
    expect(setUpdateMode).not.toHaveBeenCalled();
    expect(screen.getByTestId('updates-dialog')).toHaveTextContent('Change updates to Off?');
    await confirmWith('right-password');

    expect(setUpdateMode).toHaveBeenCalledWith({ mode: 'off' }, STEP_UP);
    expect(await screen.findByTestId('updates-mode')).toHaveValue('off');
    expect(screen.getByTestId('updates-check')).toBeDisabled();
  });

  it('checks now and shows the newer release with its notes as text', async () => {
    getUpdateStatus.mockResolvedValue({ status: status() });
    checkForUpdates.mockResolvedValue({
      status: status({ availability: newer }),
    });
    renderUpdates();

    await userEvent.click(await screen.findByTestId('updates-check'));

    expect(await screen.findByTestId('updates-available')).toHaveTextContent(
      'Trellis 1.1.0 is available',
    );
    expect(screen.getByTestId('updates-changelog')).toHaveTextContent('<b>Faster</b> heatmaps.');
    expect(screen.getByTestId('updates-notes-link')).toHaveAttribute('href', NOTES_URL);
  });

  it('installs the newer release after a step-up and shows the waiting request', async () => {
    getUpdateStatus.mockResolvedValue({
      status: status({ availability: newer, runActive: true }),
    });
    requestUpdateInstall.mockResolvedValue({
      status: status({
        availability: newer,
        runActive: true,
        pendingAction: 'install',
      }),
    });
    grantStepUp();
    renderUpdates();

    await userEvent.click(await screen.findByTestId('updates-install'));
    expect(screen.getByTestId('updates-dialog')).toHaveTextContent('Install Trellis 1.1.0?');
    await confirmWith('right-password');

    expect(requestUpdateInstall).toHaveBeenCalledWith({}, STEP_UP);
    expect(await screen.findByTestId('updates-pending')).toHaveTextContent(
      'An install was requested. Trellis restarts when it is done. It runs when the walk in progress ends.',
    );
    expect(screen.getByTestId('updates-install')).toBeDisabled();
  });

  it('offers a download instead of Install on macOS', async () => {
    getUpdateStatus.mockResolvedValue({
      status: status({
        installSupported: false,
        availability: { ...newer, notesUrl: '' },
      }),
    });
    renderUpdates();

    expect(await screen.findByTestId('updates-download')).toHaveAttribute('href', RELEASES_URL);
    expect(screen.queryByTestId('updates-install')).not.toBeInTheDocument();
  });

  it('rolls back after a warning and a step-up', async () => {
    const rollback = {
      version: '0.9.0',
      replacedBy: '1.0.0',
      at: '2026-12-01T00:00:00Z',
    };
    getUpdateStatus.mockResolvedValue({ status: status({ rollback }) });
    requestUpdateRollback.mockResolvedValue({
      status: status({ rollback, pendingAction: 'rollback' }),
    });
    grantStepUp();
    renderUpdates();

    await userEvent.click(await screen.findByTestId('updates-rollback-open'));
    expect(screen.getByTestId('updates-dialog')).toHaveTextContent('Everything saved since then');
    await confirmWith('right-password');

    expect(requestUpdateRollback).toHaveBeenCalledWith({ version: '0.9.0' }, STEP_UP);
    expect(await screen.findByTestId('updates-pending')).toHaveTextContent(
      'A rollback is waiting to run.',
    );
  });

  it('offers no Roll back during a walk, and says that one did not run', async () => {
    getUpdateStatus.mockResolvedValue({
      status: status({
        rollback: { version: '0.9.0', replacedBy: '1.0.0', at: '2026-12-01T00:00:00Z' },
        runActive: true,
        lastAttempt: {
          at: '2026-12-02T03:10:00Z',
          outcome: 'rollback_refused',
          fromVersion: '1.0.0',
          toVersion: '',
          error: 'a run started first; ask again',
        },
      }),
    });
    renderUpdates();

    expect(await screen.findByTestId('updates-rollback-open')).toBeDisabled();
    expect(screen.getByTestId('updates-rollback-walk')).toBeVisible();
    expect(screen.getByTestId('updates-last-attempt')).toHaveTextContent(
      /the rollback did not run.*a run started first; ask again/,
    );
  });

  it('reports how the last attempt ended', async () => {
    getUpdateStatus.mockResolvedValue({
      status: status({
        lastAttempt: {
          at: '2026-12-02T03:10:00Z',
          outcome: 'rolled_back',
          fromVersion: '1.0.0',
          toVersion: '1.1.0',
          error: '',
        },
      }),
    });
    renderUpdates();

    expect(await screen.findByTestId('updates-last-attempt')).toHaveTextContent(
      'the update from 1.0.0 to 1.1.0 did not start, so Trellis went back to 1.0.0',
    );
  });

  it('says that an update was cut off, and how to finish it', async () => {
    const lastAttempt = {
      at: '2026-12-02T03:10:00Z',
      outcome: 'unsettled',
      fromVersion: '1.0.0',
      toVersion: '1.1.0',
      error: '',
    };
    getUpdateStatus.mockResolvedValue({
      status: status({ lastAttempt: { ...lastAttempt, cutShort: true } }),
    });
    const { unmount } = renderUpdates();
    const notice = await screen.findByTestId('updates-cut-short');
    expect(notice).toHaveTextContent('The update to 1.1.0 did not finish');
    expect(notice).toHaveTextContent('sudo trellisd update');
    unmount();

    getUpdateStatus.mockResolvedValue({
      status: status({ lastAttempt: { ...lastAttempt, cutShort: false } }),
    });
    renderUpdates();
    expect(await screen.findByTestId('updates-last-attempt')).toHaveTextContent(
      'an update to 1.1.0 is under way',
    );
    expect(screen.queryByTestId('updates-cut-short')).toBeNull();
  });

  it('says that an update waits and needs nothing', async () => {
    getUpdateStatus.mockResolvedValue({
      status: status({
        lastAttempt: {
          at: '2026-12-02T03:10:00Z',
          outcome: 'unsettled',
          fromVersion: '1.0.0',
          toVersion: '1.1.0',
          error: 'dpkg is running',
          waiting: true,
        },
      }),
    });
    renderUpdates();
    expect(await screen.findByTestId('updates-waiting')).toHaveTextContent(
      "The change to 1.1.0 is waiting and goes on by itself. You don't need to do anything.",
    );
    expect(screen.getByTestId('updates-last-attempt')).toHaveTextContent('dpkg is running');
    expect(screen.queryByTestId('updates-cut-short')).toBeNull();
  });

  it('shows an attempt that failed before it knew the release', async () => {
    getUpdateStatus.mockResolvedValue({
      status: create(UpdateStatusSchema, {
        mode: 'check',
        installSupported: true,
        lastAttempt: {
          at: '2026-12-02T03:10:00Z',
          outcome: 'failed',
          cause: 'failed',
          error: 'no route to host',
        },
      }),
    });
    renderUpdates();
    expect(await screen.findByTestId('updates-last-attempt')).toHaveTextContent('no route to host');
  });

  it('does not offer automatic installs on macOS', async () => {
    getUpdateStatus.mockResolvedValue({ status: status({ installSupported: false }) });
    renderUpdates();

    const select = await screen.findByTestId('updates-mode');
    const values = Array.from(select.querySelectorAll('option')).map((o) => o.value);
    expect(values).not.toContain('automatic');
    expect(values).toContain('check');
  });

  it('reads the status again while a request waits, and stops once it has run', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      getUpdateStatus
        .mockResolvedValueOnce({
          status: status({ availability: newer, pendingAction: 'install' }),
        })
        .mockResolvedValue({ status: status({ availability: newer }) });
      renderUpdates();
      expect(await screen.findByTestId('updates-pending')).toBeInTheDocument();

      await vi.advanceTimersByTimeAsync(PENDING_POLL_MS);
      await waitFor(() => expect(screen.queryByTestId('updates-pending')).not.toBeInTheDocument());
      const calls = getUpdateStatus.mock.calls.length;
      await vi.advanceTimersByTimeAsync(PENDING_POLL_MS * 2);
      expect(getUpdateStatus).toHaveBeenCalledTimes(calls);
    } finally {
      vi.useRealTimers();
    }
  });

  it('asks for a mode when the saved settings were refused', async () => {
    getUpdateStatus.mockResolvedValue({ status: status({ mode: '' }) });
    renderUpdates();

    expect(await screen.findByTestId('updates-mode')).toHaveValue('');
    expect(screen.getByTestId('updates-check')).toBeDisabled();
  });

  const undone = {
    version: '1.1.0',
    at: '2026-12-14T03:10:00Z',
    cause: 'failed',
    held: true,
    until: '',
    room: 0n,
  };
  const showUndone = (over: Record<string, unknown> = {}, overStatus = {}) => {
    getUpdateStatus.mockResolvedValue({
      status: status({
        mode: 'automatic',
        availability: newer,
        undone: { ...undone, ...over },
        ...overStatus,
      }),
    });
    renderUpdates();
  };

  it.each([
    ['start_limit', /the database is large.*Install it by hand/],
    ['start_silent', /stopped getting on while it updated its database/],
    ['cut_short', /cut off before 1\.1\.0 was running/],
    ['no_room', /1\.1\.0 changed no data/],
    ['failed', /did not start as it should/],
  ])('says why an update was undone: %s', async (cause, text) => {
    getUndoneUpdateLog.mockResolvedValue({ lines: [] });
    showUndone({ cause });
    expect(await screen.findByTestId('undone-update-cause')).toHaveTextContent(text);
  });

  it.each([
    ['lasts until a newer release', {}, 'automatic', /until a newer release is out/],
    [
      'lasts until there is room',
      { cause: 'no_room', room: 1_500_000_000n },
      'automatic',
      /again once .* has 1\.4 GB free/,
    ],
    ['has a date', { until: '2026-12-21T03:10:00Z' }, 'automatic', /alone until .*2026/],
    ['is over', { held: false }, 'automatic', /next automatic update tries 1\.1\.0 again/],
    ['does not matter in Check', {}, 'check', /does not try 1\.1\.0 again by itself/],
  ])('says what comes next when the hold %s', async (_name, over, mode, text) => {
    getUndoneUpdateLog.mockResolvedValue({ lines: [] });
    showUndone(over, { mode });
    expect(await screen.findByTestId('undone-update-next')).toHaveTextContent(text);
  });

  it('shows what the undone release logged as text, and says the failure once', async () => {
    getUndoneUpdateLog.mockResolvedValue({
      lines: ['opening the surveys', '<b>out of memory</b>'],
    });
    showUndone(
      {},
      {
        lastAttempt: {
          at: '2026-12-15T03:10:00Z',
          outcome: 'held',
          fromVersion: '1.0.0',
          toVersion: '1.1.0',
          error: '',
          cause: '',
        },
      },
    );
    const log = await screen.findByTestId('undone-update-log');
    expect(log).toHaveTextContent('opening the surveys <b>out of memory</b>');
    expect(log.querySelector('b')).toBeNull();
    expect(screen.queryByTestId('updates-last-attempt')).toBeNull();
    expect(screen.getByTestId('updates-install')).toBeEnabled();
  });

  it.each([
    [4711n, /\(process 4711\).*Stop that copy/],
    [0n, /running on this computer, so its data.*Stop that copy/],
  ])(
    'names another copy that had the data, also beside an undone update: %s',
    async (process, text) => {
      getUndoneUpdateLog.mockResolvedValue({ lines: [] });
      showUndone(
        {},
        {
          lastAttempt: {
            at: '2026-12-15T03:10:00Z',
            outcome: 'failed',
            fromVersion: '1.0.0',
            toVersion: '1.1.0',
            error: 'raw error',
            cause: 'in_use',
            process,
          },
        },
      );
      const attempt = await screen.findByTestId('updates-last-attempt');
      expect(attempt).toHaveTextContent(text);
      expect(attempt).not.toHaveTextContent('raw error');
    },
  );

  it('says why the log lines could not be loaded', async () => {
    getUndoneUpdateLog.mockRejectedValue(new Error('the file is damaged'));
    showUndone();
    expect(await screen.findByTestId('undone-update-log-error')).toBeInTheDocument();
  });

  it.each(['off', ''])(
    'says only what happened while nothing calls out (mode %j)',
    async (mode) => {
      getUndoneUpdateLog.mockResolvedValue({ lines: [] });
      showUndone({ held: false }, { mode, availability: undefined });
      expect(await screen.findByTestId('undone-update-cause')).toBeInTheDocument();
      expect(screen.queryByTestId('undone-update-next')).toBeNull();
    },
  );
});
