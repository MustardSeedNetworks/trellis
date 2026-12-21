import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { beginTotp, confirmTotp, removeTotp, totpEnabled } from './account';
import { loginTotp, resetCsrfToken } from './auth';
import { STEP_UP_HEADER } from './hostAction';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const PASSWORD = 'the operator passphrase';

/** A daemon that grants a step-up and answers each TOTP route. */
function daemon() {
  return vi.fn(async (url: string, _init?: RequestInit) => {
    switch (url) {
      case '/api/v1/auth/step-up':
        return jsonResponse(200, { token: 'step-1', expiresAt: '2026-12-21T12:05:00Z' });
      case '/api/v1/auth/totp/begin':
        return jsonResponse(200, { secret: 'JBSWY3DPEHPK3PXP', uri: 'otpauth://totp/Trellis' });
      case '/api/v1/auth/totp':
        return jsonResponse(200, { enabled: true });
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

describe('account TOTP', () => {
  beforeEach(async () => {
    resetCsrfToken();
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, { csrfToken: 'tok-1' })));
    await loginTotp('mfa', '123456');
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('steps up with the password, then begins with the step-up token and the CSRF token', async () => {
    const send = daemon();
    vi.stubGlobal('fetch', send);

    await expect(beginTotp(PASSWORD)).resolves.toEqual({
      secret: 'JBSWY3DPEHPK3PXP',
      uri: 'otpauth://totp/Trellis',
    });
    expect(send.mock.calls.map(([url]) => url)).toEqual([
      '/api/v1/auth/step-up',
      '/api/v1/auth/totp/begin',
    ]);
    const begin = new Headers(call(send, '/api/v1/auth/totp/begin').headers);
    expect(begin.get(STEP_UP_HEADER)).toBe('step-1');
    expect(begin.get('X-CSRF-Token')).toBe('tok-1');
    // The password travels once, in the step-up body, and nowhere else.
    expect(JSON.parse(call(send, '/api/v1/auth/step-up').body as string)).toEqual({
      password: PASSWORD,
    });
    expect(call(send, '/api/v1/auth/totp/begin').body).not.toContain(PASSWORD);
    expect(JSON.stringify(localStorage)).not.toContain(PASSWORD);
    expect(JSON.stringify(sessionStorage)).not.toContain(PASSWORD);
  });

  it('refuses a begin answer without a key', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/step-up'
          ? jsonResponse(200, { token: 'step-1', expiresAt: '2026-12-21T12:05:00Z' })
          : jsonResponse(200, {}),
      ),
    );
    await expect(beginTotp(PASSWORD)).rejects.toMatchObject({ code: 'internal' });
  });

  it('does not begin when the step-up is refused', async () => {
    const send = vi.fn().mockResolvedValue(
      jsonResponse(403, {
        code: 'permission_denied',
        message: 'That password is not correct.',
        field: 'password',
      }),
    );
    vi.stubGlobal('fetch', send);
    await expect(beginTotp('wrong')).rejects.toMatchObject({
      code: 'permission_denied',
      field: 'password',
    });
    expect(send).toHaveBeenCalledTimes(1);
  });

  it('confirms with the code alone', async () => {
    const send = daemon();
    vi.stubGlobal('fetch', send);
    await confirmTotp('123456');
    const confirm = call(send, '/api/v1/auth/totp/confirm');
    expect(JSON.parse(confirm.body as string)).toEqual({ code: '123456' });
    expect(new Headers(confirm.headers).get(STEP_UP_HEADER)).toBeNull();
  });

  it('removes with a step-up token and the current code', async () => {
    const send = daemon();
    vi.stubGlobal('fetch', send);
    await removeTotp({ password: PASSWORD, code: '654321' });
    const remove = call(send, '/api/v1/auth/totp/remove');
    expect(new Headers(remove.headers).get(STEP_UP_HEADER)).toBe('step-1');
    expect(JSON.parse(remove.body as string)).toEqual({ code: '654321' });
  });

  it('reads whether an authenticator app is enrolled', async () => {
    vi.stubGlobal('fetch', daemon());
    await expect(totpEnabled()).resolves.toBe(true);
  });
});
