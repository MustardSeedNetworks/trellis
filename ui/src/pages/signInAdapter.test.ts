import { afterEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import { AuthError, currentCsrfToken, setup } from '@/lib/auth';
import { createAccountAdapter } from './accountAdapter';
import {
  createRecoveryAdapter,
  createSignInAdapter,
  type PagesT,
  rateLimitedCopy,
} from './signInAdapter';

const t = ((key: string, options?: Record<string, unknown>) =>
  options ? `${key} ${JSON.stringify(options)}` : key) as unknown as PagesT;

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const recoveryAdapter = (options: Partial<Parameters<typeof createRecoveryAdapter>[0]>) =>
  createRecoveryAdapter({
    t,
    onRecovered: () => {},
    noToken: undefined,
    onNoToken: () => {},
    ...options,
  });

describe('what sign-in says of a failure', () => {
  afterEach(async () => {
    vi.unstubAllGlobals();
    await i18n.changeLanguage('en');
  });

  const signInAnswered = (status: number, body: unknown) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(status, body)));
    return createSignInAdapter(t, undefined, false).password(
      { username: 'surveyor', password: 'pw' },
      new AbortController().signal,
    );
  };

  // The shared form shows one sentence, so a fault brings its next step and
  // request ID into it.
  it('words a fault with its next step and request ID, in the language of the page', async () => {
    await i18n.changeLanguage('es');
    const failure = await signInAnswered(500, {
      code: 'internal',
      message: 'Something went wrong on the server.',
      hint: 'English.',
      requestId: 'REQ1',
      text: { code: 'internal_fault', values: { request: 'REQ1' } },
    }).catch((error: unknown) => error);
    expect(failure).toMatchObject({ code: 'internal', requestId: 'REQ1' });
    const { message } = failure as AuthError;
    expect(message).toContain(i18n.t('refusals:internal_fault.message'));
    expect(message).toContain('request_id=REQ1');
    expect(message).not.toContain('English');
  });

  it('words a daemon that did not answer as unreachable, with what to do', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));
    await expect(
      createSignInAdapter(t, undefined, false).password(
        { username: 'surveyor', password: 'pw' },
        new AbortController().signal,
      ),
    ).rejects.toMatchObject({
      code: 'network',
      message: expect.stringContaining('Check that the service is running'),
    });
  });

  it('names a daemon that did not answer in Spanish, on every form', async () => {
    await i18n.changeLanguage('es');
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));
    const { signal } = new AbortController();
    const account = createAccountAdapter({ t, passkeysHere: true, onSessionEnded: () => {} });
    const newPassword = 'a new password';
    const asked = {
      password: () =>
        createSignInAdapter(t, undefined, false).password(
          { username: 'surveyor', password: 'pw' },
          signal,
        ),
      setup: () =>
        setup({ code: 'c', username: 'surveyor', password: 'pw', updates: 'on' }, signal),
      recovery: () =>
        recoveryAdapter({}).complete({ token: 'token', password: newPassword }, signal),
      change: () => account.changePassword({ currentPassword: 'pw', newPassword }, signal),
      authenticator: () => account.totp?.enabled(signal),
      passkeys: () => account.passkeys?.list(signal),
    };
    for (const [form, ask] of Object.entries(asked)) {
      await expect(ask(), form).rejects.toMatchObject({
        code: 'network',
        message: expect.stringContaining('No se pudo contactar con el servidor.'),
      });
    }
  });

  // The form words these itself, by code: nothing is added to them.
  it.each([
    { status: 401, code: 'unauthenticated' },
    { status: 429, code: 'rate_limited' },
  ])('adds nothing to $code', async ({ status, code }) => {
    await expect(
      signInAnswered(status, { code, message: 'From the daemon.', hint: 'Next.' }),
    ).rejects.toMatchObject({ code, message: 'From the daemon.' });
  });
});

describe('createSignInAdapter', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('maps an enrolled account to the code step', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse(200, { mfaRequired: true, mfaToken: 'mfa-1' })),
    );
    const adapter = createSignInAdapter(t, undefined, false);
    await expect(
      adapter.password({ username: 'surveyor', password: 'pw' }, new AbortController().signal),
    ).resolves.toEqual({ status: 'totp-required', challenge: 'mfa-1' });
  });

  it('keeps each notice on the test ID it had', () => {
    expect(createSignInAdapter(t, undefined, false).testIds.notice).toBe('login-notice');
    expect(createSignInAdapter(t, 'expired', false).testIds.notice).toBe('login-session-expired');
    expect(createSignInAdapter(t, 'recovered', false).testIds.notice).toBe('login-recovered');
  });

  it('offers no passkey sign-in away from the passkey origin', () => {
    expect(createSignInAdapter(t, undefined, false).passkey).toBeUndefined();
  });

  it('signs in with a passkey on the passkey origin', async () => {
    const send = vi.fn(async (url: string) =>
      url.endsWith('/begin')
        ? jsonResponse(200, { challenge: 'Y2hhbGxlbmdl' })
        : jsonResponse(200, { username: 'surveyor', csrfToken: 'tok-9' }),
    );
    vi.stubGlobal('fetch', send);
    const passkey = createSignInAdapter(t, undefined, true).passkey;
    if (!passkey) throw new Error('no passkey sign-in on the passkey origin');
    const { signal } = new AbortController();
    await expect(passkey.begin(signal)).resolves.toMatchObject({ challenge: 'Y2hhbGxlbmdl' });
    const credential = { id: 'cred' } as unknown as AuthenticationResponseJSON;
    await passkey.finish(credential, signal);
    expect(send.mock.calls.map(([url]) => url)).toEqual([
      '/api/v1/auth/login/passkey/begin',
      '/api/v1/auth/login/passkey/finish',
    ]);
    expect(currentCsrfToken()).toBe('tok-9');
  });
});

describe('createSignInAdapter totp', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const signal = new AbortController().signal;

  // The challenge is spent by a wrong code, so the form must go back to the
  // password: the refusal reaches it without the code field.
  it('answers a refused code as a spent challenge', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(401, {
          code: 'unauthenticated',
          message: 'That authenticator code is not correct.',
          field: 'code',
        }),
      ),
    );
    const failure = await createSignInAdapter(t, undefined, false)
      .totp({ challenge: 'mfa-1', code: '000000' }, signal)
      .catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(AuthError);
    expect(failure).toMatchObject({ code: 'unauthenticated' });
    expect((failure as AuthError).field).toBeUndefined();
  });

  it('keeps the wait of a locked code step', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ code: 'rate_limited', message: 'Too many.' }), {
          status: 429,
          headers: { 'Content-Type': 'application/json', 'Retry-After': '900' },
        }),
      ),
    );
    await expect(
      createSignInAdapter(t, undefined, false).totp({ challenge: 'mfa-1', code: '1' }, signal),
    ).rejects.toMatchObject({ code: 'rate_limited', retryAfter: 900 });
  });
});

describe('rateLimitedCopy', () => {
  it('says how long to wait when the daemon gave a time', () => {
    const copy = rateLimitedCopy(t);
    expect(copy(30)).toBe('login.errors.rateLimitedFor {"count":30}');
    expect(copy(undefined)).toBe('login.errors.rateLimited');
  });
});

describe('createRecoveryAdapter', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('says so once the new password is saved, and not before', async () => {
    const recovered = vi.fn();
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce(
          jsonResponse(400, { code: 'invalid_input', message: 'Too short.', field: 'password' }),
        )
        .mockResolvedValueOnce(new Response(null, { status: 204 })),
    );
    const adapter = recoveryAdapter({ onRecovered: recovered });
    const signal = new AbortController().signal;
    await expect(adapter.complete({ token: 'T', password: 'short' }, signal)).rejects.toMatchObject(
      {
        field: 'password',
      },
    );
    expect(recovered).not.toHaveBeenCalled();
    await adapter.complete({ token: 'T', password: 'a long enough passphrase' }, signal);
    expect(recovered).toHaveBeenCalledOnce();
  });

  it('names when the token stops working', () => {
    const at = new Date('2026-12-21T12:15:00Z');
    expect(recoveryAdapter({}).copy.expires(at)).toBe(
      `recovery.expires {"time":"${at.toLocaleTimeString('en-US')}"}`,
    );
  });

  it('passes on why a request made no token, and shows it in place of its own sentence', async () => {
    const onNoToken = vi.fn();
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce(
          jsonResponse(503, {
            code: 'unavailable',
            message: 'English.',
            hint: 'English.',
            text: { code: 'data_folder_full' },
          }),
        )
        .mockRejectedValueOnce(new TypeError('Failed to fetch')),
    );
    const signal = new AbortController().signal;
    const adapter = recoveryAdapter({ onNoToken });
    await expect(adapter.status(signal)).rejects.toBeInstanceOf(AuthError);
    expect(onNoToken).toHaveBeenLastCalledWith(
      `${i18n.t('refusals:data_folder_full.message')} ${i18n.t('refusals:data_folder_full.hint')}`,
    );
    await expect(adapter.status(signal)).rejects.toBeInstanceOf(AuthError);
    expect(onNoToken).toHaveBeenLastCalledWith(undefined);
    expect(adapter.copy.statusFailed).toBe('recovery.statusFailed');
    expect(recoveryAdapter({ noToken: 'The disk is full.' }).copy.statusFailed).toBe(
      'The disk is full.',
    );
  });
});
