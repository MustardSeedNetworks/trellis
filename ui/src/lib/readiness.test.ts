import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthError } from './auth';
import { fetchReadiness } from './readiness';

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
