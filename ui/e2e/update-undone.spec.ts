import type { Page } from '@playwright/test';
import { expect, test } from './fixtures';

/**
 * Settings > Updates after an update that failed here and was undone. An E2E
 * daemon never updates itself, so the state is what the daemon would answer;
 * the daemon's own tests cover where it comes from.
 */
const RPC = '**/trellis.daemon.v1.DaemonService';
const UNDONE = { version: '99.0.0', at: '2026-12-14T03:10:00Z' };
const STATUS = {
  mode: 'automatic',
  source: 'github',
  runningVersion: '98.0.0',
  installSupported: true,
  availability: { checkedAt: '2026-12-14T10:00:00Z', latestVersion: '99.0.0', available: true },
};

async function openUpdates(page: Page): Promise<void> {
  await page.goto('/');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await page.getByRole('tab', { name: 'Updates' }).click();
  await expect(page.getByTestId('updates-mode')).toHaveValue('automatic');
}

for (const { cause, over, says, next } of [
  {
    cause: 'start_limit',
    over: { held: true },
    says: 'Install it by hand',
    next: 'until a newer release is out',
  },
  {
    cause: 'start_silent',
    over: { held: true },
    says: 'stopped getting on',
    next: 'until a newer release is out',
  },
  { cause: 'cut_short', over: { held: false }, says: 'was cut off', next: 'tries 99.0.0 again' },
  {
    cause: 'failed',
    over: { held: true, until: '2026-12-21T12:00:00Z' },
    says: 'did not start as it should',
    next: '2026',
  },
]) {
  test(`says why an update was undone and what comes next: ${cause}`, async ({ page }) => {
    await page.route(`${RPC}/GetUpdateStatus`, (route) =>
      route.fulfill({ json: { status: { ...STATUS, undone: { ...UNDONE, cause, ...over } } } }),
    );
    await page.route(`${RPC}/GetUndoneUpdateLog`, (route) =>
      route.fulfill({ json: { lines: ['opening the surveys', '<b>out of memory</b>'] } }),
    );
    await openUpdates(page);

    await expect(page.getByTestId('undone-update-cause')).toContainText(says);
    await expect(page.getByTestId('undone-update-next')).toContainText(next);
    await expect(page.getByTestId('undone-update-log')).toContainText('<b>out of memory</b>');
    await expect(page.getByTestId('undone-update-log').locator('b')).toHaveCount(0);
    await expect(page.getByTestId('updates-install')).toBeEnabled();
  });
}

test('the notice goes once the hold has ended', async ({ page }) => {
  let undone: object | undefined = { ...UNDONE, cause: 'start_limit', held: true };
  await page.route(`${RPC}/GetUpdateStatus`, (route) =>
    route.fulfill({ json: { status: { ...STATUS, undone } } }),
  );
  await page.route(`${RPC}/GetUndoneUpdateLog`, (route) => route.fulfill({ json: {} }));
  await openUpdates(page);
  await expect(page.getByTestId('undone-update')).toBeVisible();
  await expect(page.getByTestId('undone-update-log')).toHaveCount(0);

  undone = undefined;
  await openUpdates(page);
  await expect(page.getByTestId('undone-update')).toHaveCount(0);
});
