import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { expect, test } from '@playwright/test';
import { FIRST_RUN_PORTS } from './daemons';

/**
 * First run and recovery, end to end, against a daemon nobody has claimed.
 *
 * Each browser gets its own unclaimed daemon (playwright.config.ts): claiming
 * is one-shot. The test reads the setup code from the file the setup page
 * names, as an operator on the host would. The runner and the daemon share a
 * machine, so the path the page shows is readable here.
 *
 * It imports test from @playwright/test, not ./fixtures: the point is to start
 * with no session at all.
 */

const USERNAME = 'first-operator';
// Passphrases that clear the fleet policy; the daemon is throwaway.
const PASSWORD = `${crypto.randomUUID()}-Aa1`;
const RECOVERED = `${crypto.randomUUID()}-Bb2`;

test('claims a fresh daemon with the setup code, signs out, signs in, and recovers a lost password', async ({
  page,
}, testInfo) => {
  const port = FIRST_RUN_PORTS[testInfo.project.name as keyof typeof FIRST_RUN_PORTS];
  test.skip(port === undefined, 'no unclaimed daemon for this project');
  await page.goto(`https://127.0.0.1:${port}/`);

  // An unclaimed daemon shows setup, never the app and never a sign-in form.
  await expect(page.getByTestId('setup-form')).toBeVisible();
  await expect(page.getByTestId('page-header-title')).toHaveCount(0);
  const codePath = (await page.getByTestId('setup-code-path').textContent())?.trim() ?? '';
  expect(codePath).not.toBe('');
  const code = readFileSync(codePath, 'utf8').trim();

  // A wrong code is refused and keeps the form.
  await page.getByTestId('setup-code').fill('WRONG-CODE');
  await page.getByTestId('setup-username').fill(USERNAME);
  await page.getByTestId('setup-password').fill(PASSWORD);
  await page.getByTestId('setup-confirm').fill(PASSWORD);
  await page.getByTestId('setup-submit').click();
  await expect(page.getByTestId('setup-error')).toBeVisible();

  await page.getByTestId('setup-code').fill(code);
  await page.getByTestId('setup-submit').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();
  expect(existsSync(codePath), 'the spent setup code file is still on disk').toBe(false);

  // A reload keeps the session: the cookies survive and the probe hands the
  // CSRF token back.
  await page.reload();
  await expect(page.getByTestId('page-header-title')).toBeVisible();

  await signOut(page);
  await expect(page.getByTestId('login-form')).toBeVisible();

  await page.getByTestId('login-username').fill(USERNAME);
  await page.getByTestId('login-password').fill('not-the-password');
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('login-error')).toBeVisible();

  await page.getByTestId('login-password').fill(PASSWORD);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();

  // Recovery: ask for a token by creating the trigger file on the host, read
  // the token the daemon writes, and set a new password.
  await signOut(page);
  await page.getByTestId('login-forgot').click();
  const triggerPath = (await page.getByTestId('recovery-trigger-path').textContent())?.trim() ?? '';
  const tokenPath = (await page.getByTestId('recovery-token-path').textContent())?.trim() ?? '';
  writeFileSync(triggerPath, '');
  await expect.poll(() => existsSync(tokenPath), { timeout: 15_000 }).toBe(true);
  await page.getByTestId('recovery-token').fill(readFileSync(tokenPath, 'utf8').trim());
  await page.getByTestId('recovery-password').fill(RECOVERED);
  await page.getByTestId('recovery-confirm').fill(RECOVERED);
  await page.getByTestId('recovery-submit').click();
  await expect(page.getByTestId('login-recovered')).toBeVisible();

  await page.getByTestId('login-username').fill(USERNAME);
  await page.getByTestId('login-password').fill(PASSWORD);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('login-error')).toBeVisible();

  await page.getByTestId('login-password').fill(RECOVERED);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();
});

async function signOut(page: import('@playwright/test').Page) {
  await page.getByTestId('rail-sign-out').click();
}
