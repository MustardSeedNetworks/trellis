import { afterEach, describe, expect, it, vi } from 'vitest';
import { AuthError } from '@/lib/auth';
import {
  type CommonT,
  createRecoveryAdapter,
  createSignInAdapter,
  type PagesT,
  rateLimitedCopy,
  signInFailure,
} from './signInAdapter';

const t = ((key: string, options?: Record<string, unknown>) =>
  options ? `${key} ${JSON.stringify(options)}` : key) as unknown as PagesT;
const tc = ((key: string) => key) as unknown as CommonT;

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('signInFailure', () => {
  // The shared form shows any failure but credentials and rate limits as one
  // sentence, so a fault brings its next step and request ID into it.
  it('words a fault with its next step and request ID', () => {
    const failure = signInFailure(
      t,
      tc,
      new AuthError({ code: 'internal', message: 'boom', requestId: 'REQ1', status: 500 }),
    );
    expect(failure.message).toBe(
      'login.errors.fault login.errors.faultHint login.errors.requestId {"id":"REQ1"}',
    );
    expect(failure.requestId).toBe('REQ1');
  });

  it('words a daemon that did not answer as unreachable', () => {
    expect(signInFailure(t, tc, new TypeError('Failed to fetch')).message).toBe(
      'actionError.network actionError.networkHint',
    );
  });

  // The form tells these apart by code and field; they pass through untouched.
  it.each([
    { code: 'unauthenticated', field: 'code' },
    { code: 'rate_limited', retryAfter: 30 },
  ] as const)('passes $code through', (refusal) => {
    const error = new AuthError({ message: 'from the daemon', ...refusal });
    expect(signInFailure(t, tc, error)).toMatchObject(refusal);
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
    const adapter = createSignInAdapter(t, tc, undefined);
    await expect(
      adapter.password({ username: 'surveyor', password: 'pw' }, new AbortController().signal),
    ).resolves.toEqual({ status: 'totp-required', challenge: 'mfa-1' });
  });

  it('keeps each notice on the test ID it had', () => {
    expect(createSignInAdapter(t, tc, undefined).testIds.notice).toBe('login-notice');
    expect(createSignInAdapter(t, tc, 'expired').testIds.notice).toBe('login-session-expired');
    expect(createSignInAdapter(t, tc, 'recovered').testIds.notice).toBe('login-recovered');
  });

  it('offers no passkey sign-in', () => {
    expect(createSignInAdapter(t, tc, undefined).passkey).toBeUndefined();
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
    const failure = await createSignInAdapter(t, tc, undefined)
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
      createSignInAdapter(t, tc, undefined).totp({ challenge: 'mfa-1', code: '1' }, signal),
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
    const adapter = createRecoveryAdapter(t, recovered);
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
    expect(createRecoveryAdapter(t, () => {}).copy.expires(at)).toBe(
      `recovery.expires {"time":"${at.toLocaleTimeString()}"}`,
    );
  });
});
