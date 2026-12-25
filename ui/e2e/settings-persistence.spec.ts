import { expect, test } from './fixtures';

/**
 * The language chosen in Settings outlives the page. It is kept in the
 * browser, so the proof is a reload that comes back in it, on the page and in
 * the control, and named in the document's lang attribute, which a screen
 * reader picks its voice from. theme.spec.ts covers the theme,
 * capture-adapter.spec.ts the adapter.
 */
test('the language chosen in Settings survives a reload', async ({ page }) => {
  await page.goto('/');
  const title = page.getByTestId('page-header-title');
  await expect(title).toHaveText('Surveys');
  const html = page.locator('html');
  await expect(html).toHaveAttribute('lang', 'en');

  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await page.getByTestId('language-switcher').selectOption('es');
  await expect(title).not.toHaveText('Surveys');
  await expect(html).toHaveAttribute('lang', 'es');
  const spanish = (await title.textContent()) ?? '';

  await page.reload();
  await expect(title).toHaveText(spanish);
  await expect(html).toHaveAttribute('lang', 'es');
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await expect(page.getByTestId('language-switcher')).toHaveValue('es');
});
