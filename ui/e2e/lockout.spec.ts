import { expect, type Page, test } from '@playwright/test';
import { E2E_PASSWORD, E2E_USERNAME, LOCKOUT_PORT } from './daemons';

/**
 * Five wrong passwords close password sign-in, on a daemon of the spec's own:
 * the lock lasts a quarter hour and covers the whole daemon. The two browsers
 * cannot share it, and what is under test is the daemon, so one runs it.
 */
const ORIGIN = `https://127.0.0.1:${LOCKOUT_PORT}`;
const ATTEMPTS = 5;

test.skip(({ browserName }) => browserName !== 'chromium', 'one daemon, locked once');

async function submit(page: Page, password: string): Promise<number> {
  await page.getByTestId('login-username').fill(E2E_USERNAME);
  await page.getByTestId('login-password').fill(password);
  const answer = page.waitForResponse((r) => r.url().endsWith('/api/v1/auth/login'));
  await page.getByTestId('login-submit').click();
  return (await answer).status();
}

test('five wrong passwords refuse the right one and leave open sessions alone', async ({
  page,
  browser,
}) => {
  await page.goto(ORIGIN);
  expect(await submit(page, E2E_PASSWORD)).toBe(200);
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible();

  const intruder = await browser.newContext({ ignoreHTTPSErrors: true });
  const form = await intruder.newPage();
  await form.goto(ORIGIN);
  for (let attempt = 1; attempt <= ATTEMPTS; attempt++) {
    expect(await submit(form, `wrong-password-${attempt}`)).toBe(401);
    await expect(form.getByTestId('login-error')).toContainText(
      'Repeated failures lock sign-in for a while.',
    );
  }

  expect(await submit(form, E2E_PASSWORD)).toBe(429);
  await expect(form.getByTestId('login-error')).toContainText(/\d+/);
  await expect(form.getByTestId('login-form')).toBeVisible();
  await form.reload();
  await expect(form.getByTestId('login-form')).toBeVisible();
  await intruder.close();

  // The operator who was already in keeps working.
  await page.reload();
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible();
});
