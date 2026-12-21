import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fetchSession, loginTotp, resetCsrfToken } from './auth';
import { STEP_UP_HEADER } from './hostAction';
import {
  beginPasskey,
  beginPasskeySignIn,
  completePasskeyRecovery,
  finishPasskey,
  finishPasskeyRecovery,
  listPasskeys,
  passkeyAvailability,
  removePasskey,
  renamePasskey,
} from './passkeys';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const PASSWORD = 'the operator passphrase';
const ORIGIN = 'https://localhost:8446';

/** A daemon that grants a step-up and answers each passkey route. */
function daemon() {
  return vi.fn(async (url: string, _init?: RequestInit) => {
    switch (url) {
      case '/api/v1/auth/step-up':
        return jsonResponse(200, { token: 'step-1', expiresAt: '2026-12-21T12:05:00Z' });
      case '/api/v1/auth/passkeys/begin':
      case '/api/v1/auth/login/passkey/begin':
        return jsonResponse(200, { challenge: 'Y2hhbGxlbmdl', rpId: 'localhost' });
      case '/api/v1/auth/passkeys':
        return jsonResponse(200, [
          { id: 'pk-1', name: 'Laptop', createdAt: '2026-12-21T12:00:00Z' },
        ]);
      case '/api/v1/recovery/passkey/finish':
        return jsonResponse(200, { grant: 'g-1', expiresAt: '2026-12-21T12:05:00Z' });
      default:
        return new Response(null, { status: 204 });
    }
  });
}

function call(send: ReturnType<typeof daemon>, url: string): RequestInit {
  const found = send.mock.calls.find(([u]) => u === url);
  if (!found) throw new Error(`no request to ${url}`);
  return found[1] ?? {};
}

async function probeWith(passkeyOrigin: string | undefined): Promise<void> {
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue(jsonResponse(200, { claimed: true, passkeyOrigin })),
  );
  await fetchSession();
}

describe('passkeyAvailability', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('is here on the origin the daemon names', async () => {
    await probeWith(ORIGIN);
    expect(passkeyAvailability(ORIGIN)).toEqual({ state: 'here' });
  });

  it('names the passkey origin to a page opened elsewhere', async () => {
    await probeWith(ORIGIN);
    expect(passkeyAvailability('https://127.0.0.1:8446')).toEqual({
      state: 'elsewhere',
      origin: ORIGIN,
    });
  });

  it('is off when the daemon names no origin', async () => {
    await probeWith(undefined);
    expect(passkeyAvailability(ORIGIN)).toEqual({ state: 'off' });
  });
});

describe('passkey management', () => {
  beforeEach(async () => {
    resetCsrfToken();
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, { csrfToken: 'tok-1' })));
    await loginTotp('mfa', '123456');
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('steps up, then begins with the step-up token and the CSRF token', async () => {
    const send = daemon();
    vi.stubGlobal('fetch', send);
    await expect(beginPasskey(PASSWORD)).resolves.toMatchObject({ challenge: 'Y2hhbGxlbmdl' });
    expect(send.mock.calls.map(([url]) => url)).toEqual([
      '/api/v1/auth/step-up',
      '/api/v1/auth/passkeys/begin',
    ]);
    const begin = new Headers(call(send, '/api/v1/auth/passkeys/begin').headers);
    expect(begin.get(STEP_UP_HEADER)).toBe('step-1');
    expect(begin.get('X-CSRF-Token')).toBe('tok-1');
  });

  it('saves the credential under its name', async () => {
    const send = daemon();
    vi.stubGlobal('fetch', send);
    const credential = { id: 'cred' } as unknown as RegistrationResponseJSON;
    await finishPasskey(credential, 'Laptop');
    expect(JSON.parse(String(call(send, '/api/v1/auth/passkeys/finish').body))).toEqual({
      name: 'Laptop',
      credential: { id: 'cred' },
    });
  });

  it('lists, renames and removes by ID', async () => {
    const send = daemon();
    vi.stubGlobal('fetch', send);
    await expect(listPasskeys()).resolves.toEqual([
      { id: 'pk-1', name: 'Laptop', createdAt: '2026-12-21T12:00:00Z' },
    ]);
    await renamePasskey('pk/1', 'Desk');
    const rename = call(send, '/api/v1/auth/passkeys/pk%2F1');
    expect(rename.method).toBe('PATCH');
    expect(JSON.parse(String(rename.body))).toEqual({ name: 'Desk' });

    send.mockClear();
    await removePasskey('pk-1', PASSWORD);
    const remove = call(send, '/api/v1/auth/passkeys/pk-1');
    expect(remove.method).toBe('DELETE');
    expect(new Headers(remove.headers).get(STEP_UP_HEADER)).toBe('step-1');
  });

  it('refuses a begin answer without a challenge', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, {})));
    await expect(beginPasskeySignIn()).rejects.toMatchObject({ code: 'internal' });
  });
});

describe('passkey recovery', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('returns the grant and completes on a 204 without a CSRF token', async () => {
    resetCsrfToken();
    const send = daemon();
    vi.stubGlobal('fetch', send);
    const credential = { id: 'cred' } as unknown as AuthenticationResponseJSON;
    await expect(finishPasskeyRecovery(credential)).resolves.toEqual({
      grant: 'g-1',
      expiresAt: '2026-12-21T12:05:00Z',
    });
    await expect(
      completePasskeyRecovery({ grant: 'g-1', password: PASSWORD }),
    ).resolves.toBeUndefined();
    const complete = new Headers(call(send, '/api/v1/recovery/passkey/complete').headers);
    expect(complete.get('X-CSRF-Token')).toBeNull();
  });
});
