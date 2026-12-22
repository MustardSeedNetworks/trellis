import type { Page } from '@playwright/test';
import { expect, test } from './fixtures';

/**
 * A tab opened before an update still names the previous build's page files,
 * which the daemon no longer has. Opening a page there reloads the tab once,
 * onto the current build; if the file still will not load, the page says Trellis
 * was updated and offers a reload.
 */

const REPORTS_FILE = /\/assets\/ReportsPage-[^/]+\.js$/;
const GONE = { status: 404, contentType: 'text/plain', body: '404 page not found' };

async function openReports(page: Page): Promise<void> {
  await page.goto('/');
  await page.getByTestId('nav-reports').first().click();
  await expect(page).toHaveURL(/\/reports$/);
}

test('a page file missing once reloads into the page', async ({ page }) => {
  let refused = 0;
  await page.route(REPORTS_FILE, async (route) => {
    if (refused === 0) {
      refused++;
      await route.fulfill(GONE);
      return;
    }
    await route.fallback();
  });

  await openReports(page);

  await expect(page.getByTestId('generate-report')).toBeVisible();
  await expect(page.getByTestId('page-load-error')).toHaveCount(0);
  expect(refused).toBe(1);
});

test('a page file that stays missing says Trellis was updated', async ({ page }) => {
  await page.route(REPORTS_FILE, (route) => route.fulfill(GONE));

  await openReports(page);

  await expect(page.getByTestId('page-load-error')).toContainText('Trellis was updated');
  await expect(page.getByTestId('page-load-reload')).toBeVisible();
  // The rest of the app stays up.
  await expect(page.getByTestId('nav-reports').first()).toBeVisible();
});
