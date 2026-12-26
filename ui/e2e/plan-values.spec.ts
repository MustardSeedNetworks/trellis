import type { Page } from '@playwright/test';
import { expect, test } from './fixtures';
import { createSurvey, uniqueName } from './helpers';

/** The values beside the points of a floor plan: readable at any width, and never on each other (D-TRL-62). */

/** Four points in a row with no room between them, and one on its own; shares of the surface. */
const POINTS = [
  { x: 0.4, y: 0.5 },
  { x: 0.46, y: 0.5 },
  { x: 0.52, y: 0.5 },
  { x: 0.58, y: 0.5 },
  { x: 0.2, y: 0.2 },
];

async function tap(page: Page, point: { x: number; y: number }) {
  const surface = page.getByTestId('capture-surface');
  const box = await surface.boundingBox();
  if (!box) {
    throw new Error('the capture surface has no layout box');
  }
  await surface.click({ position: { x: box.width * point.x, y: box.height * point.y } });
}

/** Each value's drawn text size and box on the screen. */
function drawnValues(page: Page) {
  return page.locator('[data-testid="capture-surface"] text').evaluateAll((texts) =>
    (texts as SVGTextElement[]).map((text) => {
      const { left, right, top, bottom } = text.getBoundingClientRect();
      const size =
        Number.parseFloat(getComputedStyle(text).fontSize) * (text.getScreenCTM()?.a ?? 0);
      return { left, right, top, bottom, size };
    }),
  );
}

for (const width of [390, 1280]) {
  test(`the values on a floor plan are readable at ${width}px`, async ({ page }) => {
    await createSurvey(page, uniqueName('Plan values'));
    await page.getByTestId('survey-start').click();
    const pins = page.getByTestId('capture-pin');
    await expect(page.getByTestId('capture-surface')).toBeEnabled();
    for (const [index, point] of POINTS.entries()) {
      await tap(page, point);
      await expect(pins).toHaveCount(index + 1);
    }
    await page.setViewportSize({ width, height: 844 });

    await expect
      .poll(async () => Math.min(...(await drawnValues(page)).map((value) => value.size)))
      .toBeGreaterThanOrEqual(11);
    const values = await drawnValues(page);
    for (const [index, a] of values.entries()) {
      for (const b of values.slice(index + 1)) {
        const apart =
          a.right <= b.left || b.right <= a.left || a.bottom <= b.top || b.bottom <= a.top;
        expect(apart, JSON.stringify([a, b])).toBe(true);
      }
    }

    let samples = 0;
    page.on('request', (request) => {
      if (request.url().endsWith('/CapturePoint')) {
        samples += 1;
      }
    });
    const second = pins.nth(1).locator('text');
    const third = pins.nth(2).locator('text');
    await expect(second).toHaveCount(0);
    await tap(page, { x: 0.46, y: 0.5 });
    await expect(second).toBeVisible();

    // The third point is 48 of the surface's 800 units to the right.
    await expect(third).toHaveCount(0);
    for (let step = 0; step < 5; step += 1) {
      await page.keyboard.press('ArrowRight');
    }
    await expect(third).toBeVisible();
    expect(samples, 'reading a value took a sample').toBe(0);

    // Its value is on the screen now, so a tap there samples again.
    await tap(page, { x: 0.52, y: 0.5 });
    await expect(pins).toHaveCount(POINTS.length + 1);
    expect(samples).toBe(1);
  });
}
