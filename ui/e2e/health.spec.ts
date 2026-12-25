import { expect, test } from './fixtures';

/**
 * Settings > Health reads the signed-in daemon's own report. The e2e daemon has
 * a survey store and an operator account, so every check passes and the
 * section says ready; Refresh reads it again.
 */
test('Health shows a ready daemon, its checks and the support-bundle command', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await page
    .getByTestId('settings-drawer')
    .getByRole('tab', { name: /health/i })
    .click();

  await expect(page.getByTestId('health-rollup')).toHaveAttribute('data-state', 'ok');
  const checks = page.getByTestId('health-check');
  await expect(checks).toHaveCount(2);
  for (const status of await checks.evaluateAll((els) =>
    els.map((el) => el.getAttribute('data-status')),
  )) {
    expect(status).toBe('ok');
  }
  await expect(page.getByTestId('health-support-bundle')).toContainText('trellisd support-bundle');

  const read = page.waitForResponse('**/api/v1/health');
  await page.getByTestId('health-refresh').click();
  expect((await read).status()).toBe(200);
});
