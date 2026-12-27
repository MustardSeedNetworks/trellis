import { afterEach, describe, expect, it, vi } from 'vitest';
import { createAccountAdapter } from './accountAdapter';
import type { PagesT } from './signInAdapter';

const t = ((key: string) => key) as unknown as PagesT;
const signal = new AbortController().signal;

describe('createAccountAdapter', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('offers no passkeys away from the passkey origin', () => {
    const adapter = createAccountAdapter({ t, passkeysHere: false, onSessionEnded: () => {} });
    expect(adapter.totp).toBeDefined();
    expect(adapter.passkeys).toBeUndefined();
  });

  it('offers passkeys on the passkey origin', () => {
    const adapter = createAccountAdapter({ t, passkeysHere: true, onSessionEnded: () => {} });
    expect(adapter.passkeys).toBeDefined();
    expect(adapter.copy.passkeys.removeConfirm('Laptop')).toBe('account.passkeys.removeConfirm');
  });

  it('sends the operator to sign in when the change ended the session', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    const ended = vi.fn();
    await createAccountAdapter({ t, passkeysHere: false, onSessionEnded: ended }).changePassword(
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
    await createAccountAdapter({ t, passkeysHere: false, onSessionEnded: ended }).changePassword(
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
      createAccountAdapter({ t, passkeysHere: false, onSessionEnded: () => {} }).signOut(signal),
    ).rejects.toMatchObject({ code: 'internal', message: 'signOutFailed.message' });
  });

  // The shared screen shows the sentence alone, so the next step comes with it.
  it('says what to do about a failure', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            code: 'precondition',
            message: 'English.',
            text: { code: 'authenticator_setup_missing' },
          }),
          { status: 422, headers: { 'Content-Type': 'application/json' } },
        ),
      ),
    );
    await expect(
      createAccountAdapter({ t, passkeysHere: false, onSessionEnded: () => {} }).totp?.confirm(
        '123456',
        signal,
      ),
    ).rejects.toMatchObject({
      message:
        'There is no authenticator setup in progress for this session. Start the authenticator setup again.',
    });
  });
});
