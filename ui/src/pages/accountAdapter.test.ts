import { afterEach, describe, expect, it, vi } from 'vitest';
import { createAccountAdapter } from './accountAdapter';
import type { PagesT } from './signInAdapter';

const t = ((key: string) => key) as unknown as PagesT;
const signal = new AbortController().signal;

describe('createAccountAdapter', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('offers the authenticator app and no passkeys', () => {
    const adapter = createAccountAdapter({ t, onSessionEnded: () => {} });
    expect(adapter.totp).toBeDefined();
    expect(adapter.passkeys).toBeUndefined();
  });

  it('sends the operator to sign in when the change ended the session', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    const ended = vi.fn();
    await createAccountAdapter({ t, onSessionEnded: ended }).changePassword(
      { currentPassword: 'old', newPassword: 'new' },
      signal,
    );
    expect(ended).toHaveBeenCalledOnce();
  });

  it('keeps the operator signed in after a change that opened the new session', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ csrfToken: 'tok-new' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    );
    const ended = vi.fn();
    await createAccountAdapter({ t, onSessionEnded: ended }).changePassword(
      { currentPassword: 'old', newPassword: 'new' },
      signal,
    );
    expect(ended).not.toHaveBeenCalled();
  });

  it('reports a sign-out the daemon never confirmed in the operator language', async () => {
    // The refresh works, so the session is live, but the logout never does.
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/refresh'
          ? new Response(JSON.stringify({ csrfToken: 'tok-2' }), {
              status: 200,
              headers: { 'Content-Type': 'application/json' },
            })
          : new Response(null, { status: 500 }),
      ),
    );
    await expect(
      createAccountAdapter({ t, onSessionEnded: () => {} }).signOut(signal),
    ).rejects.toMatchObject({ code: 'internal', message: 'signOutFailed.message' });
  });
});
