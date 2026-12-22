import { expect, test } from './fixtures';
import { createSurvey, surveyRow, uniqueName, uploadScaledPlan } from './helpers';

// Two windows on one survey (D-TRL-45). The second to save must be told, keep
// the first one's change, and be able to save again on the current values.

test('a floor renamed in another window is not renamed back unseen', async ({ page }) => {
  const name = uniqueName('TwoWindows');
  await createSurvey(page, name);
  const other = await page.context().newPage();
  await other.goto('/');
  await (await surveyRow(other, name)).click();

  const input = '[data-testid^="floor-rename-input-"]';
  await other.locator('[data-testid^="rename-floor-"]').click();
  await other.locator(input).fill('Lobby');

  await page.locator('[data-testid^="rename-floor-"]').click();
  await page.locator(input).fill('Ground');
  await page.locator('[data-testid^="floor-rename-save-"]').click();
  await expect(page.getByTestId('floor-rail')).toContainText('Ground');

  await other.locator('[data-testid^="floor-rename-save-"]').click();
  await expect(other.getByTestId('floor-rail-error')).toContainText('changed in another window');
  await expect(other.getByTestId('floor-rail')).toContainText('Ground');

  await other.locator('[data-testid^="rename-floor-"]').click();
  await expect(other.locator(input)).toHaveValue('Ground');
  await other.locator(input).fill('Lobby');
  await other.locator('[data-testid^="floor-rename-save-"]').click();
  await expect(other.getByTestId('floor-rail')).toContainText('Lobby');
  await expect(other.getByTestId('floor-rail-error')).toHaveCount(0);
});

test("an AP's power set in another window survives a drag", async ({ page }) => {
  await createSurvey(page, uniqueName('TwoWindowsAP'));
  await uploadScaledPlan(page);
  await page.getByTestId('plot-coverage').click();
  await page.getByTestId('coverage-metric').selectOption({ label: 'Predicted signal' });
  await page.getByTestId('placement-surface').click({ position: { x: 120, y: 80 } });
  await expect(page.getByTestId('ap-marker')).toHaveCount(1);

  const other = await page.context().newPage();
  await other.goto(page.url());
  await other.getByTestId('coverage-metric').selectOption({ label: 'Predicted signal' });
  const marker = other.getByTestId('ap-marker');
  await expect(marker).toHaveCount(1);
  const placedAt = await marker.getAttribute('data-x');

  await page.getByTestId('placement-power').fill('17');
  await page.getByTestId('placement-apply').click();
  await expect(page.getByTestId('placement-list')).toContainText('17');

  await marker.press('ArrowRight');
  await expect(other.getByTestId('placement-error')).toContainText('changed in another window');
  await expect(other.getByTestId('placement-list')).toContainText('17');
  await expect(marker).toHaveAttribute('data-x', placedAt ?? '');

  await marker.press('ArrowRight');
  await expect(marker).not.toHaveAttribute('data-x', placedAt ?? '');
  await expect(other.getByTestId('placement-list')).toContainText('17');
  await expect(other.getByTestId('placement-error')).toHaveCount(0);
});
