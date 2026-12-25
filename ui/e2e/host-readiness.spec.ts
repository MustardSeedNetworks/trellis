import { expect } from '@playwright/test';
import { test } from './fixtures';

/**
 * Settings > Daemon shows the host readiness report the setup wizard showed,
 * from the running daemon, so items left open at setup can be finished later.
 * What the items are depends on the host, so this checks the report arrived
 * and every row carries a known state.
 */
test('Settings > Daemon shows the host readiness report', async ({ page }) => {
  await page.goto('/live');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /daemon/i }).click();

  const section = settings.getByTestId('host-readiness');
  await expect(section.getByRole('heading', { name: 'Host readiness' })).toBeVisible();
  const rows = section.getByTestId('settings-readiness-item');
  await expect(rows.first()).toBeVisible();
  for (const state of await rows.evaluateAll((els) =>
    els.map((el) => el.getAttribute('data-state')),
  )) {
    expect(['ready', 'missing', 'approve', 'consent']).toContain(state);
  }
  await expect(section.getByTestId('settings-readiness-error')).toHaveCount(0);
});
