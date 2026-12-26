import { test as anonymous } from '@playwright/test';
import { expect, test } from './fixtures';
import { createSurvey, uniqueName } from './helpers';

/**
 * Every failed action says what happened, the next step and the request ID
 * that finds the cause in the daemon's log, inline beside the action
 * (roots ADR 0006).
 *
 * The lifecycle case is a real daemon refusal: it is the proof that the
 * Msn-Error header the daemon sets reaches the browser's ConnectError. The
 * capture-permission case is routed, because the e2e radio cannot be denied
 * by the OS; the daemon's side of it has Go tests. The sign-in cases are
 * routed too: a daemon cannot be made to fail its account store on cue.
 */

test('a refused survey change stays beside the buttons with its next step and request ID', async ({
  page,
}) => {
  const name = uniqueName('Raced');
  await createSurvey(page, name);

  // Another client starts the survey this page still shows as created.
  const session = (await (await page.request.get('/api/v1/auth/session')).json()) as {
    csrfToken: string;
  };
  const rpc = (method: string, data: object) =>
    page.request.post(`/trellis.survey.v1.SurveyService/${method}`, {
      data,
      headers: { 'X-CSRF-Token': session.csrfToken },
    });
  const listed = (await (await rpc('ListSurveys', {})).json()) as {
    surveys: { id: string; name: string }[];
  };
  const id = listed.surveys.find((survey) => survey.name === name)?.id;
  expect(id).toBeDefined();
  expect((await rpc('StartSurvey', { id })).ok()).toBe(true);

  await page.getByTestId('survey-start').click();

  const failure = page.getByTestId('survey-lifecycle-error');
  await expect(failure).toBeVisible();
  await expect(failure).toContainText('The survey is already in progress.');
  await expect(failure).not.toContainText('[already_exists]');
  await expect(failure.getByTestId('action-error-hint')).toContainText('keep walking');
  await expect(failure.getByTestId('action-error-request-id')).toHaveText(/^[A-Z2-7]{26}$/);
  // That it stays (not a toast) is SurveyLifecycle.test.tsx's, on a fake clock.

  // The daemon's code comes with it, so the same refusal follows the page's language.
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await page.getByTestId('language-switcher').selectOption('es');
  await expect(failure).toContainText('El recorrido ya está en curso.');
  await expect(failure.getByTestId('action-error-hint')).toContainText('siga con el recorrido');
});

test('a denied capture names the OS setting to change', async ({ page }) => {
  await createSurvey(page, uniqueName('Denied'));
  await page.getByTestId('survey-start').click();

  await page.route('**/trellis.survey.v1.SurveyService/CapturePoint', (route) =>
    route.fulfill({
      status: 403,
      contentType: 'application/json',
      headers: {
        'Msn-Error': encodeURIComponent(
          JSON.stringify({
            code: 'permission_denied',
            hint: 'Enable Trellis in System Settings > Privacy & Security > Location Services.',
            requestId: 'E2EDENIEDCAPTURE0000000000',
          }),
        ),
      },
      body: JSON.stringify({
        code: 'permission_denied',
        message: 'The operating system has not allowed Trellis to read Wi-Fi network names.',
      }),
    }),
  );

  const surface = page.getByTestId('capture-surface');
  await expect(surface).toBeEnabled();
  await surface.click({ position: { x: 40, y: 40 } });

  const failure = page.getByTestId('capture-error');
  await expect(failure).toContainText('has not allowed Trellis to read Wi-Fi network names');
  await expect(failure.getByTestId('action-error-hint')).toContainText('Location Services');
  await expect(failure.getByTestId('action-error-request-id')).toHaveText(
    'E2EDENIEDCAPTURE0000000000',
  );
});

anonymous.describe('signing in', () => {
  anonymous.use({ storageState: { cookies: [], origins: [] } });

  anonymous(
    'a daemon that answers with a fault is not reported as unreachable',
    async ({ page }) => {
      await page.route('**/api/v1/auth/session', (route) =>
        route.fulfill({
          status: 500,
          contentType: 'application/json',
          headers: { 'X-Request-ID': 'E2ESESSIONFAULT00000000000' },
          body: JSON.stringify({
            code: 'internal',
            message: 'The daemon could not read its account store.',
            hint: 'Check trellisd.log for the line with this request ID: /logs/trellisd.log',
            requestId: 'E2ESESSIONFAULT00000000000',
          }),
        }),
      );
      await page.goto('/');

      const fault = page.getByTestId('daemon-fault');
      await expect(fault).toContainText('The daemon answered with an error.');
      await expect(fault).toContainText('could not read its account store');
      await expect(fault.getByTestId('action-error-hint')).toContainText('trellisd.log');
      await expect(fault.getByTestId('action-error-request-id')).toHaveText(
        'E2ESESSIONFAULT00000000000',
      );
      await expect(page.getByTestId('daemon-unreachable')).toHaveCount(0);
    },
  );

  anonymous('a daemon that does not answer is reported as unreachable', async ({ page }) => {
    await page.route('**/api/v1/auth/session', (route) => route.abort('connectionrefused'));
    await page.goto('/');

    await expect(page.getByTestId('daemon-unreachable')).toBeVisible();
    await expect(page.getByTestId('daemon-fault')).toHaveCount(0);
  });

  anonymous(
    'a sign-in the daemon fails says so, and one with no answer says the daemon is unreachable',
    async ({ page }) => {
      await page.goto('/');
      await expect(page.getByTestId('login-form')).toBeVisible();
      await page.getByTestId('login-username').fill('surveyor');
      await page.getByTestId('login-password').fill('not-checked-here');

      await page.route('**/api/v1/auth/login', (route) =>
        route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({
            code: 'internal',
            message: 'The daemon could not start a session.',
            hint: 'Check the trellisd output for the line with this request ID.',
            requestId: 'E2ELOGINFAULT0000000000000',
          }),
        }),
      );
      await page.getByTestId('login-submit').click();
      const error = page.getByTestId('login-error');
      // The daemon's English sentence is reworded by its code, in the operator's language.
      await expect(error).toContainText('The daemon could not complete the sign-in.');
      await expect(error).toContainText(
        'Look in the daemon log for the line with the request ID shown here.',
      );
      await expect(error).not.toContainText('reach');
      // The shared sign-in form shows one sentence, so the request ID that
      // finds the log line is in it.
      await expect(error).toContainText('E2ELOGINFAULT0000000000000');

      await page.unroute('**/api/v1/auth/login');
      await page.route('**/api/v1/auth/login', (route) => route.abort('connectionrefused'));
      await page.getByTestId('login-password').fill('not-checked-here');
      await page.getByTestId('login-submit').click();
      await expect(error).toContainText('Could not reach the Trellis daemon.');
      await expect(error).not.toContainText('E2ELOGINFAULT0000000000000');
    },
  );
});
