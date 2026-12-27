import { expect, test } from './fixtures';

const SIBLINGS_ROUTE = '**/api/v1/fleet/siblings';

test.describe('fleet app switcher', () => {
  // The browser has heard of no sibling yet, and the pointer rests on the pages of the
  // expanded rail when the answer comes. Only a collapsed rail waits for it to leave them.
  test('lists a sibling on the first load and opens it on its own port', async ({ page }) => {
    const pointed = Promise.withResolvers<void>();
    await page.route(SIBLINGS_ROUTE, async (route) => {
      await pointed.promise;
      await route.fulfill({
        json: {
          siblings: [{ product: 'stem', displayName: 'Stem', port: 8444, version: 'v1.0.0' }],
        },
      });
    });
    await page.goto('/');
    await page.getByTestId('sidebar-desktop').hover();
    pointed.resolve();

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
