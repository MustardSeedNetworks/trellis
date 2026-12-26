import type { Page } from '@playwright/test';
import { expect, test } from './fixtures';
import { createSurvey, uniqueName, walkThreePoints } from './helpers';

/**
 * Phone width (trellis#473). The rail was fixed at 252px with no responsive
 * behaviour, leaving about 138px of a 390px screen for the page — the UI
 * audit's `light/390x844/surveys-populated.png` shows form fields clipping
 * mid-word.
 *
 * The obvious assertion — "the document does not scroll sideways" — is
 * VACUOUS here, and deliberately not what these tests make. The shell is
 * `h-screen` with `overflow-hidden` on <main>, so at 390px the broken build
 * CLIPS rather than scrolls: `document.documentElement.scrollWidth` is 390 on
 * the defect. These assert on content instead — that every scroll container
 * fits its box, and that each route's controls lie inside the viewport — which
 * is the shape the operator actually sees.
 */

const PHONE = { width: 390, height: 844 };

/**
 * Every route the rail offers, which is every route the registry has, with
 * what has to be on screen before it is worth measuring. Live is the one that
 * matters: the scripted radio answers with three BSSs, so a sweep taken as
 * soon as the rail appears measures an empty page and proves nothing about
 * the table that actually renders there.
 */
const ROUTES: readonly { path: string; ready?: string }[] = [
  { path: '/' },
  { path: '/coverage' },
  { path: '/live', ready: 'neighbour-row' },
  { path: '/reports' },
];

test.use({ viewport: PHONE });

/**
 * The widest right edge of any control on the page, in viewport coordinates.
 * Hidden elements have a zero box and are skipped; a control pushed off the
 * right of a clipping shell reports a right edge beyond the viewport, which is
 * exactly the audit's screenshot in numbers.
 */
async function widestControlEdge(page: Page): Promise<{ right: number; label: string }> {
  return page.evaluate(() => {
    let worst = { right: 0, label: 'nothing rendered' };
    const controls = document.querySelectorAll('input, button, select, textarea, a, h1, h2');
    for (const element of controls) {
      // A control inside a region that scrolls sideways by design (a table's
      // frame) is reached by scrolling it; the frame itself is measured.
      const scroller = element.closest('[data-phone-width-exempt]');
      if (scroller !== null && scroller !== element) {
        continue;
      }
      const box = element.getBoundingClientRect();
      if (box.width === 0 && box.height === 0) {
        continue;
      }
      if (box.right > worst.right) {
        worst = {
          right: box.right,
          label: `${element.tagName.toLowerCase()} "${(element.textContent ?? '').trim().slice(0, 40)}"`,
        };
      }
    }
    return worst;
  });
}

/**
 * Any element whose own content is wider than the box it is drawn in.
 *
 * Two things are excluded, both of them content that is wider than its box on
 * purpose. A `<select>` clips a long option label inside its own control by
 * design — webkit reports that as overflow on the select and on its ancestors,
 * chromium does not — so a survey named longer than the control is not a
 * layout defect. An element that declares horizontal scrolling is the other:
 * the neighbour table on Live is 567px inside a 236px `overflow-x-auto`
 * wrapper, which is the one shape a narrow screen is allowed to have. Neither
 * exclusion hides a control escaping the screen — `widestControlEdge` measures
 * every control against the viewport rather than against its parent.
 */
async function overflowingElements(page: Page): Promise<string[]> {
  return page.evaluate(() =>
    [...document.querySelectorAll('*')]
      .filter((element) => element.scrollWidth > element.clientWidth + 1 && element.clientWidth > 0)
      .filter((element) => element.tagName !== 'SELECT' && element.querySelector('select') === null)
      .filter((element) => !/^(auto|scroll)$/.test(getComputedStyle(element).overflowX))
      // The shared help button's hit area is a ::after wider than the button;
      // it says so with this attribute.
      .filter((element) => element.closest('[data-touch-target-overflow]') === null)
      // A visually hidden element is clipped to a 1px box on purpose.
      .filter((element) => element.clientWidth > 2)
      .map(
        (element) =>
          `${element.tagName.toLowerCase()}.${element.className.toString().slice(0, 60)} ` +
          `(${element.scrollWidth} in ${element.clientWidth})`,
      ),
  );
}

for (const route of ROUTES) {
  test(`every control on ${route.path} is inside a 390px screen`, async ({ page }) => {
    await page.goto(route.path);
    await expect(page.getByTestId('mobile-menu-toggle')).toBeVisible();
    if (route.ready !== undefined) {
      await expect(page.getByTestId(route.ready).first()).toBeVisible();
    }

    const widest = await widestControlEdge(page);
    expect(widest.right, `${widest.label} runs past the right edge`).toBeLessThanOrEqual(
      PHONE.width,
    );
    expect(await overflowingElements(page)).toEqual([]);
  });
}

test('every page opens with a trail and help on the title line', async ({ page }) => {
  for (const route of ROUTES) {
    await page.goto(route.path);
    const header = page.getByTestId('page-header');
    await expect(header.getByTestId('breadcrumbs')).toBeVisible();
    // No rail group has a header, so there is no kicker text to see.
    await expect(header.getByTestId('page-header-eyebrow')).toBeEmpty();

    const title = await page.getByTestId('page-header-title').boundingBox();
    const help = await page.getByTestId('page-header-help-button').boundingBox();
    expect(title, `${route.path} title has no box`).not.toBeNull();
    expect(help, `${route.path} help has no box`).not.toBeNull();
    // On the title's line: the button's middle sits within the title's height.
    const middle = (help?.y ?? 0) + (help?.height ?? 0) / 2;
    expect(middle).toBeGreaterThanOrEqual(title?.y ?? 0);
    expect(middle).toBeLessThanOrEqual((title?.y ?? 0) + (title?.height ?? 0));
    expect((help?.x ?? 0) + (help?.width ?? 0)).toBeLessThanOrEqual(PHONE.width);
  }
});

test('Settings fills the phone screen and holds all three tabs', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('mobile-menu-toggle').click();
  await page.getByTestId('sidebar-mobile').getByTestId('rail-settings').click();

  const drawer = page.getByTestId('settings-drawer');
  await expect(drawer).toBeVisible();
  const box = await drawer.boundingBox();
  expect(box?.x ?? -1).toBeGreaterThanOrEqual(0);
  expect((box?.x ?? 0) + (box?.width ?? 0)).toBeLessThanOrEqual(PHONE.width);
  await expect(drawer.getByRole('tab', { name: 'Appearance' })).toBeVisible();
  await drawer.getByRole('tab', { name: 'Daemon' }).click();
  await expect(drawer.getByTestId('settings-daemon')).toContainText('Listening on');
  await drawer.getByRole('tab', { name: 'About' }).click();
  await expect(drawer.getByTestId('settings-about')).toContainText('Version');
});

test('the rail gives way to a top bar and a drawer at phone width', async ({ page }) => {
  await page.goto('/');

  // The rail used to be forced to 64px and still took a sixth of the screen;
  // below lg it is not drawn at all, and the page keeps the full width.
  await expect(page.getByTestId('sidebar-desktop')).toBeHidden();
  await expect(page.getByTestId('rail-collapse')).toBeHidden();
  await expect(page.getByTestId('mobile-top-bar')).toBeVisible();

  const toggle = page.getByTestId('mobile-menu-toggle');
  await toggle.click();
  const drawer = page.getByTestId('sidebar-mobile');
  await expect(drawer).toBeVisible();
  const box = await drawer.boundingBox();
  expect(box?.x ?? -1, 'the drawer starts off-screen').toBeGreaterThanOrEqual(0);
  expect((box?.x ?? 0) + (box?.width ?? 0), 'the drawer runs past the screen').toBeLessThanOrEqual(
    PHONE.width,
  );

  // Choosing a destination navigates and closes the drawer over the new page.
  await drawer.getByTestId('nav-item-reports').click();
  await expect(page).toHaveURL(/\/reports$/);
  await expect(drawer).toBeHidden();
  await expect(toggle).toHaveAttribute('aria-expanded', 'false');

  await toggle.click();
  await expect(drawer).toBeVisible();
  await page.goBack();
  await expect(page).toHaveURL(/\/$/);
  await expect(drawer).toBeHidden();
});

test('the phone menu keeps Tab inside, and Escape closes it', async ({ page }) => {
  await page.goto('/');
  const toggle = page.getByTestId('mobile-menu-toggle');
  await toggle.click();
  const menu = page.getByTestId('sidebar-mobile');
  await expect(menu).toBeVisible();
  for (const key of ['Shift+Tab', 'Tab', 'Tab']) {
    await page.keyboard.press(key);
    expect(await menu.evaluate((el) => el.contains(document.activeElement)), key).toBe(true);
  }
  // Safari's Tab skips the links and is on an icon button now, whose tooltip
  // takes the first Escape.
  await menu.getByRole('link').first().focus();
  await page.keyboard.press('Escape');
  await expect(menu).toBeHidden();
  await expect(toggle).toBeFocused();
});

for (const [action, drawer] of [
  ['rail-help', 'page-help-drawer'],
  ['rail-settings', 'settings-drawer'],
] as const) {
  test(`the phone menu closes when ${action} opens its drawer`, async ({ page }) => {
    await page.goto('/');
    await page.getByTestId('mobile-menu-toggle').click();
    const menu = page.getByTestId('sidebar-mobile');
    await menu.getByTestId(action).click();
    await expect(page.getByTestId(drawer)).toBeVisible();
    await expect(menu).toBeHidden();
  });
}

test('the Create survey form is fully usable at phone width', async ({ page }) => {
  await page.goto('/');

  const name = page.getByTestId('new-survey-name');
  const create = page.getByTestId('create-survey');
  await expect(name).toBeVisible();
  await expect(create).toBeVisible();

  for (const [label, control] of [
    ['the name field', name],
    ['the create button', create],
  ] as const) {
    const box = await control.boundingBox();
    expect(box, `${label} has no layout box`).not.toBeNull();
    expect(box?.x ?? -1, `${label} starts off-screen`).toBeGreaterThanOrEqual(0);
    expect((box?.x ?? 0) + (box?.width ?? 0), `${label} is cut off`).toBeLessThanOrEqual(
      PHONE.width,
    );
  }

  // Not just laid out — it works: the survey is created and its detail opens.
  await name.fill(`Phone ${Date.now()}`);
  await create.click();
  await expect(page.getByTestId('survey-detail')).toBeVisible();

  // And the populated page is the one the audit screenshotted: an empty
  // Surveys page fits on almost anything, so a layout assertion taken before
  // this point proves very little.
  const widest = await widestControlEdge(page);
  expect(widest.right, `${widest.label} runs past the right edge`).toBeLessThanOrEqual(PHONE.width);
  expect(await overflowingElements(page)).toEqual([]);
});

/**
 * The owner's scope for this row is full parity at 390x844 — "every route
 * usable, including floor-plan capture" — so the walk itself is driven here
 * rather than only the pages around it.
 */
test('a floor can be walked at phone width', async ({ page }) => {
  await createSurvey(page, uniqueName('Phone walk'));
  await walkThreePoints(page);

  const surface = page.getByTestId('capture-surface');
  const box = await surface.boundingBox();
  expect(box, 'the capture surface has no layout box').not.toBeNull();
  expect((box?.x ?? 0) + (box?.width ?? 0), 'the capture surface is cut off').toBeLessThanOrEqual(
    PHONE.width,
  );
  expect(await overflowingElements(page)).toEqual([]);

  // Coverage with a real heatmap on it, which is the widest thing this UI
  // draws: the empty-route assertions above never load an image.
  await page.getByTestId('plot-coverage').click();
  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  // The access-point list arrives with the map, and its option labels are the
  // longest text in the toolbar.
  await expect(page.getByTestId('coverage-access-point')).toBeVisible();
  const widest = await widestControlEdge(page);
  expect(widest.right, `${widest.label} runs past the right edge`).toBeLessThanOrEqual(PHONE.width);
  expect(await overflowingElements(page)).toEqual([]);
});

/**
 * The desktop keeps the rail, expanded, with its collapse control, and none of
 * the phone's top bar.
 */
test.describe('at desktop width', () => {
  test.use({ viewport: { width: 1440, height: 900 } });

  test('the rail is expanded and its control is offered', async ({ page }) => {
    await page.goto('/');

    const box = await page.getByTestId('sidebar-desktop').boundingBox();
    expect(box?.width).toBeGreaterThan(200);
    await expect(page.getByTestId('rail-collapse')).toBeVisible();
    await expect(page.getByTestId('mobile-top-bar')).toBeHidden();
  });
});
