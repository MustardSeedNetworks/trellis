import {
  findHorizontalOverflow,
  measureHeaderFootprint,
} from '@mustardseednetworks/ui-shared/e2e/density';
import type { Page } from '@playwright/test';
import { expect, test } from './fixtures';

/**
 * Desktop clarity and density (UI-TRL-13, trellis#515).
 *
 * The desktop counterpart to `phone.spec.ts`. That file establishes the shape
 * of the assertion for this shell and the reason for it: trellis is `h-screen`
 * with `overflow-hidden` on `<main>`, so an over-wide child is CLIPPED rather
 * than scrolled and `document.documentElement.scrollWidth` reads exactly the
 * viewport width on the defect. Every measurement here is therefore PER
 * ELEMENT, never on the document — the same finding the fleet recorded as
 * UI-FLEET-2 finding 1, where trellis's own UI-TRL-2 acceptance was vacuous
 * for this reason.
 *
 * Two properties, both ratchets:
 *
 *   1. Content fits its container at 1280 and 1440 px.
 *   2. The page header's own footprint stays inside the budget the density
 *      pass left it, so a later change that loosens the page fails instead of
 *      drifting.
 */

const DESKTOP_WIDTHS = [1280, 1440] as const;
const VIEWPORT_HEIGHT = 900;

/** Every route the rail offers, with what must be on screen before measuring. */
const ROUTES: readonly { path: string; ready?: string }[] = [
  { path: '/' },
  { path: '/coverage' },
  { path: '/live', ready: 'neighbour-row' },
  { path: '/reports' },
  { path: '/health', ready: 'health-check' },
];

/**
 * Ceiling measured at 1440×900. The UI-TRL-13 density pass took every route's
 * page header from 83 px to 76 px, the fleet's kicker + 24 px title + one-line
 * subtitle. The shared `PageHeader` (UI-TRL-19) adds the breadcrumb row the
 * owner asked for on every page (msn-owner-decisions §25), which is one 20 px
 * line and 4 px beneath it: 76 + 24 + 4 = 104 px, and that is what every route
 * measures. A ratchet at the shared header's own footprint — tightening is
 * welcome, loosening needs a reason.
 */
const MAX_PAGE_HEADER_FOOTPRINT_PX = 104;

async function gotoRoute(page: Page, route: (typeof ROUTES)[number]): Promise<void> {
  await page.goto(route.path);
  await expect(page.getByTestId('page-header-title')).toBeVisible();
  if (route.ready) {
    await expect(page.getByTestId(route.ready).first()).toBeVisible();
  }
}

test.describe('desktop clarity and density', () => {
  for (const width of DESKTOP_WIDTHS) {
    test(`content fits its container at ${width}px on every route`, async ({ page }) => {
      await page.setViewportSize({ width, height: VIEWPORT_HEIGHT });

      const offenders: string[] = [];
      for (const route of ROUTES) {
        await gotoRoute(page, route);

        for (const overflow of await findHorizontalOverflow(page)) {
          offenders.push(
            `${route.path} → ${overflow.selector} (content ${overflow.scrollWidth}px in ${overflow.clientWidth}px)`,
          );
        }
      }

      expect(
        offenders,
        `no element may scroll sideways at ${width}px without data-phone-width-exempt`,
      ).toEqual([]);
    });
  }

  test('page chrome stays within its density budget at 1440px', async ({ page }, testInfo) => {
    await page.setViewportSize({ width: 1440, height: VIEWPORT_HEIGHT });

    const measured: Record<string, number> = {};
    const tooTall: string[] = [];

    for (const route of ROUTES) {
      await gotoRoute(page, route);

      // The ceiling includes the breadcrumb trail, so none is subtracted.
      const height = await measureHeaderFootprint(page);

      measured[route.path] = height;
      expect(height, `${route.path} should render a page header`).toBeGreaterThan(0);
      if (height > MAX_PAGE_HEADER_FOOTPRINT_PX) {
        tooTall.push(`${route.path} → page header ${height}px`);
      }
    }

    await testInfo.attach('density-1440.json', {
      body: JSON.stringify(measured, null, 2),
      contentType: 'application/json',
    });

    expect(
      tooTall,
      `page header must stay within ${MAX_PAGE_HEADER_FOOTPRINT_PX}px (UI-TRL-13 ratchet)`,
    ).toEqual([]);
  });
});
