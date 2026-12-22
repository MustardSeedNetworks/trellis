import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { DEPARTURE_MS, DEPARTURE_RETRY_MS, isLeaving, loadChunk } from './departure';

const cancelled = new TypeError('Importing a module script failed.');

describe('departure', () => {
  let now = Date.now();
  beforeEach(() => {
    // Past any departure the test before began.
    now += 2 * DEPARTURE_MS;
    vi.useFakeTimers({ now });
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it('believes a departure only for so long, as the page can outlive one', () => {
    expect(isLeaving()).toBe(false);
    window.dispatchEvent(new Event('beforeunload'));
    expect(isLeaving()).toBe(true);
    vi.advanceTimersByTime(DEPARTURE_MS);
    expect(isLeaving()).toBe(false);
  });

  it('reports a chunk that fails while the page is staying', async () => {
    const load = vi.fn().mockRejectedValue(cancelled);
    await expect(loadChunk(load)).rejects.toBe(cancelled);
    expect(load).toHaveBeenCalledOnce();
  });

  it('asks again for a chunk that a departure cancelled', async () => {
    window.dispatchEvent(new Event('beforeunload'));
    const load = vi.fn().mockRejectedValueOnce(cancelled).mockResolvedValue('page');
    const loading = loadChunk(load);
    await vi.advanceTimersByTimeAsync(DEPARTURE_RETRY_MS);
    await expect(loading).resolves.toBe('page');
  });

  it('reports the failure once the page has outlived the departure', async () => {
    window.dispatchEvent(new Event('beforeunload'));
    const failed = expect(loadChunk(vi.fn().mockRejectedValue(cancelled))).rejects.toBe(cancelled);
    await vi.advanceTimersByTimeAsync(DEPARTURE_MS);
    await failed;
  });
});
