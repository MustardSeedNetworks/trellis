import { existsSync, mkdirSync, readFileSync, rmdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import {
  isRecoveryStatus,
  isSetupStatus,
  type RecoveryStatus,
  type SetupStatus,
} from '@mustardseednetworks/auth-ui/firstrun';
import { expect, test } from '@playwright/test';
import { FIRST_RUN_PORTS } from './daemons';
import { nextCode } from './totp';

/**
 * First run and recovery, end to end, against a daemon nobody has claimed.
 *
 * Each browser gets its own unclaimed daemon (playwright.config.ts): claiming
 * is one-shot. The page shows the exact command that reads the setup code on
 * the host; the test checks it is the one the daemon's setup status reported
 * (the fleet's /api/v1 first-run contract) and reads the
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
const CHANGED = `${crypto.randomUUID()}-Cc3`;
const RECOVERED = `${crypto.randomUUID()}-Bb2`;

test('claims a fresh daemon with the setup code, enrols an authenticator app, signs in with a code, and recovers a lost password', async ({
  page,
}, testInfo) => {
  const port = FIRST_RUN_PORTS[testInfo.project.name as keyof typeof FIRST_RUN_PORTS];
  test.skip(port === undefined, 'no unclaimed daemon for this project');
  // The installer's first-run link carries the code in the fragment. This one
  // is wrong, so the refusal also proves the field comes back.
  await page.goto(`https://127.0.0.1:${port}/setup#code=WRONG-CODE`);

  // An unclaimed daemon shows setup, never the app and never a sign-in form.
  await expect(page.getByTestId('setup-wizard')).toBeVisible();
  await expect(page.getByTestId('page-header-title')).toHaveCount(0);
  // The code left the address bar and history as soon as the page read it.
  expect(new URL(page.url()).hash).toBe('');
  const setup = await setupStatus(page);
  const setupStep = setup.setupCodeStep;
  if (!setup.needsSetup || !setupStep || !setup.expiresAt) {
    throw new Error(`an unclaimed daemon's setup status is incomplete: ${JSON.stringify(setup)}`);
  }
  // The link's code fills nothing to type.
  await expect(page.getByTestId('setup-code')).toHaveCount(0);
  await expect(page.getByTestId('setup-username')).toHaveValue('admin');
  const codePath = setupStep.file;
  const code = readFileSync(codePath, 'utf8').trim();

  await page.getByTestId('setup-username').fill(USERNAME);
  await page.getByTestId('setup-password').fill(PASSWORD);
  await page.getByTestId('setup-account-continue').click();
  // Updates start on, the fleet default; the operator sees the choice before it is sent.
  await expect(page.getByTestId('setup-updates-on')).toBeChecked();
  await page.getByTestId('setup-submit').click();

  // A wrong code is refused and goes back to the account step, now with the
  // field and the command that reads the right one.
  await expect(page.getByTestId('setup-code')).toBeVisible();
  await expect(page.getByTestId('setup-code-step')).toContainText(setupStep.command);
  await page.getByTestId('setup-code').fill(code);
  await page.getByTestId('setup-account-continue').click();

  // A fault of the daemon's own, here a folder where the update choice goes: its answer
  // reaches the page as the page's own words, with the ID of the log line.
  const inTheWay = join(dirname(dirname(codePath)), 'update.json');
  mkdirSync(inTheWay);
  const failing = page.waitForResponse('**/api/v1/setup/complete');
  await page.getByTestId('setup-submit').click();
  const fault = await failing;
  expect(fault.status()).toBe(500);
  const { requestId, text } = await fault.json();
  expect(text).toEqual({ code: 'internal_fault', values: { request: requestId } });
  await expect(page.getByTestId('setup-error')).toContainText(`request_id=${requestId}`);
  await expect(page.getByTestId('setup-error')).toContainText('internal fault');
  rmdirSync(inTheWay);

  await page.getByTestId('setup-submit').click();

  // The claim signed the browser in. The authenticator app is set up with the
  // password typed for the claim (it buys the step-up), so nothing is asked
  // again: the key the daemon generated is shown, and the app's first code
  // saves it.
  await page.getByTestId('setup-totp-start').click();
  const secret = (await page.getByTestId('setup-totp-secret').textContent())?.trim() ?? '';
  expect(secret).toMatch(/^[A-Z2-7]+$/);
  const enrolled = await nextCode(secret);
  await page.getByTestId('setup-totp-code').fill(enrolled.code);
  await page.getByTestId('setup-totp-confirm').click();
  await page.getByTestId('setup-secure-continue').click();

  // The wizard ends on this host's readiness, read from the daemon's report.
  const capture = page.locator('[data-testid="setup-readiness-item"][data-item-id="capture"]');
  await expect(capture).toBeVisible();
  await expect(
    page.locator('[data-testid="setup-readiness-item"][data-item-id="iperf3"]'),
  ).toBeVisible();
  await page.getByTestId('setup-readiness-continue').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();
  // The link's page is the app once the daemon is claimed.
  expect(new URL(page.url()).pathname).toBe('/');
  expect(existsSync(codePath), 'the spent setup code file is still on disk').toBe(false);
  // A claimed daemon names nobody to anyone.
  expect(await setupStatus(page)).toEqual({ needsSetup: false });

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

  // The right password is not enough with an authenticator app: the code
  // step follows. A wrong code spends the challenge (one password buys one
  // guess), so the form goes back to the password; the app's code then
  // completes the sign-in.
  await page.getByTestId('login-password').fill(PASSWORD);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('login-totp-code')).toBeVisible();
  await expect(page.getByTestId('page-header-title')).toHaveCount(0);
  const signInCode = (await nextCode(secret, enrolled.step)).code;
  await page.getByTestId('login-totp-code').fill(signInCode === '000000' ? '111111' : '000000');
  await page.getByTestId('login-totp-submit').click();
  await expect(page.getByTestId('login-error')).toBeVisible();
  await page.getByTestId('login-password').fill(PASSWORD);
  await page.getByTestId('login-submit').click();
  await page.getByTestId('login-totp-code').fill(signInCode);
  await page.getByTestId('login-totp-submit').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();

  // Settings > Account shows the authenticator app as on, and changes the
  // password. The change replaces this session, and the next RPC carries the
  // new session's CSRF token: the daemon's settings still load.
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /account/i }).click();
  await expect(settings.getByTestId('account-totp-remove')).toBeVisible();
  await settings.getByTestId('account-password-change').click();
  await settings.getByTestId('account-current-password').fill(PASSWORD);
  await settings.getByTestId('account-new-password').fill(CHANGED);
  await settings.getByTestId('account-confirm').click();
  // Checking the current password and hashing the new one are two Argon2
  // derivations of 64 MiB each, behind the same caps as sign-in.
  await expect(settings.getByTestId('account-success')).toBeVisible({ timeout: 30_000 });
  await settings.getByRole('tab', { name: /daemon/i }).click();
  await expect(settings.getByTestId('settings-daemon')).toContainText(`127.0.0.1:${port}`);
  await page.keyboard.press('Escape');

  // Recovery: ask for a token by creating the trigger file on the host, read
  // the token the daemon writes, and set a new password.
  await signOut(page);
  await page.getByTestId('login-forgot').click();
  const trigger = (await recoveryStatus(page)).triggerStep;
  if (!trigger) throw new Error('the recovery status has no trigger step');
  await expect(page.getByTestId('recovery-trigger-command')).toContainText(trigger.command);
  writeFileSync(trigger.file, '');
  // The open form keeps asking, which is what makes the daemon notice the
  // trigger; the token's step and expiry then appear on it.
  await expect(page.getByTestId('recovery-token-command')).toBeVisible({ timeout: 15_000 });
  await expect(page.getByTestId('recovery-token-expires')).toBeVisible();
  const active = await recoveryStatus(page);
  if (!active.active || !active.tokenStep) {
    throw new Error(`no recovery token after the trigger: ${JSON.stringify(active)}`);
  }
  await expect(page.getByTestId('recovery-token-command')).toContainText(active.tokenStep.command);
  const tokenPath = active.tokenStep.file;
  await page.getByTestId('recovery-token').fill(readFileSync(tokenPath, 'utf8').trim());
  await page.getByTestId('recovery-password').fill(RECOVERED);
  await page.getByTestId('recovery-submit').click();
  await expect(page.getByTestId('recovery-done')).toBeVisible();
  await page.getByTestId('recovery-sign-in').click();
  await expect(page.getByTestId('login-recovered')).toBeVisible();

  await page.getByTestId('login-username').fill(USERNAME);
  await page.getByTestId('login-password').fill(CHANGED);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('login-error')).toBeVisible();

  // Recovery cleared the authenticator app: the new password alone signs in.
  await page.getByTestId('login-password').fill(RECOVERED);
  await page.getByTestId('login-submit').click();
  await expect(page.getByTestId('page-header-title')).toBeVisible();

  // Restart from Settings, on this daemon of the test's own: it signs everyone
  // out. A wrong password is refused at the step-up and keeps the session; the
  // right one restarts trellisd in place and the page lands on sign-in.
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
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

/** The daemon's setup status, which the setup page renders. */
async function setupStatus(page: import('@playwright/test').Page): Promise<SetupStatus> {
  const response = await page.request.get(new URL('/api/v1/setup/status', page.url()).href);
  expect(response.ok()).toBe(true);
  const status: unknown = await response.json();
  if (!isSetupStatus(status)) throw new Error(`not a setup status: ${JSON.stringify(status)}`);
  return status;
}

/** The daemon's recovery status, which the recovery form renders. */
async function recoveryStatus(page: import('@playwright/test').Page): Promise<RecoveryStatus> {
  const response = await page.request.get(new URL('/api/v1/recovery/status', page.url()).href);
  expect(response.ok()).toBe(true);
  const status: unknown = await response.json();
  if (!isRecoveryStatus(status))
    throw new Error(`not a recovery status: ${JSON.stringify(status)}`);
  return status;
}

async function signOut(page: import('@playwright/test').Page) {
  await page.getByTestId('rail-sign-out').click();
}
