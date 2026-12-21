import { describe, expect, it } from 'vitest';
import { AuthError } from '@/lib/auth';
import { type SetupT, setupCopy, setupReadiness } from './setupAdapter';

describe('setupReadiness', () => {
  // Trellis reports no approve item, so a target is one the daemon never sent.
  it.each([
    { route: '/api/v1/anything' },
    { procedure: '/trellis.daemon.v1.DaemonService/ApproveCaptureAdapter' },
  ])('refuses to approve %o', async (target) => {
    await expect(
      setupReadiness.approve(target, 'password', new AbortController().signal),
    ).rejects.toBeInstanceOf(AuthError);
  });
});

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
