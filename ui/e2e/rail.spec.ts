import { expect, test } from './fixtures';

/**
 * The rail the owner approved on 2026-11-30: four destinations and no group
 * headers, because no group has two items. Import is an action on Surveys, so
 * its old route is not a page. The rail itself is hidden below lg; the phone
 * drawer holds the same entries and is covered by the unit tests.
 */
test.use({ viewport: { width: 1280, height: 900 } });

test('the rail lists Surveys, Coverage, Live scan and Reports, with no group headers', async ({
  page,
}) => {
  await page.goto('/');
  const rail = page.getByTestId('sidebar');
  const links = rail.getByRole('navigation').getByRole('link');

  await expect(links).toHaveText(['Surveys', 'Coverage', 'Live scan', 'Reports']);
  await expect(page.getByTestId('nav-import')).toHaveCount(0);
  for (const retired of ['Capture', 'Analysis', 'Deliver']) {
    await expect(rail.getByText(retired, { exact: true })).toHaveCount(0);
  }
});

test('Live scan opens the page of that name', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('nav-live').click();

  await expect(page.getByTestId('page-header-title')).toHaveText('Live scan');
  await expect(page).toHaveTitle('Live scan · Trellis');
});

test('the old Import route is not a page', async ({ page }) => {
  await page.goto('/import');

  await expect(page.getByTestId('not-found')).toBeVisible();
});
