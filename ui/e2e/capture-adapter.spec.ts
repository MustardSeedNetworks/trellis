import type { Locator, Page } from '@playwright/test';
import { E2E_PASSWORD } from './daemons';
import { expect, test } from './fixtures';

/**
 * Approving a Wi-Fi adapter from Settings, end to end against the e2e build's
 * scripted radios (cmd/trellisd/scanner_e2e.go): wlan0 is found automatically,
 * wlan1 to wlan4 need approval. Approvals persist in the daemon both browsers
 * share, so each project has adapters of its own, and each attempt approves
 * the first of them still unapproved: a retry never depends on what an earlier
 * attempt left behind. The wrong password comes first, in the same test, so it
 * meets an adapter nothing has approved.
 */
const ADAPTERS_BY_PROJECT: Record<string, string[]> = {
  chromium: ['wlan1', 'wlan2'],
  webkit: ['wlan3', 'wlan4'],
};

const NEEDS_APPROVAL = 'Use for OS scan (needs approval)';

async function openDaemonSettings(page: Page): Promise<Locator> {
  await page.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  await settings.getByRole('tab', { name: /daemon/i }).click();
  await expect(settings.getByTestId('capture-adapter-wlan0')).toContainText(
    'Detected automatically',
  );
  return settings;
}

/**
 * Chooses an adapter that needs no approval, checks no password is asked, and
 * returns once the list has redrawn, so the next step reads a settled list.
 */
async function switchWithoutPrompt(page: Page, settings: Locator, adapter: string) {
  const choose = settings.getByTestId(`capture-adapter-${adapter}-scan`);
  const selected = settings.getByTestId(`capture-adapter-${adapter}-scan-selected`);
  // After a reload the shared daemon may still be on this adapter: it shows a
  // pill, not a button.
  if ((await choose.count()) === 0) {
    await expect(selected).toBeVisible();
    return;
  }
  await expect(choose).toHaveText('Use for OS scan');
  const response = page.waitForResponse((r) => r.url().endsWith('/SelectCaptureAdapter'));
  await choose.click();
  expect((await response).ok()).toBe(true);
  // The response event fires before the page has read the body and redrawn
  // the list. The buttons stay disabled until it has. Waiting on the pill
  // instead would race the other browser, which shares the daemon's one
  // selected adapter in an unfiltered local run.
  await expect(
    settings.getByTestId('capture-adapters').getByRole('button', { disabled: true }),
  ).toHaveCount(0);
  await expect(page.getByTestId('capture-adapter-dialog')).toHaveCount(0);
  await expect(settings.getByTestId('capture-adapter-switch-error')).toHaveCount(0);
}

test('an adapter is approved once with the password, switching back asks nothing, and the approval can be withdrawn', async ({
  page,
}, testInfo) => {
  const pool = ADAPTERS_BY_PROJECT[testInfo.project.name];
  test.skip(pool === undefined, 'no scripted adapters for this project');

  await page.goto('/live');
  const settings = await openDaemonSettings(page);

  let adapter: string | undefined;
  // An adapter in use has a pill, not a button, and is approved already.
  for (const candidate of pool ?? []) {
    const button = settings.getByTestId(`capture-adapter-${candidate}-scan`);
    if ((await button.count()) === 1 && (await button.textContent()) === NEEDS_APPROVAL) {
      adapter = candidate;
      break;
    }
  }
  if (adapter === undefined) {
    throw new Error(
      `every adapter in ${pool} is already approved; the run has outlived its retries`,
    );
  }
  const choose = settings.getByTestId(`capture-adapter-${adapter}-scan`);

  // A wrong password approves nothing and keeps the dialog open.
  await choose.click();
  const dialog = page.getByTestId('capture-adapter-dialog');
  await expect(dialog).toContainText(`Allow Trellis to survey with ${adapter}?`);
  await page.getByTestId('capture-adapter-password').fill('not-the-password');
  await page.getByTestId('capture-adapter-confirm').click();
  await expect(page.getByTestId('capture-adapter-error')).toBeVisible();
  await page.getByTestId('capture-adapter-cancel').click();
  await expect(dialog).toHaveCount(0);
  await expect(choose).toHaveText(NEEDS_APPROVAL);

  await choose.click();
  await page.getByTestId('capture-adapter-password').fill(E2E_PASSWORD);
  const approved = page.waitForResponse((r) => r.url().endsWith('/ApproveCaptureAdapter'));
  await page.getByTestId('capture-adapter-confirm').click();
  expect((await approved).ok()).toBe(true);
  await expect(dialog).toHaveCount(0);

  // Back to the auto-detected adapter and to the approved one again: neither
  // asks for the password, and the approval survives a reload.
  await switchWithoutPrompt(page, settings, 'wlan0');
  await switchWithoutPrompt(page, settings, adapter);
  await page.reload();
  const reloaded = await openDaemonSettings(page);
  await switchWithoutPrompt(page, reloaded, adapter);

  // A window that was open before the withdrawal still offers the adapter.
  await switchWithoutPrompt(page, reloaded, 'wlan0');
  const older = await page.context().newPage();
  await older.addInitScript(() => localStorage.setItem('language', 'es'));
  await older.goto('/live');
  await older.getByTestId('sidebar-desktop').getByTestId('rail-settings').click();
  await older.getByRole('tab', { name: /daemon/i }).click();
  const olderChoice = older.getByTestId(`capture-adapter-${adapter}-scan`);
  await expect(olderChoice).toHaveText('Usar para escaneo del sistema');

  // Withdrawing the approval takes the password again and leaves the adapter
  // needing approval. The other browser shares the daemon's selection, so
  // what is in use afterwards is not asserted here.
  await reloaded.getByTestId(`capture-adapter-${adapter}-withdraw`).click();
  await expect(dialog).toContainText(`Withdraw the approval of ${adapter}?`);
  await page.getByTestId('capture-adapter-password').fill(E2E_PASSWORD);
  const withdrawn = page.waitForResponse((r) =>
    r.url().endsWith('/WithdrawCaptureAdapterApproval'),
  );
  await page.getByTestId('capture-adapter-confirm').click();
  expect((await withdrawn).ok()).toBe(true);
  await expect(dialog).toHaveCount(0);
  await expect(reloaded.getByTestId(`capture-adapter-${adapter}-scan`)).toHaveText(NEEDS_APPROVAL);
  await expect(reloaded.getByTestId(`capture-adapter-${adapter}-withdraw`)).toHaveCount(0);

  // The daemon refuses it there, and the page says so in its language.
  await olderChoice.click();
  await expect(older.getByTestId('capture-adapter-switch-error')).toContainText(
    'Trellis no tiene permiso para hacer estudios con este adaptador',
  );
  await older.close();
});
