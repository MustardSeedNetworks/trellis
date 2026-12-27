import type { ElementHandle, Page } from '@playwright/test';
import { expect, test } from './fixtures';
import { createSurvey, surveyIdOf, surveyRow, uniqueName, walkThreePoints } from './helpers';

/**
 * Every page, every control (D-TRL-36), on the pattern of niac-go#3428.
 *
 * Each rail page is crawled twice: with this test's own survey created and
 * idle, and with it in progress and walking continuously. On each page every
 * kind of control is pressed once, and the guard fails the test on an error
 * boundary, an uncaught exception, a console error, or a 4xx/5xx. The crawl
 * also fails on a control with no accessible name and on a page offering more
 * than one primary action.
 *
 * Unlike niac, every spec shares one daemon, one survey store and one radio,
 * so the crawl acts only on the survey it created: Coverage and Reports are
 * opened with `?survey=<own id>`, survey rows (which select whichever survey
 * the list holds) are not pressed, and the Surveys page re-selects the test's
 * own survey after every navigation.
 *
 * The crawl proves "nothing breaks"; the controls it leaves alone are proven by
 * their own specs, named against each below.
 */

// Bounded, so a control or row that never settles fails in seconds with its
// locator named, and the finally blocks still have time to delete the survey.
test.use({
  viewport: { width: 1280, height: 900 },
  actionTimeout: 10_000,
  navigationTimeout: 30_000,
});

/** Every page in the rail, by its `nav-item-*` id. A new page fails here until the sweep covers it. */
const RAIL_PAGES = ['root', 'coverage', 'live', 'reports'] as const;
type RailPage = (typeof RAIL_PAGES)[number];

/**
 * Controls the crawl does not press, by test id: each would end the state
 * under test, delete, or save a file. Each has a spec of its own:
 * start/pause/complete/delete and continuous walking in survey-walk.spec.ts
 * and actionable-errors.spec.ts, Generate report in journeys.spec.ts and the
 * survey's own Download report below,
 * floor deletion in floors.spec.ts and AP deletion in predicted.spec.ts. The
 * survey pickers would move the crawl onto another spec's survey.
 */
const NOT_CRAWLED =
  /^(survey-(start|pause|complete|delete)|toggle-continuous|download-report|generate-report|delete-floor-ID|placement-delete|coverage-survey|report-survey)$/;

const MAX_KINDS = 60;

const CONTROLS = [
  'button',
  'a[href]',
  'summary',
  'select',
  '[role="tab"]',
  '[role="switch"]',
  'input[type="checkbox"]',
  // A SegmentedControl's radios are visually hidden; the operator presses the label.
  'label:has(> input[type="radio"])',
].join(', ');

/**
 * A floor with no samples has nothing to draw, and the service says so as a
 * precondition (layerError) that Coverage shows as "No RSSI measured on this
 * floor"; Connect sends a precondition as a 400. Coverage no longer asks about
 * a survey nobody walked, so this arises only for a walked survey whose active
 * floor holds none, which another spec's survey can be.
 */
const UNWALKED_FLOOR = /^400 POST \/trellis\.survey\.v1\.SurveyService\/Get(Heatmap|Coverage)$/;

interface Guard {
  problems: string[];
  /** Responses a state is designed to produce, matched on "<status> <METHOD> <path>". */
  allow: (pattern: RegExp) => void;
  /** Replaces the document. Use it, not page.goto, once the guard is watching. */
  goto: (path: string) => Promise<void>;
}

/**
 * What WebKit logs for each request it cancels when a document is replaced. It
 * is the browser's own message, which Playwright reports as a page error, and
 * nothing in the page can catch it. Every request the app makes is same-origin,
 * so while the page stays the message would mean something else, and counts.
 */
const CANCELLED_BY_LEAVING = / due to access control checks\.$/;

function guard(page: Page): Guard {
  const problems: string[] = [];
  const allowed: RegExp[] = [];
  let leaving = false;
  const where = () => new URL(page.url()).pathname;
  page.on('pageerror', (error) => {
    if (leaving && CANCELLED_BY_LEAVING.test(error.message)) {
      return;
    }
    problems.push(`uncaught on ${where()}: ${error.message}`);
  });
  page.on('console', (message) => {
    // A failed response is reported once, by the response handler below.
    if (message.type() === 'error' && !message.text().startsWith('Failed to load resource')) {
      problems.push(`console on ${where()}: ${message.text()}`);
    }
  });
  page.on('response', (response) => {
    if (response.status() < 400) {
      return;
    }
    const { pathname } = new URL(response.url());
    // An RPC refused as unauthenticated is renewed and retried by lib/client.ts
    // once the fifteen-minute access token lapses mid-run; a renewal that fails
    // is still caught, by /api/v1/auth/refresh's own status.
    if (response.status() === 401 && pathname.startsWith('/trellis.')) {
      return;
    }
    const line = `${response.status()} ${response.request().method()} ${pathname}`;
    if (!allowed.some((pattern) => pattern.test(line))) {
      problems.push(`response: ${line}`);
    }
  });
  return {
    problems,
    allow: (pattern) => allowed.push(pattern),
    goto: async (path) => {
      leaving = true;
      await page.goto(path);
      leaving = false;
    },
  };
}

async function expectNoBoundary(page: Page, where: string) {
  const boundary = page
    .getByTestId('page-error-boundary-fallback')
    .or(page.getByTestId('error-boundary-fallback'));
  await expect(boundary, `error boundary on ${where}`).toHaveCount(0);
}

/** What the crawl reads of each control, in one pass over the DOM. */
interface ControlFacts {
  kind: string;
  testId: string;
  name: string;
  skip: boolean;
}

/**
 * A stable name per kind of control: rows and floors repeat one control per
 * item, so an id, a survey name or a number does not make a new kind.
 */
async function findControls(page: Page) {
  return page.getByTestId('page-frame').evaluateHandle(
    (frame, controls) =>
      Array.from(frame.querySelectorAll<HTMLElement>(controls), (node) => {
        const element = node instanceof HTMLLabelElement ? node.control : node;
        const generic = (text: string) =>
          text
            .replace(/[0-9a-f]{8}-[0-9a-f-]{27,}/gi, 'ID')
            .replace(/\d+/g, 'N')
            .replace(/\s+/g, ' ')
            .trim();
        const labelled = node.getAttribute('aria-labelledby');
        const labels =
          element instanceof HTMLInputElement || element instanceof HTMLSelectElement
            ? Array.from(element.labels ?? [], (label) => label.textContent ?? '').join(' ')
            : '';
        const name = generic(
          node.getAttribute('aria-label') ??
            (labelled ? (document.getElementById(labelled)?.textContent ?? '') : ''),
        );
        const accessibleName =
          name || generic(labels) || generic(node.textContent ?? '') || generic(node.title);
        const testId = generic(element?.getAttribute('data-testid') ?? '');
        const box = node.getBoundingClientRect();
        const hidden =
          box.width === 0 ||
          box.height === 0 ||
          node.closest('[hidden], [aria-hidden="true"], [inert]') !== null;
        const disabled =
          (element instanceof HTMLButtonElement ||
            element instanceof HTMLInputElement ||
            element instanceof HTMLSelectElement) &&
          element.disabled;
        const href = node.getAttribute('href') ?? '';
        return {
          node,
          kind: `${node.tagName}|${testId}|${accessibleName}`,
          testId,
          name: accessibleName,
          skip: hidden || disabled || node.hasAttribute('download') || /^https?:/.test(href),
        };
      }),
    CONTROLS,
  );
}

async function readControls(page: Page): Promise<ControlFacts[]> {
  const found = await findControls(page);
  return found.evaluate((controls) => controls.map(({ node: _node, ...facts }) => facts));
}

/**
 * Presses the control of this kind the way an operator would. The list under a
 * walk redraws every two seconds, so it acts on the element it found, never on a
 * place in the list, and looks again when a redraw took that element away. A
 * kind that has gone is not pressed.
 */
async function press(page: Page, kind: string) {
  for (;;) {
    const found = await findControls(page);
    const control = await found
      .evaluateHandle(
        (controls, wanted) =>
          controls.find((facts) => facts.kind === wanted && !facts.skip)?.node ?? null,
        kind,
      )
      .then((handle) => handle.asElement());
    if (control === null) {
      return;
    }
    try {
      await act(control);
      return;
    } catch (error) {
      if (await control.evaluate((node) => node.isConnected)) {
        throw error;
      }
    }
  }
}

async function act(control: ElementHandle<HTMLElement>) {
  // The option the control is not on, so the change is a real one.
  const other = await control.evaluate((node) =>
    node instanceof HTMLSelectElement
      ? (Array.from(node.options, (option) => option.value).find((v) => v !== node.value) ?? null)
      : undefined,
  );
  if (other === undefined) {
    await control.click({ timeout: 10_000 });
  } else if (other !== null) {
    await control.selectOption(other, { timeout: 10_000 });
  }
}

/** Where the crawl stands on a page, and how it gets back there after leaving. */
interface Target {
  path: string;
  arrange: (page: Page) => Promise<void>;
}

/** Click each kind of control on the page once and check the page survives it. */
async function crawl(page: Page, watch: Guard, target: Target) {
  const open = async () => {
    await watch.goto(target.path);
    await expect(page.getByTestId('page-frame')).toBeVisible();
    await target.arrange(page);
    await expectNoBoundary(page, `${target.path} on load`);
  };
  await open();
  const pathname = new URL(page.url()).pathname;
  const pressed = new Set<string>();
  const findings: string[] = [];

  for (;;) {
    if (new URL(page.url()).pathname !== pathname) {
      await open();
    }
    const primaries = await page
      .getByTestId('page-frame')
      .locator('[data-variant="primary"]:visible')
      .allTextContents();
    if (primaries.length > 1) {
      findings.push(`more than one primary action on ${target.path}: ${primaries.join(', ')}`);
    }
    const controls = await readControls(page);
    for (const control of controls) {
      if (control.name === '' && !control.skip) {
        findings.push(`a control with no accessible name on ${target.path}: ${control.kind}`);
      }
    }
    const next = controls.find(
      (control) => !control.skip && !pressed.has(control.kind) && !NOT_CRAWLED.test(control.testId),
    );
    if (next === undefined) {
      break;
    }
    const { kind } = next;
    pressed.add(kind);
    // A page has a few dozen kinds of control. More means a control's name
    // changes on every press, and the crawl would never finish.
    if (pressed.size > MAX_KINDS) {
      throw new Error(
        `more than ${MAX_KINDS} kinds of control on ${target.path}: ${[...pressed].join('; ')}`,
      );
    }
    await press(page, kind);
    await expectNoBoundary(page, `${target.path} after "${kind}"`);
    await page.keyboard.press('Escape');
  }
  expect([...new Set(findings)]).toEqual([]);
}

/** This test's survey, selected on Surveys, so the detail pane is what is crawled. */
function selectOwn(name: string) {
  return async (page: Page) => {
    await (await surveyRow(page, name)).click();
    await expect(page.getByTestId('survey-detail')).toContainText(name);
  };
}

function targetFor(railPage: RailPage, name: string, surveyId: string): Target {
  const own = `?survey=${encodeURIComponent(surveyId)}`;
  switch (railPage) {
    case 'root':
      return { path: '/', arrange: selectOwn(name) };
    case 'coverage':
      return {
        path: `/coverage${own}`,
        // Settled on its answer (a surface, or what stands in for one) before
        // anything is pressed, so a control is not read mid-render.
        arrange: async (page) => {
          const surface = page.getByTestId('heatmap-image').or(page.getByTestId('surface-message'));
          await expect(surface.first()).toBeVisible();
        },
      };
    case 'live':
      return {
        path: '/live',
        // A scan has answered: the table holds the scripted radio's networks.
        arrange: async (page) => {
          await expect(page.getByTestId('neighbour-row').first()).toBeVisible();
        },
      };
    case 'reports':
      return {
        path: `/reports${own}`,
        arrange: async (page) => {
          await expect(page.getByTestId('report-survey')).toHaveValue(surveyId);
        },
      };
  }
}

/** Starts the selected survey walking and waits until it has stored points. */
async function startWalking(page: Page) {
  await page.getByTestId('survey-start').click();
  await expect(page.getByTestId('capture-surface')).toBeEnabled();
  await page.getByTestId('toggle-continuous').click();
  await expect(page.getByTestId('toggle-continuous')).toHaveText('Stop walking');
  // At least three points, so Coverage has a field to draw rather than its
  // empty state. Not exactly three: the walk keeps storing points and the pins
  // are re-read on a poll, so one read can go from two pins straight to four.
  await expect(page.getByTestId('capture-pin').nth(2)).toBeVisible({ timeout: 30_000 });
}

/**
 * Deletes the survey, which also ends its walk: the daemon and its radio are
 * shared with every other spec, and a capture loop left running after a failed
 * test would hold the radio for the rest of the run.
 */
async function discard(page: Page, name: string) {
  await page.goto('/');
  await (await surveyRow(page, name)).click();
  await page.getByTestId('survey-delete').click();
  await page
    .getByTestId('confirm-dialog')
    .getByRole('button', { name: /^Yes, delete/ })
    .click();
  await expect(page.getByTestId('survey-detail')).toHaveCount(0);
}

// The rail the owner approved on 2026-11-30: four destinations and no group
// headers, because no group has two items. Import is an action on Surveys, so
// it has no rail entry (handshake.spec.ts checks its old route is not a page).
test('the rail lists exactly the pages this sweep covers', async ({ page }) => {
  await page.goto('/');
  const rail = page.getByTestId('sidebar-desktop');
  // The rail renders once the session check settles; read it after that, not
  // during the sign-in screen that precedes it on a worker's first page.
  await expect(rail.getByTestId('nav-item-root')).toBeVisible();
  const ids = await rail
    .locator('[data-testid^="nav-item-"]')
    .evaluateAll((items) => items.map((item) => item.getAttribute('data-testid') ?? ''));
  expect(ids.map((id) => id.replace(/^nav-item-/, ''))).toEqual([...RAIL_PAGES]);
  await expect(rail.getByRole('navigation').getByRole('link')).toHaveText([
    'Surveys',
    'Coverage',
    'Live scan',
    'Reports',
  ]);
  for (const retired of ['Capture', 'Analysis', 'Deliver']) {
    await expect(rail.getByText(retired, { exact: true })).toHaveCount(0);
  }
});

// A list under a walk redraws at any moment. Here it does so right after the
// crawl has read it: Gone leaves, and Wanted is a new element one place further up.
test('a control is pressed although the page redraws after it was read', async ({ page }) => {
  await page.setContent(`
    <div data-testid="page-frame"><button>Gone</button><button>Wanted</button></div>
    <output data-testid="pressed"></output>`);
  await page.getByRole('button', { name: 'Wanted' }).evaluate((wanted) => {
    const measure = wanted.getBoundingClientRect.bind(wanted);
    wanted.getBoundingClientRect = () => {
      queueMicrotask(() => {
        const drawn = document.createElement('button');
        drawn.textContent = 'Wanted';
        drawn.addEventListener('click', () => {
          document.querySelector('[data-testid="pressed"]')?.append('pressed');
        });
        wanted.parentElement?.replaceChildren(drawn);
      });
      return measure();
    };
  });
  await press(page, 'BUTTON||Wanted');
  await expect(page.getByTestId('pressed')).toHaveText('pressed');
});

for (const state of ['idle', 'walking'] as const) {
  test.describe(`with the survey ${state}`, () => {
    for (const railPage of RAIL_PAGES) {
      test(`every control on ${railPage} works`, async ({ page }) => {
        // The walk's setup waits up to 30 s for its first three points.
        test.setTimeout(90_000);
        const name = uniqueName(`Sweep ${railPage} ${state}`);
        await createSurvey(page, name);
        const surveyId = await surveyIdOf(page);
        try {
          if (state === 'walking') {
            await startWalking(page);
          }
          const watch = guard(page);
          await crawl(page, watch, targetFor(railPage, name, surveyId));
          if (state === 'walking') {
            // The crawl must not have stopped the walk it was meant to run inside.
            await watch.goto('/');
            await selectOwn(name)(page);
            await expect(page.getByTestId('toggle-continuous')).toHaveText('Stop walking');
          }
          expect(watch.problems).toEqual([]);
        } finally {
          await discard(page, name);
        }
      });
    }
  });
}

test("a survey's Download report saves its PDF", async ({ page }) => {
  const name = uniqueName('Sweep report');
  await createSurvey(page, name);
  try {
    await walkThreePoints(page);
    const download = page.waitForEvent('download');
    await page.getByTestId('download-report').click();
    const file = await download;
    expect(file.suggestedFilename()).toMatch(/\.pdf$/);
    let head = '';
    for await (const chunk of await file.createReadStream()) {
      head += String(chunk);
      break;
    }
    expect(head.startsWith('%PDF-')).toBe(true);
    await expect(page.getByTestId('report-error')).toHaveCount(0);
  } finally {
    await discard(page, name);
  }
});

test('every page leads with its primary action in view', async ({ page }) => {
  const name = uniqueName('Sweep fold');
  await createSurvey(page, name);
  const surveyId = await surveyIdOf(page);
  try {
    const viewport = page.viewportSize();
    for (const path of ['/', `/reports?survey=${encodeURIComponent(surveyId)}`]) {
      await page.goto(path);
      const primary = page.getByTestId('page-frame').locator('[data-variant="primary"]:visible');
      await expect(primary, `one primary action on ${path}`).toHaveCount(1);
      const box = await primary.boundingBox();
      expect(box, `the primary action on ${path} is laid out`).not.toBeNull();
      expect((box?.y ?? 0) + (box?.height ?? 0), `the primary action on ${path}`).toBeLessThan(
        viewport?.height ?? 0,
      );
    }
  } finally {
    await discard(page, name);
  }
});

test('the rail controls do what they say', async ({ page }) => {
  // Sign-out is first-run.spec.ts's: it ends the worker's shared session.
  const watch = guard(page);
  // Coverage opens on whichever survey the shared store lists first.
  watch.allow(UNWALKED_FLOOR);
  await page.goto('/live');
  const rail = page.getByTestId('sidebar-desktop');

  await rail.getByTestId('rail-help').click();
  await expect(page.getByTestId('page-help-drawer')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(page.getByTestId('page-help-drawer')).toBeHidden();

  await rail.getByTestId('rail-settings').click();
  const settings = page.getByTestId('settings-drawer');
  for (const tab of await settings.getByRole('tab').all()) {
    await tab.click();
    await expect(tab).toHaveAttribute('aria-selected', 'true');
    await expect(settings.getByRole('alert')).toHaveCount(0);
  }
  await page.getByTestId('settings-drawer-close').click();
  await expect(settings).toBeHidden();

  const wide = (await rail.boundingBox())?.width ?? 0;
  await rail.getByTestId('rail-collapse').click();
  await expect.poll(async () => (await rail.boundingBox())?.width ?? 0).toBeLessThan(wide);
  await rail.getByTestId('rail-collapse').click();
  await expect.poll(async () => (await rail.boundingBox())?.width ?? 0).toBe(wide);

  for (const railPage of RAIL_PAGES) {
    await rail.getByTestId(`nav-item-${railPage}`).click();
    await expect(rail.getByTestId(`nav-item-${railPage}`)).toHaveAttribute('aria-current', 'page');
    await expectNoBoundary(page, railPage);
  }
  expect(watch.problems).toEqual([]);
});
