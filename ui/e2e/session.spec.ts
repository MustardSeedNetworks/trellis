import type { Page } from '@playwright/test';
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

test('an expired session returns to sign-in and changes nothing', async ({ page, context }) => {
  await openSurveys(page);
  const name = uniqueName('Expired');
  await page.getByTestId('new-survey-name').fill(name);
  await context.clearCookies({ name: ACCESS });
  await context.clearCookies({ name: REFRESH });
  await page.getByTestId('create-survey').click();

  await expect(page.getByTestId('login-form')).toBeVisible();
  await expect(page.getByTestId('login-session-expired')).toBeVisible();
  await expect(page.getByTestId('sidebar')).toHaveCount(0);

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
