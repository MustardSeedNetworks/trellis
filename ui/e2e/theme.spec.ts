import type { Page } from '@playwright/test';
import { expect, test } from './fixtures';

/**
 * Dark mode (trellis#472). The palette was fully written and never applied, so
 * the UI audit's light and dark screenshots came back pixel-identical.
 *
 * These read the computed background rather than comparing screenshots: a
 * screenshot diff proves two renders differ, not that the right tokens are
 * live, and this defect was precisely two renders that did not differ.
 *
 * Both schemes are asserted. A dark-only test passes on a build that hardcodes
 * dark — which is what the three sibling products' hooks do — and would have
 * called this row done with the light palette just as broken.
 */

/** The `--color-surface-base` each palette defines, as rgb. */
const LIGHT_SURFACE = 'rgb(251, 250, 245)';
const DARK_SURFACE = 'rgb(24, 22, 17)';

async function surfaceColour(page: Page): Promise<string> {
  return page.evaluate(() =>
    getComputedStyle(document.documentElement).getPropertyValue('--color-surface-base').trim(),
  );
}

/**
 * The scheme the browser paints native controls in. Without it Linux Chromium
 * drew the dark theme's `<select>` with a light face (UI-FLEET-9, #761).
 */
async function rootColorScheme(page: Page): Promise<string> {
  return page.evaluate(() => getComputedStyle(document.documentElement).colorScheme);
}

async function rootIsDark(page: Page): Promise<boolean> {
  return page.evaluate(() => document.documentElement.classList.contains('dark'));
}

/**
 * The colour actually painted behind the shell.
 *
 * `document.body` is transparent here — the shell's outer flex container is
 * what carries `bg-surface-base` — so reading the body proves nothing. This
 * reads the element that paints, which is what an operator sees.
 */
async function paintedSurface(page: Page): Promise<string> {
  return page.evaluate(() => {
    const shell = document.querySelector('.bg-surface-base');
    if (!shell) {
      throw new Error('no element carries the surface background');
    }
    return getComputedStyle(shell).backgroundColor;
  });
}

test.describe('with a dark desktop', () => {
  test.use({ colorScheme: 'dark' });

  test('renders the dark palette without being asked', async ({ page }) => {
    await page.goto('/');

    expect(await rootIsDark(page)).toBe(true);
    expect(await paintedSurface(page)).toBe(DARK_SURFACE);
    expect(await rootColorScheme(page)).toBe('dark');
  });
});

test.describe('with a light desktop', () => {
  test.use({ colorScheme: 'light' });

  test('renders the light palette without being asked', async ({ page }) => {
    await page.goto('/');

    expect(await rootIsDark(page)).toBe(false);
    expect(await paintedSurface(page)).toBe(LIGHT_SURFACE);
    expect(await rootColorScheme(page)).toBe('light');
  });

  test('the toggle overrides the OS and survives a reload', async ({ page }) => {
    await page.goto('/');
    expect(await surfaceColour(page)).toBe('#fbfaf5');

    await page.getByTestId('rail-theme').click();
    expect(await rootIsDark(page)).toBe(true);
    expect(await surfaceColour(page)).toBe('#181611');
    expect(await rootColorScheme(page)).toBe('dark');

    // The reload is the assertion: an in-memory toggle passes every line above.
    await page.reload();
    expect(await rootIsDark(page)).toBe(true);
    expect(await surfaceColour(page)).toBe('#181611');

    // And back, so the control is not one-way.
    await page.getByTestId('rail-theme').click();
    await page.reload();
    expect(await rootIsDark(page)).toBe(false);
    expect(await surfaceColour(page)).toBe('#fbfaf5');
  });

  test('Settings holds the three-way control on the same store as the rail toggle', async ({
    page,
  }) => {
    await page.goto('/');
    await page.getByTestId('rail-settings').click();
    const drawer = page.getByTestId('settings-drawer');
    await expect(drawer).toBeVisible();

    // The OS is light and nothing is stored, so the choice reads System.
    await expect(drawer.getByRole('radio', { name: 'System' })).toBeChecked();
    await drawer.getByRole('radio', { name: 'Dark' }).check({ force: true });
    expect(await rootIsDark(page)).toBe(true);
    await expect(page.getByTestId('rail-theme')).toHaveAccessibleName('Switch to light theme');

    // The rail toggle flips the same store, and the control follows it.
    await page.keyboard.press('Escape');
    await page.getByTestId('rail-theme').click();
    expect(await rootIsDark(page)).toBe(false);
    await page.getByTestId('rail-settings').click();
    await expect(drawer.getByRole('radio', { name: 'Light' })).toBeChecked();

    // And it survives a reload, which an in-memory choice would not.
    await drawer.getByRole('radio', { name: 'Dark' }).check({ force: true });
    await page.reload();
    expect(await rootIsDark(page)).toBe(true);
  });
});
