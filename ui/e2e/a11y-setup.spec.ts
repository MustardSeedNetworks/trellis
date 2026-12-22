import { readFileSync } from 'node:fs';
import { isSetupStatus } from '@mustardseednetworks/auth-ui/firstrun';
import { axeViolations, tabTo } from '@mustardseednetworks/ui-shared/e2e/a11y';
import { disableAnimations } from '@mustardseednetworks/ui-shared/e2e/auth';
import { expect, test } from '@playwright/test';
import axe from 'axe-core';
import { KEYBOARD_SETUP_PORT } from './daemons';

/**
 * First-run setup with no pointer (FR-A11Y), and axe on each step. The daemon
 * is the spec's own: claiming is one-shot.
 */
test('sets Trellis up from the keyboard alone', async ({ page, browserName }) => {
  test.skip(browserName === 'webkit', 'Safari tabs to buttons only by setting');
  await disableAnimations(page);
  await page.addInitScript({ content: axe.source });
  const origin = `https://127.0.0.1:${KEYBOARD_SETUP_PORT}`;
  await page.goto(`${origin}/setup`);

  const status: unknown = await (await page.request.get(`${origin}/api/v1/setup/status`)).json();
  if (!isSetupStatus(status) || !status.setupCodeStep) throw new Error('no setup code step');
  const code = readFileSync(status.setupCodeStep.file, 'utf8').trim();

  const control = (id: string) => page.getByTestId(id);
  await tabTo(page, control('setup-code'));
  await page.keyboard.type(code);
  await tabTo(page, control('setup-password'));
  await page.keyboard.type(`${crypto.randomUUID()}-Aa1`);
  expect(await axeViolations(page), 'account').toEqual([]);
  await tabTo(page, control('setup-account-continue'));
  await page.keyboard.press('Enter');

  // Arrow keys move the choice within the radio group.
  await tabTo(page, control('setup-updates-on'));
  await page.keyboard.press('ArrowDown');
  await expect(control('setup-updates-off')).toBeChecked();
  expect(await axeViolations(page), 'updates').toEqual([]);
  await tabTo(page, control('setup-submit'));
  await page.keyboard.press('Enter');

  await expect(control('setup-secure-skip')).toBeVisible({ timeout: 30_000 });
  expect(await axeViolations(page), 'secure').toEqual([]);
  await tabTo(page, control('setup-secure-skip'));
  await page.keyboard.press('Enter');

  await expect(control('setup-readiness-continue')).toBeVisible();
  expect(await axeViolations(page), 'readiness').toEqual([]);
  await tabTo(page, control('setup-readiness-continue'));
  await page.keyboard.press('Enter');
  await expect(control('page-header-title')).toBeVisible();
});
