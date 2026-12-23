import { axeViolations, keyboardReport } from '@mustardseednetworks/ui-shared/e2e/a11y';
import { disableAnimations } from '@mustardseednetworks/ui-shared/e2e/auth';
import { findHorizontalOverflow } from '@mustardseednetworks/ui-shared/e2e/density';
import type { Page } from '@playwright/test';
import axe from 'axe-core';
import { expect, test } from './fixtures';

/**
 * Every page passes WCAG 2.2 AA in a real browser (FR-A11Y): axe with contrast
 * in both themes, a layout that holds at 200% zoom, and every control reached
 * by Tab with a visible focus ring. Storybook checks each component alone;
 * this checks the pages an operator uses, assembled.
 */

const ROUTES: readonly { path: string; ready?: string }[] = [
  { path: '/' },
  { path: '/coverage' },
  { path: '/live', ready: 'neighbour-row' },
  { path: '/reports' },
];

test.beforeEach(async ({ page }) => {
  await disableAnimations(page);
  await page.addInitScript({ content: axe.source });
});

async function gotoRoute(page: Page, route: (typeof ROUTES)[number]): Promise<void> {
  // The pages without a `ready` row draw their controls once the surveys are
  // listed; checked before that, a control can arrive behind the Tab walk.
  const listed = route.ready
    ? null
    : page.waitForResponse((response) => response.url().endsWith('/ListSurveys'));
  await page.goto(route.path);
  await expect(page.getByTestId('page-header-title')).toBeVisible();
  if (route.ready) {
    await expect(page.getByTestId(route.ready).first()).toBeVisible();
  }
  await (await listed)?.finished();
}

for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(`${colorScheme} theme`, () => {
    test.use({ colorScheme });

    for (const route of ROUTES) {
      test(`${route.path} has no axe violations`, async ({ page }) => {
        await gotoRoute(page, route);
        expect(await axeViolations(page)).toEqual([]);
      });
    }

    test('the settings and help drawers have no axe violations', async ({ page }) => {
      await gotoRoute(page, { path: '/' });
      await page.getByTestId('rail-settings').click();
      const drawer = page.getByTestId('settings-drawer');
      await expect(drawer).toBeVisible();
      for (const tab of await drawer.getByRole('tab').all()) {
        await tab.click();
        expect(await axeViolations(page), (await tab.textContent()) ?? undefined).toEqual([]);
      }
      await page.keyboard.press('Escape');
      await expect(drawer).toBeHidden();
      await page.getByTestId('page-header-help-button').click();
      await expect(page.getByTestId('page-help-drawer')).toBeVisible();
      expect(await axeViolations(page)).toEqual([]);
    });

    test.describe('signed out', () => {
      test.use({ storageState: { cookies: [], origins: [] } });

      test('the sign-in page has no axe violations', async ({ page }) => {
        await page.goto('/');
        await expect(page.getByTestId('login-form')).toBeVisible();
        expect(await axeViolations(page)).toEqual([]);
      });
    });
  });
}

test.describe('200% zoom', () => {
  // Browser zoom halves the CSS viewport: this is a 1280×800 window at 200%.
  test.use({ viewport: { width: 640, height: 400 } });

  for (const route of ROUTES) {
    test(`${route.path} clips nothing`, async ({ page }) => {
      await gotoRoute(page, route);
      expect(await findHorizontalOverflow(page)).toEqual([]);
    });
  }
});

test.describe('keyboard', () => {
  test.skip(({ browserName }) => browserName === 'webkit', 'Safari tabs to links only by setting');

  for (const route of ROUTES) {
    test(`${route.path} reaches every control with a visible focus ring`, async ({ page }) => {
      await gotoRoute(page, route);
      const { reached, ...problems } = await keyboardReport(page);
      expect(problems).toEqual({ withoutRing: [], unreached: [] });
      expect(reached).toBeGreaterThan(5);
    });
  }
});
