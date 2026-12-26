import { expect, test } from './fixtures';

/**
 * The password field is disabled while the password is checked, and a browser
 * takes the focus away from a disabled field. After a refusal the dialog must
 * have it back, or Escape and Tab no longer reach it (roots#792). jsdom keeps
 * the focus on a disabled field, so only a browser can show this. The refusal
 * is stubbed: a real one counts towards the lockout on the shared daemon.
 */
test('Escape and Tab still work in the update dialog after a refused password', async ({
  page,
}) => {
  const status = {
    mode: 'check',
    source: 'github',
    runningVersion: '1.0.0',
    availability: {
      checkedAt: '2026-12-15T10:00:00Z',
      latestVersion: '99.0.0',
      available: true,
      notesUrl: 'https://github.com/MustardSeedNetworks/trellis/releases/tag/v99.0.0',
    },
    installSupported: true,
  };
  await page.route('**/trellis.daemon.v1.DaemonService/GetUpdateStatus*', (route) =>
    route.fulfill({ json: { status } }),
  );
  const password = page.getByTestId('updates-password');
  await page.route('**/api/v1/auth/step-up', async (route) => {
    // The focus is lost once the disabled field is drawn, so answer after that.
    await expect(password).toBeDisabled();
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => setTimeout(done))));
    await route.fulfill({
      status: 403,
      json: { code: 'forbidden', message: 'The password is not correct.', field: 'password' },
    });
  });
  await page.goto('/');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await page.getByTestId('settings-drawer').getByRole('tab', { name: 'Updates' }).click();
  const dialog = page.getByTestId('updates-dialog');
  const refuse = async () => {
    await page.getByTestId('updates-install').click();
    await password.fill('not the password');
    await page.keyboard.press('Enter');
    await expect(dialog).toContainText('The password is not correct.');
  };

  await refuse();
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();

  await refuse();
  await page.keyboard.press('Tab');
  await expect(dialog.locator(':focus')).toHaveCount(1);
});
