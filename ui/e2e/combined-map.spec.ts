import type { Page } from '@playwright/test';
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
  // The map and its findings load above the buttons on a phone and push them
  // down, so a click before that can miss.
  await expect(page.getByTestId('combined-adapter').first()).toBeVisible();
  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  await expect(page.getByTestId('coverage-findings')).toContainText('Coverage score');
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
