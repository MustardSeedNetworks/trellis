import { describe, expect, it } from 'vitest';
import { type SetupT, setupCopy } from './setupAdapter';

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
