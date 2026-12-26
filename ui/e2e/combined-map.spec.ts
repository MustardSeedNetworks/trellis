import { axeViolations } from '@mustardseednetworks/ui-shared/e2e/a11y';
import { disableAnimations } from '@mustardseednetworks/ui-shared/e2e/auth';
import type { Page } from '@playwright/test';
import axe from 'axe-core';
import { expect, test } from './fixtures';
import { createSurvey, surveyRow, uniqueName, uploadScaledPlan, walkThreePoints } from './helpers';

/**
 * Two walks of one floor on one map: the floor is walked again on its own
 * plan, the walks are combined, and the map is a thing of its own that the
 * page can open, change and delete without touching the walks.
 */

/** Walks a floor twice, on one plan. Leaves the second survey selected. */
async function walkTwice(page: Page) {
  const name = uniqueName('Twice');
  await createSurvey(page, name);
  await uploadScaledPlan(page);
  await walkThreePoints(page);
  await page.getByTestId('survey-complete').click();

  await page.getByRole('button', { name: 'Walk again' }).click();
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByLabel('Name of the new survey')).toHaveValue(`${name}, walked again`);
  await page.keyboard.press('Enter');
  await expect(dialog).toBeHidden();
  const detail = page.getByTestId('survey-detail');
  await expect(detail).toContainText(`${name}, walked again`);
  await expect(page.getByTestId('floor-plan-status')).toContainText('0.025 m per pixel');
  await walkThreePoints(page);
  return name;
}

/** Combines the two walks from the Coverage page and returns the map's name. */
async function combine(page: Page, name: string) {
  const map = uniqueName('Map');
  await page.getByTestId('plot-coverage').click();
  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  await page.getByTestId('combine-open').click();
  // Other tests walk the same plan, so the list holds their walks too.
  const walk = (survey: string) =>
    page.getByRole('dialog').getByRole('checkbox', { name: `${survey} · Floor 1` });
  await expect(walk(`${name}, walked again`)).toBeChecked();
  await expect(walk(name)).not.toBeChecked();
  await walk(name).focus();
  await page.keyboard.press('Space');
  await page.getByTestId('combine-name').fill(map);
  await page.getByTestId('combine-save').click();
  await expect(page.getByTestId('combined-map')).toContainText(map);
  return map;
}

test('walks a floor again and puts both walks on one map', async ({ page }) => {
  const name = await walkTwice(page);
  const map = await combine(page, name);

  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  await expect(page.getByTestId('combined-walk')).toHaveCount(2);
  // The scripted radio has no hardware address, so nothing says that both walks
  // were taken with one unit: they stay two parts, compared only from enough
  // common places.
  const adapters = page.getByTestId('combined-adapter');
  await expect(adapters).toHaveCount(2);
  await expect(adapters.nth(1)).toContainText('does not say which unit');
  await expect(adapters.nth(1)).toContainText('Too few common places');

  // The map has an address of its own.
  await page.reload();
  await expect(page.getByTestId('combined-map')).toContainText(map);
  await expect(page.getByTestId('heatmap-image')).toBeVisible();

  // The map has a report of its own.
  await page.getByTestId('combined-report').click();
  await expect(page.getByTestId('report-survey')).toHaveValue(/^map:/);
  const report = page.waitForEvent('download');
  await page.getByTestId('generate-report').click();
  await (await report).delete();

  // Deleting a walk names the map it is on, and the map outlives it.
  await page.goto('/');
  await (await surveyRow(page, `${name}, walked again`)).click();
  await page.getByTestId('survey-delete').click();
  await expect(page.getByRole('dialog')).toContainText(`lose this walk: ${map}.`);
  await page.getByRole('button', { name: /^Yes, delete/ }).click();
  await expect(page.getByTestId('survey-detail')).toBeHidden();

  await page.goto('/coverage');
  await page.getByTestId('coverage-survey').selectOption({ label: `${map} · combined map` });
  await expect(page.getByTestId('combined-walk')).toHaveCount(1);
  await expect(page.getByTestId('heatmap-image')).toBeVisible();

  await page.getByTestId('combined-delete').click();
  await page.getByRole('button', { name: `Yes, delete ${map}` }).click();
  await expect(page.getByTestId('combined-map')).toBeHidden();
  await expect(page.getByTestId('coverage-survey')).not.toContainText(map);
});

test('combines walks at phone width', async ({ page }) => {
  const name = await walkTwice(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await combine(page, name);
  await page.getByTestId('combined-change').click();

  const inView = async (locator: ReturnType<Page['getByTestId']>) => {
    const box = await locator.boundingBox();
    expect(box).not.toBeNull();
    expect((box?.x ?? -1) >= 0 && (box?.x ?? 0) + (box?.width ?? 0) <= 390).toBe(true);
  };
  await inView(page.getByTestId('combine-main'));
  await inView(page.getByTestId('combine-save'));
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog')).toBeHidden();
  await inView(page.getByTestId('combined-change'));
  await inView(page.getByTestId('combined-delete'));
});

for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(`${colorScheme} theme`, () => {
    test.use({ colorScheme });

    test('a combined map and its form have no axe violations', async ({ page }) => {
      await disableAnimations(page);
      await page.addInitScript({ content: axe.source });
      await combine(page, await walkTwice(page));
      await expect(page.getByTestId('combined-adapter')).toHaveCount(2);
      expect(await axeViolations(page)).toEqual([]);
      await page.getByTestId('combined-change').click();
      await expect(page.getByTestId('combine-name')).toBeVisible();
      expect(await axeViolations(page)).toEqual([]);
    });
  });
}

test('every action of a floor is inside a 390px screen', async ({ page }) => {
  await createSurvey(page, uniqueName('Two floors'));
  await uploadScaledPlan(page);
  await page.getByTestId('floor-name-input').fill('Upstairs');
  await page.getByTestId('floor-level-input').fill('2');
  await page.getByTestId('create-floor').click();
  await page.getByTestId(/^walk-floor-/).click();
  await expect(page.getByTestId(/^walk-floor-/)).toHaveCount(1);
  await page.setViewportSize({ width: 390, height: 844 });

  // The floor with a plan that is not being walked has every action there is.
  const row = page.getByRole('row', { name: /Floor 1/ });
  for (const action of ['Rename', 'Walk this floor', 'Walk again', 'Delete floor']) {
    const button = row.getByRole('button', { name: action });
    await button.scrollIntoViewIfNeeded();
    const box = await button.boundingBox();
    expect(box, action).not.toBeNull();
    expect((box?.x ?? -1) >= 0 && (box?.x ?? 0) + (box?.width ?? 0) <= 390, action).toBe(true);
  }
  await page.screenshot({ path: test.info().outputPath('floor-actions.png') });
});

test('loads nothing above the buttons of a combined map at phone width', async ({ page }) => {
  const name = await walkTwice(page);
  const map = await combine(page, name);
  const address = page.url();
  await page.setViewportSize({ width: 390, height: 844 });

  // The replies wait until the button is pressed, so that the map arrives
  // between press and release.
  let release = () => {};
  const pressed = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route(/\/(GetHeatmap|GetCoverage)$/, async (route) => {
    await pressed;
    await route.continue();
  });
  await page.goto(address);
  const change = page.getByTestId('combined-change');
  await change.scrollIntoViewIfNeeded();
  const before = await change.boundingBox();
  await change.hover();
  await page.mouse.down();
  release();
  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  await expect(page.getByTestId('combined-adapter').first()).toBeVisible();
  await expect(page.getByTestId('coverage-findings')).toContainText('Coverage score');
  expect(await change.boundingBox()).toEqual(before);
  await page.mouse.up();
  await expect(page.getByTestId('combine-name')).toHaveValue(map);
});
