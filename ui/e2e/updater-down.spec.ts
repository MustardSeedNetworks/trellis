import { expect, test } from './fixtures';

/**
 * Settings > Updates where nothing on the host would start an update. An E2E
 * daemon never updates itself, so its answers are given here; the daemon's own
 * tests cover where they come from.
 */
const RPC = '**/trellis.daemon.v1.DaemonService';

test('an install the updater would not take is refused on the page, and works after', async ({
  page,
}) => {
  const status: Record<string, unknown> = {
    mode: 'check',
    source: 'github',
    runningVersion: '98.0.0',
    installSupported: true,
    availability: { checkedAt: '2026-12-14T10:00:00Z', latestVersion: '99.0.0', available: true },
  };
  let on = false;
  await page.route(`${RPC}/GetUpdateStatus`, (route) => route.fulfill({ json: { status } }));
  await page.route('**/api/v1/auth/step-up', (route) =>
    route.fulfill({ json: { token: 'step-up', expiresAt: '2027-12-15T11:00:00Z' } }),
  );
  await page.route(`${RPC}/RequestUpdateInstall`, (route) => {
    if (on) {
      Object.assign(status, { pendingAction: 'install', updater: undefined });
      return route.fulfill({ json: { status } });
    }
    status.updater = {
      state: 'off',
      name: 'trellisd-update.path',
      fix: 'sudo systemctl enable --now trellisd-update.path',
      shell: 'posix',
    };
    return route.fulfill({
      status: 409,
      json: { code: 'aborted', message: 'The updater is switched off on this computer.' },
    });
  });
  await page.goto('/');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await page.getByRole('tab', { name: 'Updates' }).click();

  const install = async () => {
    await page.getByTestId('updates-install').click();
    await page.getByTestId('updates-password').fill('correct horse battery staple 42');
    await page.getByTestId('updates-confirm').click();
  };
  await install();
  const notice = page.getByTestId('updates-updater-down');
  await expect(notice).toContainText('switched off (trellisd-update.path)');
  await expect(page.getByTestId('updates-updater-fix')).toHaveText(
    'sudo systemctl enable --now trellisd-update.path',
  );
  await expect(page.getByTestId('updates-dialog')).toHaveCount(0);
  await expect(page.getByTestId('updates-pending')).toHaveCount(0);

  on = true;
  await install();
  await expect(page.getByTestId('updates-pending')).toBeVisible();
  await expect(notice).toHaveCount(0);
});
