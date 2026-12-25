import { expect, test } from './fixtures';

/** CLOSE_DELAY_MS in @mustardseednetworks/ui-shared Tooltip, the pointer's grace period. */
const TOOLTIP_CLOSE_DELAY_MS = 120;

/**
 * What only a browser shows: real Tab order, the drawer's place on a phone, and
 * reduced motion. Each route's title, help copy, control names and focus return
 * are in src/App.test.tsx.
 */
test.describe('at phone width', () => {
  test.use({
    viewport: { width: 390, height: 844 },
    contextOptions: { reducedMotion: 'reduce' },
  });

  test('skip navigation comes first and the help drawer fits', async ({ page, browserName }) => {
    await page.goto('/');
    await expect(page.getByTestId('page-header-title')).toBeVisible();
    const tabKey = browserName === 'webkit' && process.platform === 'darwin' ? 'Alt+Tab' : 'Tab';
    await page.keyboard.press(tabKey);
    await expect(page.getByTestId('skip-to-content')).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(page.locator('#main-content')).toBeFocused();

    await page.getByTestId('page-header-help-button').click();
    const drawer = page.getByTestId('page-help-drawer');
    await expect(drawer).toBeVisible();
    // Focus cannot leave the drawer.
    await expect(page.getByTestId('page-help-drawer-close')).toBeFocused();
    await page.keyboard.press('Shift+Tab');
    await expect(page.getByTestId('page-help-drawer-close')).toBeFocused();
    const box = await drawer.boundingBox();
    expect(box?.x ?? -1).toBeGreaterThanOrEqual(0);
    expect((box?.x ?? 0) + (box?.width ?? 0)).toBeLessThanOrEqual(390);
    await expect(page.getByTestId('sidebar-desktop')).toHaveCSS('transition-property', 'none');
  });
});

test('collapsed rail tooltips support hover, keyboard focus and Escape', async ({ page }) => {
  // The grace period below is a timer of the page's; run it on the page's clock.
  await page.clock.install();
  await page.goto('/');
  await page.getByTestId('rail-collapse').click();
  const link = page.getByTestId('nav-item-reports');
  await link.hover();
  const tooltip = page.getByRole('tooltip', { name: 'Reports' });
  await expect(tooltip).toBeVisible();
  // The bubble is hoverable: moving onto it keeps it open (WCAG 1.4.13).
  await tooltip.hover();
  await expect(tooltip).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(tooltip).not.toBeVisible();
  await page.mouse.move(700, 700);
  // Dismissed stays dismissed until pointer and focus have both left, and the
  // tooltip lets the pointer go after a short grace period.
  await page.clock.runFor(TOOLTIP_CLOSE_DELAY_MS);
  await link.focus();
  await expect(tooltip).toBeVisible();
  await expect(link).toHaveAttribute('aria-describedby', (await tooltip.getAttribute('id')) ?? '');
  await page.keyboard.press('Escape');
  await expect(tooltip).not.toBeVisible();
});
