import { randomBytes } from 'node:crypto';
import { expect, type Page, test } from '@playwright/test';
import { E2E_PASSWORD, E2E_USERNAME, PASSKEY_PORT } from './daemons';

/**
 * Passkeys end to end, on a daemon of the spec's own: add one in Settings,
 * sign out, sign back in with it alone, then reset the forgotten password
 * with it. Passkeys work on the daemon's one origin, https://localhost on its
 * port; the same page opened at 127.0.0.1 offers none and says where they
 * work.
 *
 * Chromium only: the virtual authenticator is a DevTools protocol feature.
 * It holds discoverable credentials and verifies the user, as a platform
 * authenticator with a screen lock does.
 */
const ORIGIN = `https://localhost:${PASSKEY_PORT}`;

test.skip(
  ({ browserName }) => browserName !== 'chromium',
  'virtual authenticator is Chromium-only',
);
test.describe.configure({ mode: 'serial' });

async function addVirtualAuthenticator(page: Page): Promise<void> {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('WebAuthn.enable');
  await cdp.send('WebAuthn.addVirtualAuthenticator', {
    options: {
      protocol: 'ctap2',
      transport: 'internal',
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  });
}

async function openAccount(page: Page) {
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /account/i }).click();
  return settings;
}

test('adds a passkey, signs in with it, and resets the password with it', async ({ page }) => {
  await addVirtualAuthenticator(page);
  await page.goto(`${ORIGIN}/`);
  await page.getByTestId('login-username').fill(E2E_USERNAME);
  await page.getByTestId('login-password').fill(E2E_PASSWORD);
  await page.getByTestId('login-submit').click();

  const settings = await openAccount(page);
  await settings.getByTestId('account-passkey-add').click();
  await settings.getByTestId('account-passkey-name').fill('Virtual key');
  await settings.getByTestId('account-current-password').fill(E2E_PASSWORD);
  await settings.getByTestId('account-confirm').click();
  await expect(settings.getByTestId('account-success')).toBeVisible({ timeout: 30_000 });
  await expect(settings.getByTestId('account-passkeys')).toContainText('Virtual key');

  await settings.getByTestId('account-sign-out').click();
  await expect(page.getByTestId('login-form')).toBeVisible();
  await page.getByTestId('login-passkey').click();
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible({ timeout: 30_000 });

  // Forgot password: prove the passkey, choose a new one, sign in with it.
  await (await openAccount(page)).getByTestId('account-sign-out').click();
  await page.getByTestId('login-forgot').click();
  await page.getByTestId('recovery-use-passkey').click();
  await page.getByTestId('passkey-recovery-start').click();
  const changed = randomBytes(18).toString('base64url');
  await page.getByTestId('passkey-recovery-password').fill(changed);
  await page.getByTestId('passkey-recovery-submit').click();
  await expect(page.getByTestId('passkey-recovery-done')).toBeVisible({ timeout: 30_000 });
  await page.getByTestId('passkey-recovery-sign-in').click();
  await page.getByTestId('login-username').fill(E2E_USERNAME);
  await page.getByTestId('login-password').fill(changed);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible({ timeout: 30_000 });

  // Rename it, then remove it with the password; the password stays a way in.
  const account = await openAccount(page);
  const row = account.locator('[data-testid^="account-passkey-"][data-testid$="-rename"]');
  await row.click();
  await account.getByTestId('account-passkey-name').fill('Renamed key');
  await account.getByTestId('account-confirm').click();
  await expect(account.getByTestId('account-passkeys')).toContainText('Renamed key');
  await account.locator('[data-testid^="account-passkey-"][data-testid$="-remove"]').click();
  await account.getByTestId('account-current-password').fill(changed);
  await account.getByTestId('account-confirm').click();
  await expect(account.getByTestId('account-passkeys')).not.toContainText('Renamed key');
});

test('names the passkey origin on a page opened at the IP address', async ({ page }) => {
  await page.goto(`https://127.0.0.1:${PASSKEY_PORT}/`);
  await expect(page.getByTestId('login-passkey-elsewhere')).toContainText(ORIGIN);
  await expect(page.getByTestId('login-passkey')).toHaveCount(0);
});
