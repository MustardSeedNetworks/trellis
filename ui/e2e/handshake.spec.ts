import { expect, test } from './fixtures';

/**
 * The daemon/UI handshake.
 *
 * Not "does React render" -- the unit suite covers that. These assert that
 * trellisd serves the embedded build and that the app reaches it, which is the
 * seam trellis's heatmap defects lived in and which no unit test can see.
 */

test('serves the embedded UI and renders the survey page', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByTestId('page-header-title')).toBeVisible();
});

test('__version reports real build metadata, not placeholders', async ({ request }) => {
  const response = await request.get('/__version');
  expect(response.status()).toBe(200);

  const body = (await response.json()) as Record<string, string>;

  // The Universal Build Contract's point is that these are injected at build
  // time. Asserting the keys exist would pass on a binary built outside the
  // make pipeline, which is the exact failure the contract exists to catch --
  // so assert they are populated and not the "unknown" fallback.
  for (const key of ['version', 'commit', 'buildTime'] as const) {
    expect(body[key], `${key} missing from /__version`).toBeTruthy();
    expect(body[key], `${key} is the unbuilt placeholder`).not.toBe('unknown');
  }

  // uiBuildHash has no VCS fallback: it is "unknown" unless the Makefile
  // recipe injected the md5 of internal/api/ui. This is the one field that
  // proves the daemon was built through the pipeline with the UI embedded.
  expect(body.uiBuildHash, 'uiBuildHash is not the md5 the Makefile injects').toMatch(
    /^[0-9a-f]{32}$/,
  );
});

test('navigates to every built page, and says so when a path is not one', async ({ page }) => {
  // Every rail entry now has a page, so these are the rail. A regression that
  // dropped one from the registry would still render *something* — the Not
  // Found panel — so assert the page header rather than merely that the route
  // resolved.
  for (const path of ['/', '/coverage', '/live', '/reports', '/health']) {
    await page.goto(path);
    await expect(page.getByTestId('page-header-title'), `no page header at ${path}`).toBeVisible();
  }

  // And the other half: a mistyped address is a mistake, not a feature on its
  // way. This used to render the same "not built yet" panel as three rail
  // items that had no page behind them. /import was a page until Import became
  // an action on Surveys.
  for (const path of ['/interferance', '/import']) {
    await page.goto(path);
    await expect(page.getByTestId('not-found'), `${path} is a page`).toBeVisible();
  }
});
