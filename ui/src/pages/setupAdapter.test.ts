import { afterEach, describe, expect, it, vi } from 'vitest';
import { fetchSession } from '@/lib/auth';
import { createSetupAdapter, type SetupT, setupCopy } from './setupAdapter';

describe('setupCopy', () => {
  const t = ((key: string, options?: Record<string, unknown>) =>
    options ? `${key} ${JSON.stringify(options)}` : key) as unknown as SetupT;
  const copy = setupCopy(t);

  it('says how long to wait when the daemon gave a time', () => {
    expect(copy.rateLimited(30)).toBe('setup.rateLimited {"count":30}');
    expect(copy.rateLimited(undefined)).toBe('setup.rateLimitedNoWait');
  });

  it('names the host OS a consent item applies to', () => {
    expect(copy.readiness.consentOn('darwin')).toBe('setup.readiness.consentOn {"os":"darwin"}');
  });
});

describe('createSetupAdapter', () => {
  const t = ((key: string) => key) as unknown as SetupT;
  const options = { t, onAlreadySetUp: () => {}, onSignedIn: () => {} };

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  async function probedPasskeyOrigin(origin: string): Promise<void> {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          new Response(JSON.stringify({ claimed: false, passkeyOrigin: origin }), { status: 200 }),
        ),
    );
    await fetchSession();
  }

  it('offers a passkey on the passkey origin, saved under the default name', async () => {
    await probedPasskeyOrigin(window.location.origin);
    const passkey = createSetupAdapter(options).passkey;
    if (!passkey) throw new Error('no passkey on the passkey origin');
    const send = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', send);
    const credential = { id: 'cred' } as unknown as RegistrationResponseJSON;
    await passkey.finish(credential, new AbortController().signal);
    expect(JSON.parse(String(send.mock.calls[0]?.[1]?.body))).toEqual({
      name: 'account.passkeys.defaultName',
      credential: { id: 'cred' },
    });
  });

  it('offers no passkey away from the passkey origin', async () => {
    await probedPasskeyOrigin('https://trellis.example.com');
    expect(createSetupAdapter(options).passkey).toBeUndefined();
  });
});
