import type { Page } from '@playwright/test';
import { E2E_PASSWORD } from './daemons';
import { expect, signInByApi, test } from './fixtures';
import { createSurvey, surveyIdOf, surveyRow, uniqueName } from './helpers';

/**
 * What the daemon does with a session that has lapsed, and with a change that
 * arrives without one. A browser drops a cookie when it expires, so removing
 * the cookie is what the page meets fifteen minutes (access) or a week
 * (refresh) after sign-in.
 *
 * Each test signs in for itself: renewing spends the refresh token, and the
 * worker's stored session would be holding the spent one.
 */
test.use({ storageState: { cookies: [], origins: [] } });

const ACCESS = /trellis_access$/;
const REFRESH = /trellis_refresh$/;

/**
 * Open Surveys and let the page's own reads finish. One still out when a
 * cookie goes would meet the lapsed session before the operator does anything.
 */
async function openSurveys(page: Page): Promise<void> {
  await Promise.all([
    page.waitForResponse('**/ListSurveys'),
    page.waitForResponse('**/GetCaptureCapability'),
    page.goto('/'),
  ]);
}

test.beforeEach(async ({ context }) => {
  await signInByApi(context.request);
});

test('a lapsed access token is renewed under the operator', async ({ page, context }) => {
  await openSurveys(page);
  await context.clearCookies({ name: ACCESS });

  const renewed = page.waitForResponse((r) => r.url().endsWith('/api/v1/auth/refresh'));
  const name = uniqueName('Renewed');
  await page.getByTestId('new-survey-name').fill(name);
  await page.getByTestId('create-survey').click();

  expect((await renewed).ok()).toBe(true);
  await expect(page.getByTestId('survey-detail')).toContainText('Created');
  await expect(await surveyRow(page, name)).toHaveCount(1);
  await expect(page.getByTestId('login-form')).toHaveCount(0);
  expect((await context.cookies()).filter((cookie) => ACCESS.test(cookie.name))).toHaveLength(1);
});

test('a reload renews a lapsed access token, during a renewal too', async ({ page, context }) => {
  await openSurveys(page);
  await context.clearCookies({ name: ACCESS });
  await openSurveys(page);
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible();

  // Reload again before the renewal's answer is in.
  await context.clearCookies({ name: ACCESS });
  const renewing = page.waitForRequest('**/api/v1/auth/refresh');
  await page.getByTestId('new-survey-name').fill(uniqueName('Reloaded'));
  await page.getByTestId('create-survey').click({ noWaitAfter: true });
  await renewing;
  await page.reload();
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible();
  await expect(page.getByTestId('login-form')).toHaveCount(0);
});

test('two tabs that renew one session at the same moment both stay signed in', async ({
  page,
  context,
}) => {
  const tabs = [page, await context.newPage()];
  await Promise.all(tabs.map((tab) => tab.goto('/')));
  for (const tab of tabs) await expect(tab.getByTestId('sidebar-desktop')).toBeVisible();

  // Neither renewal leaves until both tabs have sent one, so both carry the
  // same refresh token and only one of them can be given a session for it.
  const held: (() => void)[] = [];
  await context.route('**/api/v1/auth/refresh', async (route) => {
    await new Promise<void>((go) => {
      held.push(go);
      if (held.length >= tabs.length) for (const release of held) release();
    });
    await route.continue();
  });
  await context.clearCookies({ name: ACCESS });
  await Promise.all(tabs.map((tab) => tab.reload()));
  for (const tab of tabs) await expect(tab.getByTestId('sidebar-desktop')).toBeVisible();
  await context.unroute('**/api/v1/auth/refresh');

  // The session itself survived, not only what the tabs show.
  await page.reload();
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible();
});

test('a tab goes on after another tab renewed the session', async ({ page, context }) => {
  await openSurveys(page);
  const other = await context.newPage();
  await openSurveys(other);

  // The other tab acts first once the access token lapsed, and renews it for both.
  await context.clearCookies({ name: ACCESS });
  const renewed = other.waitForResponse((r) => r.url().endsWith('/api/v1/auth/refresh') && r.ok());
  await other.getByTestId('new-survey-name').fill(uniqueName('Other'));
  await other.getByTestId('create-survey').click();
  await renewed;
  await expect(other.getByTestId('survey-detail')).toContainText('Created');

  const name = uniqueName('This');
  await page.getByTestId('new-survey-name').fill(name);
  await page.getByTestId('create-survey').click();
  await expect(page.getByTestId('survey-detail')).toContainText('Created');
  await expect(await surveyRow(page, name)).toHaveCount(1);
});

test('an account action renews a lapsed session first', async ({ page, context }) => {
  await openSurveys(page);
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /account/i }).click();
  await settings.getByTestId('account-password-change').click();
  await settings.getByTestId('account-current-password').fill(E2E_PASSWORD);
  await settings.getByTestId('account-new-password').fill('too-short');

  await context.clearCookies({ name: ACCESS });
  const answers: number[] = [];
  page.on('response', (r) => {
    if (r.url().endsWith('/api/v1/auth/password')) answers.push(r.status());
  });
  await settings.getByTestId('account-confirm').click();
  // The second answer is about the password the operator chose, not the session.
  await expect.poll(() => answers).toEqual([401, 400]);
  await expect(page.getByTestId('login-form')).toHaveCount(0);
});

test('a renewal the daemon is too busy for says so and keeps the session', async ({
  page,
  context,
}) => {
  await context.clearCookies({ name: ACCESS });
  await context.route('**/api/v1/auth/refresh', (route) =>
    route.fulfill({
      status: 429,
      headers: { 'Retry-After': '1' },
      json: { code: 'rate_limited', message: 'Too many attempts from this address.' },
    }),
  );
  await page.goto('/');
  await expect(page.getByTestId('daemon-fault')).toContainText('Too many attempts');
  await expect(page.getByTestId('login-form')).toHaveCount(0);

  // The gate asks again by itself, five seconds after the last refusal.
  const renewed = page.waitForResponse((r) => r.url().endsWith('/auth/refresh') && r.ok());
  await context.unroute('**/api/v1/auth/refresh');
  await renewed;
  await expect(page.getByTestId('sidebar-desktop')).toBeVisible();
});

test('a reload with a dead session asks for a sign-in and tries no renewal', async ({
  page,
  context,
}) => {
  await openSurveys(page);
  await context.clearCookies({ name: ACCESS });
  const refresh = (await context.cookies()).find((cookie) => REFRESH.test(cookie.name));
  if (!refresh) {
    throw new Error('no refresh cookie to spoil');
  }
  await context.addCookies([{ ...refresh, value: 'not-a-refresh-token' }]);

  let renewals = 0;
  page.on('request', (request) => {
    renewals += request.url().endsWith('/api/v1/auth/refresh') ? 1 : 0;
  });
  await page.reload();
  await expect(page.getByTestId('login-form')).toBeVisible();
  expect(renewals).toBe(0);
});

test('a reload after the session ended under the page tries no renewal', async ({
  page,
  context,
  playwright,
}) => {
  await openSurveys(page);
  // Signed out elsewhere: this browser keeps the cookies of the ended session.
  const elsewhere = await playwright.request.newContext({
    baseURL: test.info().project.use.baseURL,
    ignoreHTTPSErrors: true,
    storageState: await context.storageState(),
  });
  const { csrfToken } = await (await elsewhere.get('/api/v1/auth/session')).json();
  const ended = await elsewhere.post('/api/v1/auth/logout', {
    headers: { 'X-Csrf-Token': csrfToken },
  });
  expect(ended.ok()).toBe(true);
  await elsewhere.dispose();

  await page.getByTestId('new-survey-name').fill(uniqueName('Ended'));
  await page.getByTestId('create-survey').click();
  await expect(page.getByTestId('login-session-expired')).toBeVisible();
  expect((await context.cookies()).some((cookie) => REFRESH.test(cookie.name))).toBe(true);

  let renewals = 0;
  page.on('request', (request) => {
    renewals += request.url().endsWith('/api/v1/auth/refresh') ? 1 : 0;
  });
  await page.reload();
  await expect(page.getByTestId('login-form')).toBeVisible();
  await expect(page.getByTestId('login-session-expired')).toHaveCount(0);
  expect(renewals).toBe(0);
});

test('an expired session returns to sign-in and changes nothing', async ({ page, context }) => {
  await openSurveys(page);
  const name = uniqueName('Expired');
  await page.getByTestId('new-survey-name').fill(name);
  await context.clearCookies({ name: ACCESS });
  await context.clearCookies({ name: REFRESH });
  await page.getByTestId('create-survey').click();

  await expect(page.getByTestId('login-form')).toBeVisible();
  await expect(page.getByTestId('login-session-expired')).toBeVisible();
  await expect(page.getByTestId('sidebar-desktop')).toHaveCount(0);

  await signInByApi(context.request);
  await page.goto('/');
  await expect(await surveyRow(page, name)).toHaveCount(0);
});

test('the daemon refuses a delete with no session or no CSRF token', async ({
  page,
  playwright,
  baseURL,
}) => {
  const name = uniqueName('Guarded');
  await createSurvey(page, name);
  const remove = '/trellis.survey.v1.SurveyService/DeleteSurvey';
  const data = { id: await surveyIdOf(page) };

  // The page's own cookies, without the header only the page can know.
  expect((await page.request.post(remove, { data })).status()).toBe(403);

  const anonymous = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true });
  expect((await anonymous.post(remove, { data })).status()).toBe(401);
  await anonymous.dispose();

  await page.reload();
  await expect(await surveyRow(page, name)).toHaveCount(1);
});
