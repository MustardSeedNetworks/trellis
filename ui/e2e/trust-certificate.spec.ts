import { readFileSync } from 'node:fs';
import { test as anonymous, expect } from '@playwright/test';
import { test } from './fixtures';

/**
 * Trust this certificate, end to end: the browser downloads the daemon's own
 * certificate in the form its operating system installs, from the sign-in
 * page before anyone has signed in and from Settings > Daemon afterwards.
 * Nothing runs on the daemon's host.
 */

anonymous('the sign-in page offers the certificate before anyone signs in', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByTestId('login-form')).toBeVisible();
  await page.getByTestId('sign-in-trust-certificate').locator('summary').click();

  const download = page.waitForEvent('download');
  await page.getByTestId('trust-certificate-crt').click();
  const file = await download;
  expect(file.suggestedFilename()).toBe('trellis.crt');
  expect(readFileSync(await file.path(), 'utf8')).toContain('-----BEGIN CERTIFICATE-----');
  await expect(page.getByTestId('trust-certificate-error')).toHaveCount(0);
});

test('Settings > Daemon downloads the macOS profile', async ({ page }) => {
  await page.goto('/live');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /daemon/i }).click();

  const download = page.waitForEvent('download');
  await settings.getByTestId('trust-certificate-macos').click();
  expect((await download).suggestedFilename()).toBe('trellis.mobileconfig');
  await expect(settings.getByTestId('trust-certificate-error')).toHaveCount(0);
});
