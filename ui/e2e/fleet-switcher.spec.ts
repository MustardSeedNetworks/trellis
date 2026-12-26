import { expect, test } from './fixtures';

const SIBLINGS_ROUTE = '**/api/v1/fleet/siblings';

test.describe('fleet app switcher', () => {
  test('lists a running sibling and opens it on its own port', async ({ page }) => {
    await page.route(SIBLINGS_ROUTE, (route) =>
      route.fulfill({
        json: {
          siblings: [{ product: 'stem', displayName: 'Stem', port: 8444, version: 'v1.0.0' }],
        },
      }),
    );
    await page.goto('/');
    // The rail draws what an earlier page load heard, so that no button moves.
    await expect
      .poll(() => page.evaluate(() => localStorage.getItem('msn-fleet-siblings')))
      .toContain('stem');
    await page.reload();

    await page.getByTestId('rail-apps').click();
    const stem = page.getByTestId('rail-apps-stem');
    const hostname = new URL(page.url()).hostname;
    await expect(stem).toHaveAttribute('href', `https://${hostname}:8444/`);
    await expect(stem).toHaveAttribute('target', '_blank');
  });

  test('draws nothing when no sibling runs', async ({ page }) => {
    await page.route(SIBLINGS_ROUTE, (route) => route.fulfill({ json: { siblings: [] } }));
    await page.goto('/');

    await expect(page.getByTestId('page-header-title')).toBeVisible();
    await expect(page.getByTestId('rail-apps')).toHaveCount(0);
  });
});
