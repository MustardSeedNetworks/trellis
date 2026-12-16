import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { isHostStep } from '@mustardseednetworks/auth-ui/hoststep';
import { expect, test } from '@playwright/test';
import { FIRST_RUN_PORTS } from './daemons';

/**
 * First run and recovery, end to end, against a daemon nobody has claimed.
 *
 * Each browser gets its own unclaimed daemon (playwright.config.ts): claiming
 * is one-shot. The page shows the exact command that reads the setup code on
 * the host; the test checks it is the one the daemon reported and reads the
 * file that command names, as an operator on the host would. The runner and
 * the daemon share a machine and an account, so the file is readable here
 * without the command's sudo.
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
  const setupStep = await hostStep(page, 'setupCode');
  await expect(page.getByTestId('setup-code-command')).toHaveText(setupStep.command);
  await expect(page.getByTestId('setup-code-command-shell')).not.toBeEmpty();
  const codePath = setupStep.file;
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
  const trigger = await hostStep(page, 'recoveryTrigger');
  const token = await hostStep(page, 'recoveryToken');
  await expect(page.getByTestId('recovery-trigger-command')).toHaveText(trigger.command);
  await expect(page.getByTestId('recovery-token-command')).toHaveText(token.command);
  const tokenPath = token.file;
  writeFileSync(trigger.file, '');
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

  // Restart from Settings, on this daemon of the test's own: it signs everyone
  // out. A wrong password is refused at the step-up and keeps the session; the
  // right one restarts trellisd in place and the page lands on sign-in.
  await page.getByTestId('sidebar').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /daemon/i }).click();
  await settings.getByTestId('restart-trellis-open').click();
  const dialog = page.getByTestId('restart-trellis-dialog');
  await expect(dialog).toBeVisible();
  await dialog.getByTestId('restart-trellis-password').fill('not-the-password');
  await dialog.getByTestId('restart-trellis-confirm').click();
  await expect(dialog.getByTestId('restart-trellis-error')).toBeVisible();
  await expect(page.getByTestId('login-form')).toHaveCount(0);

  const before = await startedAt(page);
  await dialog.getByTestId('restart-trellis-password').fill(RECOVERED);
  await dialog.getByTestId('restart-trellis-confirm').click();
  await expect(page.getByTestId('login-form')).toBeVisible({ timeout: 60_000 });
  expect(await startedAt(page)).not.toBe(before);

  await page.getByTestId('login-username').fill(USERNAME);
  await page.getByTestId('login-password').fill(RECOVERED);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();
});

/** The startedAt the daemon's /__version reports; a restart changes it. */
async function startedAt(page: import('@playwright/test').Page): Promise<string> {
  const response = await page.request.get(new URL('/__version', page.url()).href);
  expect(response.ok()).toBe(true);
  const { startedAt: at } = (await response.json()) as { startedAt?: string };
  expect(at).toBeTruthy();
  return at ?? '';
}

type StepName = 'setupCode' | 'recoveryTrigger' | 'recoveryToken';

/** The host step the daemon reports on its session probe, which the page renders. */
async function hostStep(page: import('@playwright/test').Page, name: StepName) {
  const response = await page.request.get(new URL('/auth/session', page.url()).href);
  expect(response.ok()).toBe(true);
  const step: unknown = (await response.json())[name];
  if (!isHostStep(step)) throw new Error(`the session probe has no ${name} step`);
  return step;
}

async function signOut(page: import('@playwright/test').Page) {
  await page.getByTestId('rail-sign-out').click();
}
