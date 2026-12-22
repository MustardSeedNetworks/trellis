import { expect, test } from './fixtures';

// WebKit cancels a page's requests the moment it starts loading the document
// that replaces it, and the page stays on screen until that one answers
// (trellis#1418). What was cancelled must not be shown as a failure meanwhile.
test('a page still loading shows no failure while the browser leaves it', async ({ page }) => {
  let release = () => {};
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route(/\/assets\/CoveragePage/, async (route) => {
    await held;
    await route.abort().catch(() => {});
  });
  // Recorded by the page and read after it is gone: a locator waits for the
  // pending navigation to end, and so never sees the page being left.
  await page.addInitScript(() => {
    new MutationObserver(() => {
      if (document.querySelector('[data-testid$="error-boundary-fallback"]')) {
        sessionStorage.setItem('failure-shown', location.pathname);
      }
    }).observe(document, { childList: true, subtree: true });
  });
  await page.goto('/coverage', { waitUntil: 'commit' });
  await expect(page.getByTestId('page-frame')).toBeVisible();

  let answer = () => {};
  const answered = new Promise<void>((resolve) => {
    answer = resolve;
  });
  await page.route(/\/live$/, async (route) => {
    await answered;
    await route.continue();
  });
  const asked = page.waitForRequest(/\/live$/);
  await page.evaluate(() => {
    window.location.href = '/live';
  });
  await asked;
  // Chromium cancels nothing until the new document commits, so the chunk is
  // failed here in both browsers.
  release();
  // The error screen used to appear within milliseconds.
  await page.waitForTimeout(500);
  await page.unrouteAll({ behavior: 'ignoreErrors' });
  answer();
  await expect(page).toHaveURL(/\/live$/);
  await expect(page.getByTestId('neighbour-row').first()).toBeVisible();
  expect(await page.evaluate(() => sessionStorage.getItem('failure-shown'))).toBeNull();
});
