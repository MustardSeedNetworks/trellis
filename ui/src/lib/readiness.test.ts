import { create } from '@bufbuild/protobuf';
import { isStepUpPasswordWrong } from '@mustardseednetworks/auth-ui/stepup';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  ApproveCaptureAdapterResponseSchema,
  ListCaptureAdaptersResponseSchema,
} from '@/gen/trellis/daemon/v1/daemon_pb';
import { daemonClient } from '@/lib/client';
import { approveCaptureAdapter, stepUp } from '@/lib/hostAction';
import { AuthError } from './auth';
import { APPROVE_ADAPTER_PROCEDURE, createReadiness, fetchReadiness } from './readiness';

vi.mock('@/lib/client', () => ({ daemonClient: { listCaptureAdapters: vi.fn() } }));
vi.mock('@/lib/hostAction', () => ({ stepUp: vi.fn(), approveCaptureAdapter: vi.fn() }));

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const report = {
  ready: false,
  items: [
    {
      id: 'capture',
      state: 'ready',
      title: 'Wi-Fi capture',
      detail: 'This host can take Wi-Fi readings.',
    },
    {
      id: 'iperf3',
      state: 'missing',
      title: 'iperf3 for throughput tests',
      action: { installer: 'sudo apt install iperf3' },
    },
  ],
};

const unauthenticated = { code: 'unauthenticated', message: 'Your session has ended.' };

describe('fetchReadiness', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('reads the host readiness report', async () => {
    const send = vi.fn().mockResolvedValue(jsonResponse(200, report));
    vi.stubGlobal('fetch', send);
    await expect(fetchReadiness()).resolves.toEqual(report);
    expect(send.mock.calls[0]?.[0]).toBe('/api/v1/readiness');
  });

  it('refuses a report that breaks the readiness contract', async () => {
    const broken = { ready: true, items: [{ id: 'capture', state: 'approve', title: 'x' }] };
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, broken)));
    await expect(fetchReadiness()).rejects.toBeInstanceOf(AuthError);
  });

  it('renews an expired session once and reads again', async () => {
    const calls: string[] = [];
    let renewed = false;
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        calls.push(url);
        if (url === '/api/v1/auth/refresh') {
          renewed = true;
          return jsonResponse(200, { csrfToken: 'fresh' });
        }
        return renewed ? jsonResponse(200, report) : jsonResponse(401, unauthenticated);
      }),
    );
    await expect(fetchReadiness()).resolves.toEqual(report);
    expect(calls).toEqual(['/api/v1/readiness', '/api/v1/auth/refresh', '/api/v1/readiness']);
  });

  it('reports the refusal when the session cannot be renewed', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => jsonResponse(401, unauthenticated)),
    );
    await expect(fetchReadiness()).rejects.toMatchObject({ code: 'unauthenticated', status: 401 });
  });
});

describe('createReadiness', () => {
  const signal = new AbortController().signal;
  const target = { procedure: APPROVE_ADAPTER_PROCEDURE };
  const withAdapter = {
    ready: false,
    items: [
      {
        id: 'capture-adapter',
        state: 'approve',
        title: 'Wi-Fi adapter approval',
        detail: 'Approve wlan1 in monitor mode.',
        action: { procedure: APPROVE_ADAPTER_PROCEDURE },
      },
    ],
  };
  const list = vi.mocked(daemonClient.listCaptureAdapters);
  const pendingIs = (name: string, mode: string) =>
    list.mockResolvedValue(
      create(ListCaptureAdaptersResponseSchema, { pendingApproval: { name, label: name, mode } }),
    );

  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, withAdapter)));
    vi.mocked(stepUp).mockResolvedValue('grant');
    vi.mocked(approveCaptureAdapter).mockResolvedValue(create(ApproveCaptureAdapterResponseSchema));
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it('names the procedure trellisd reports', () => {
    expect(APPROVE_ADAPTER_PROCEDURE).toBe(
      '/trellis.daemon.v1.DaemonService/ApproveCaptureAdapter',
    );
  });

  // The wizard approves through the same step-up and RPC as Settings.
  it('approves the adapter it showed with the password, as Settings does', async () => {
    pendingIs('wlan1', 'monitor');
    const readiness = createReadiness();
    await readiness.load(signal);
    await readiness.approve(target, 'the password', signal);
    expect(stepUp).toHaveBeenCalledWith('the password');
    expect(approveCaptureAdapter).toHaveBeenCalledWith('grant', 'wlan1', 'monitor');
  });

  it('refuses when the adapter waiting for approval changed, before asking for a grant', async () => {
    pendingIs('wlan1', 'monitor');
    const readiness = createReadiness();
    await readiness.load(signal);
    pendingIs('wlan2', 'scan');
    await expect(readiness.approve(target, 'the password', signal)).rejects.toMatchObject({
      code: 'precondition',
    });
    expect(stepUp).not.toHaveBeenCalled();
    expect(approveCaptureAdapter).not.toHaveBeenCalled();
  });

  it('refuses a target trellisd never reports', async () => {
    const readiness = createReadiness();
    await expect(
      readiness.approve({ route: '/api/v1/anything' }, 'the password', signal),
    ).rejects.toBeInstanceOf(AuthError);
    expect(stepUp).not.toHaveBeenCalled();
  });

  it('passes a wrong password through for the form to show on its field', async () => {
    pendingIs('wlan1', 'monitor');
    vi.mocked(stepUp).mockRejectedValue(
      new AuthError({
        code: 'permission_denied',
        message: 'That password is not right.',
        field: 'password',
        status: 403,
      }),
    );
    const readiness = createReadiness();
    await readiness.load(signal);
    const error: unknown = await readiness.approve(target, 'wrong', signal).catch((e) => e);
    expect(error instanceof AuthError && isStepUpPasswordWrong(error)).toBe(true);
    expect(approveCaptureAdapter).not.toHaveBeenCalled();
  });

  it('reads no adapter list when nothing waits on approval', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, report)));
    await createReadiness().load(signal);
    expect(list).not.toHaveBeenCalled();
  });
});
