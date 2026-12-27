import type { Locator, Page, Request } from '@playwright/test';
import { expect, test } from './fixtures';
import { createSurvey, surveyRow, uniqueName, walkThreePoints } from './helpers';

/**
 * The three journeys that are not the walk: bring a capture in, tune the
 * analysis, take a deliverable out. Each crosses the daemon/UI seam where the
 * product's defects have lived, and each asserts a value the service computed
 * rather than that a control rendered.
 */

const SCAN_RPC = '/trellis.survey.v1.SurveyService/Scan';
/** LivePage's pollMs. */
const LIVE_POLL_MS = 5000;

/** The layer is a select: pick it by the name the operator reads. */
async function chooseLayer(page: Page, name: string) {
  await page.getByTestId('coverage-metric').selectOption({ label: name });
}

/** The size of the image that an element shows, once the browser has decoded it. */
async function drawnSize(element: Locator, attribute: string) {
  return element.evaluate(async (node, name) => {
    const image = new Image();
    image.src = node.getAttribute(name) ?? '';
    await image.decode();
    return [image.naturalWidth, image.naturalHeight];
  }, attribute);
}

test('imports an AirMapper archive as a survey with its floor plan', async ({ page }) => {
  const name = uniqueName('Imported');
  await page.goto('/');

  // Import is an action on Surveys: the panel opens from its own button, and
  // the hidden input is driven directly.
  await page.getByRole('button', { name: 'Import survey' }).click();
  await page.getByTestId('amp-file-input').setInputFiles('e2e/fixtures/plan-only.amp');
  // The filename is proposed as the name; the operator renames before committing.
  await expect(page.getByLabel('Imported survey name')).toHaveValue('plan-only');
  await page.getByLabel('Imported survey name').fill(name);
  await page.getByRole('button', { name: 'Import', exact: true }).click();

  const result = page.getByTestId('import-result');
  await expect(result).toContainText(`Imported ${name}`);
  // Plan-only fixture: zero samples, one floor recovered from the PNG. The
  // counts are asserted by value; a result that printed the wrong survey's
  // numbers would still be "a result that rendered".
  await expect(result).toContainText('0 samples across 1 floors');

  // The imported survey is listed on the page it was imported from, no
  // navigation needed.
  const row = await surveyRow(page, name);
  // The row is the table's: its counts are the survey's own.
  const tableRow = row.locator('xpath=ancestor::tr');
  await expect(tableRow.locator('td').nth(2)).toHaveText('1');
  await expect(tableRow.locator('td').nth(3)).toHaveText('0');
  await row.click();
  await expect(page.getByTestId('survey-detail')).toContainText('Present');

  // Its plan is there to walk on, to calibrate and to plan access points on.
  // The browser decodes it at the size of the image in the archive.
  await expect(page.getByTestId('floor-plan-status')).toBeVisible();
  for (const surface of ['capture-surface', 'calibration-surface']) {
    await expect
      .poll(() => drawnSize(page.getByTestId(surface).locator('image'), 'href'))
      .toEqual([240, 160]);
  }
  await expect(page.getByTestId('floor-plan-error')).toHaveCount(0);
  await page.getByTestId('plot-coverage').click();
  await chooseLayer(page, 'Predicted signal');
  await expect.poll(() => drawnSize(page.getByTestId('placement-plan'), 'src')).toEqual([240, 160]);
});

test('changing the dead-zone threshold changes the verdict', async ({ page }) => {
  await createSurvey(page, uniqueName('Threshold'));
  await walkThreePoints(page);
  await page.getByTestId('plot-coverage').click();

  const findings = page.getByTestId('coverage-findings');
  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  // The scripted radio's strongest AP cycles -48, -54, -60, -66 dBm, all above
  // the default -75 dBm floor.
  await expect(findings).toContainText('No dead zones below -75 dBm');
  await expect(findings).toHaveAttribute('data-state', 'ok');

  // Raise the floor above every measured point: every point is now a gap.
  await page.getByTestId('coverage-threshold').fill('-40');
  await expect(findings).toContainText('below -40 dBm');
  await expect(findings).toHaveAttribute('data-state', 'warn');
});

test('analyses the SNR layer in dB, on its own threshold', async ({ page }) => {
  await createSurvey(page, uniqueName('SNRThreshold'));
  await walkThreePoints(page);
  await page.getByTestId('plot-coverage').click();

  const findings = page.getByTestId('coverage-findings');
  await expect(findings).toContainText('No dead zones below -75 dBm');

  await chooseLayer(page, 'SNR');

  // The threshold does not follow the operator across: -75 dB of margin is not
  // a number, and the control has to be reading the SNR default instead.
  await expect(page.getByTestId('coverage-threshold')).toHaveValue('20');
  await expect(page.getByTestId('coverage-threshold-unit')).toHaveText('dB');
  await expect(findings).toContainText('SNR margin findings');
  // The scripted radio's strongest AP fades from 39 dB of margin to 21 dB, so
  // all three points clear 20 dB.
  await expect(findings).toContainText('No dead zones below 20 dB');
  await expect(findings).toHaveAttribute('data-state', 'ok');

  // Demand more margin than the walk ever had: now they are findings, and they
  // are about noise rather than about adding access points.
  await page.getByTestId('coverage-threshold').fill('40');
  await expect(findings).toContainText('below 40 dB');
  await expect(findings).not.toContainText('No dead zones');
  await expect(findings).toHaveAttribute('data-state', 'warn');
  await expect(findings).toContainText(/noise|interference|channel/i);

  // Back to RSSI: the dBm threshold is the one it was left at.
  await chooseLayer(page, 'RSSI');
  await expect(page.getByTestId('coverage-threshold')).toHaveValue('-75');
  await expect(page.getByTestId('coverage-threshold-unit')).toHaveText('dBm');
});

test('generates a PDF report for a walked survey', async ({ page }) => {
  const name = uniqueName('Report');
  await createSurvey(page, name);
  await walkThreePoints(page);
  await page.getByTestId('survey-complete').click();

  await page.goto('/reports');
  await page.getByLabel('Survey', { exact: true }).selectOption({ label: name });
  await page.getByLabel('Company name').fill('Mustard Seed Networks');

  const downloadPromise = page.waitForEvent('download');
  await page.getByTestId('generate-report').click();
  const download = await downloadPromise;

  expect(download.suggestedFilename()).toMatch(/^report-.*-survey-report\.pdf$/);
  const stream = await download.createReadStream();
  const head = await new Promise<Buffer>((resolve, reject) => {
    const chunks: Buffer[] = [];
    stream.on('data', (chunk: Buffer) => chunks.push(chunk));
    stream.on('end', () => resolve(Buffer.concat(chunks)));
    stream.on('error', reject);
  });
  // A real PDF from the generator, not an empty or HTML error body.
  expect(head.subarray(0, 5).toString()).toBe('%PDF-');
  expect(head.length).toBeGreaterThan(1024);
});

test('judges the report by the metric and threshold chosen on Reports', async ({ page }) => {
  const name = uniqueName('ReportSNR');
  await createSurvey(page, name);
  await walkThreePoints(page);
  await page.getByTestId('survey-complete').click();

  await page.goto('/reports');
  await page.getByLabel('Survey', { exact: true }).selectOption({ label: name });
  await page.getByRole('radio', { name: 'SNR' }).check({ force: true });
  await expect(page.getByTestId('report-threshold')).toHaveValue('20');
  await expect(page.getByTestId('report-threshold-unit')).toHaveText('dB');
  await page.getByTestId('report-threshold').fill('25');

  // Asserted on the wire: the daemon's half (trellis#666) is pinned by its own
  // test, and what this page owes it is the pair the operator chose.
  const requestPromise = page.waitForRequest((request) =>
    request.url().endsWith('/trellis.survey.v1.SurveyService/GenerateReport'),
  );
  const downloadPromise = page.waitForEvent('download');
  await page.getByTestId('generate-report').click();
  const request = await requestPromise;
  expect(request.postDataJSON().options).toMatchObject({ metric: 'snr', threshold: 25 });
  expect((await downloadPromise).suggestedFilename()).toMatch(/\.pdf$/);
});

test('reads a measured value off the heatmap and zooms it', async ({ page }) => {
  await createSurvey(page, uniqueName('Readout'));
  await walkThreePoints(page);
  await page.getByTestId('plot-coverage').click();

  const image = page.getByTestId('heatmap-image');
  await expect(image).toBeVisible();

  const readout = page.getByTestId('heatmap-readout');
  await expect(readout).toContainText('Point at the surface');

  // Hover the surface. The value comes from the grid the daemon painted with,
  // so this asserts a real dBm reading rather than that a tooltip appeared:
  // the scripted radio's APs run -48 to -66 dBm. A quarter of the way down,
  // through the locator: at 1280x720 the map's lower half sits under the
  // pinned legend, and hover() refuses a point something else covers where a
  // raw mouse move would silently land on the legend.
  const box = await image.boundingBox();
  if (!box) {
    throw new Error('heatmap image has no layout box');
  }
  await image.hover({ position: { x: box.width / 2, y: box.height / 4 } });
  await expect(readout).toHaveText(/-\d+\.\d dBm at \d+, \d+/);

  const viewport = page.getByTestId('heatmap-viewport');
  await expect(viewport).toHaveAttribute('data-zoom', '1');
  await expect(page.getByTestId('zoom-reset')).toBeDisabled();

  // Keyboard, not a click: the controls exist so zoom is reachable without a
  // mouse, and a button that only responds to a pointer would still pass a
  // click-driven check.
  await page.getByTestId('zoom-in').focus();
  await page.keyboard.press('Enter');
  await page.keyboard.press('Enter');
  await expect(viewport).toHaveAttribute('data-zoom', '1.5');
  await expect(page.getByTestId('zoom-level')).toHaveText('150%');

  await page.getByTestId('zoom-reset').click();
  await expect(viewport).toHaveAttribute('data-zoom', '1');

  /* The pinch gesture, and the one assertion jsdom cannot make. React
     registers wheel at the root as a PASSIVE listener, where preventDefault is
     silently ignored and the browser zooms the whole page alongside the
     surface; the component therefore binds its own listener with
     passive: false. Only a real browser enforces that, so defaultPrevented is
     checked here — it is false on a passive listener however the handler is
     written, which is exactly the regression this pins. */
  const zoomedPrevented = await viewport.evaluate((node) => {
    const event = new WheelEvent('wheel', {
      deltaY: -100,
      ctrlKey: true,
      bubbles: true,
      cancelable: true,
    });
    node.dispatchEvent(event);
    return event.defaultPrevented;
  });
  expect(zoomedPrevented).toBe(true);
  await expect(viewport).toHaveAttribute('data-zoom', '1.25');

  // A plain wheel is not the zoom gesture: it must reach the scroll container
  // uncancelled, or the operator loses the ability to move around the plan.
  const scrollPrevented = await viewport.evaluate((node) => {
    const event = new WheelEvent('wheel', { deltaY: -100, bubbles: true, cancelable: true });
    node.dispatchEvent(event);
    return event.defaultPrevented;
  });
  expect(scrollPrevented).toBe(false);
  await expect(viewport).toHaveAttribute('data-zoom', '1.25');
});

test('reads the live airspace and stops taking the radio when paused', async ({ page }) => {
  // The page's clock, so "paused for three poll intervals" is three intervals
  // of the page's own timers rather than a wall-clock wait (G-33).
  await page.clock.install();
  const scans: Request[] = [];
  let scansSettled = 0;
  page.on('request', (request) => {
    if (request.url().endsWith(SCAN_RPC)) {
      scans.push(request);
    }
  });
  const settle = (request: Request) => {
    if (request.url().endsWith(SCAN_RPC)) {
      scansSettled++;
    }
  };
  page.on('requestfinished', settle);
  page.on('requestfailed', settle);
  await page.goto('/live');

  const rollup = page.getByTestId('verdict');
  // The scripted radio is joined to Trellis Lab, whose SNR fades 39 → 21 dB
  // across the cycle and stays above the 20 dB the page calls weak.
  await expect(rollup).toContainText('Connected to Trellis Lab');
  await expect(rollup).toHaveAttribute('data-state', 'ok');

  const rows = page.getByTestId('neighbour-row');
  await expect(rows).toHaveCount(3);

  // Identified by the association, not by position: the scripted radio fades
  // its strongest AP from -48 to -66 dBm, so the joined BSS is the top row for
  // three of every four scans and the second row on the fourth. An assertion on
  // rows.first() passes or fails on which scan the page happened to be showing.
  const associated = page.locator('[data-testid="neighbour-row"][data-associated="true"]');
  await expect(associated).toHaveCount(1);
  await expect(associated).toContainText('Trellis Lab');
  await expect(associated.locator('xpath=ancestor::tr')).toContainText('18%');

  // Strongest first, read off the rendered values rather than assumed from the
  // fixture — the ordering is the server's and this is what checks it.
  const tableRows = page.locator('[data-testid="neighbour-table"] tbody tr');
  const dbm = await tableRows.evaluateAll((tr) =>
    tr.map((row) => Number.parseFloat(row.querySelectorAll('td')[3]?.textContent ?? '')),
  );
  expect(dbm).toEqual([...dbm].sort((a, b) => b - a));

  // The weakest BSS broadcasts no SSID and sits on a DFS channel. It is last
  // under every fade step, since it never moves.
  await expect(tableRows.last()).toContainText('Hidden network');
  await expect(tableRows.last()).toContainText('(DFS)');
  // An AP that sent no BSS Load element must not read as an idle channel, and
  // one heard without a noise figure must not read as a measured margin.
  const lastCells = tableRows.last().locator('td');
  await expect(lastCells.nth(6)).toHaveText('Not reported');
  await expect(lastCells.nth(4)).toHaveText('Not reported');

  // Pausing has to stop the polling, not just relabel the button: the same
  // adapter is what a walk captures with. The joined AP is the one that fades,
  // so its reading is what would move if a poll got through.
  const signal = associated.locator('xpath=ancestor::tr').locator('td').nth(3);
  await page.getByTestId('toggle-polling').click();
  await expect(page.getByTestId('toggle-polling')).toHaveText('Resume scanning');
  await page.clock.pauseAt(await page.evaluate(() => Date.now() + 1000));
  // A scan sent just before the click may still be on its way; the reading to
  // hold is the one on screen once it has landed.
  const scansWhenPaused = scans.length;
  await expect.poll(() => scansSettled).toBe(scansWhenPaused);
  await expect(page.getByTestId('neighbour-row').first()).toBeVisible();
  const held = await signal.textContent();
  await page.clock.runFor(LIVE_POLL_MS * 3);
  await expect(signal).toHaveText(held ?? '');

  // Resuming is the barrier: requests are reported in the order the page
  // made them, so if a scan had slipped out while paused it would be counted
  // before the one resuming sends.
  const resumed = page.waitForRequest((request) => request.url().endsWith(SCAN_RPC));
  await page.getByTestId('toggle-polling').click();
  await page.clock.runFor(LIVE_POLL_MS);
  expect(scans.indexOf(await resumed)).toBe(scansWhenPaused);
});

test('measures throughput at a point and maps it as its own layer', async ({ page }) => {
  const name = uniqueName('Throughput');
  await createSurvey(page, name);

  // No target, no button: the remedy is to name a server, which a click cannot
  // discover.
  await expect(page.getByTestId('measure-throughput')).toHaveCount(0);
  await page.getByTestId('throughput-target').fill('10.44.10.9');
  await page.getByTestId('save-throughput-target').click();
  await expect(page.getByTestId('measure-throughput')).toBeVisible();

  await page.getByTestId('survey-start').click();
  const surface = page.getByTestId('capture-surface');
  await expect(surface).toBeEnabled();

  // A passive point beside an active one, so the layers have to tell them
  // apart rather than rendering everything they hold.
  const box = await surface.boundingBox();
  if (!box) {
    throw new Error('capture surface has no layout box');
  }
  await surface.click({ position: { x: box.width * 0.25, y: box.height * 0.3 } });
  await expect(page.getByTestId('capture-pin')).toHaveCount(1);

  await page.getByTestId('measure-throughput').click();
  await expect(page.getByTestId('capture-status')).toContainText('221.4 Mbps down, 88.2 Mbps up');
  await expect(page.getByTestId('capture-pin')).toHaveCount(2);

  await page.getByTestId('survey-complete').click();
  await page.getByTestId('plot-coverage').click();
  await expect(page.getByTestId('heatmap-image')).toBeVisible();

  // The download layer holds the one measured point, not both: a passive scan
  // measured no throughput, and rendering its signal on this layer would put
  // dBm on a map of Mbps.
  await chooseLayer(page, 'Download speed');
  await expect(page.getByTestId('surface-meta')).toContainText('download');
  await expect(page.getByTestId('surface-meta')).toContainText('1 sample');

  // The dead-zone threshold and its findings speak about dBm. Over a
  // throughput layer they would answer a question nobody asked.
  await expect(page.getByTestId('coverage-threshold')).toHaveCount(0);
  await expect(page.getByTestId('coverage-findings')).toHaveCount(0);
});

test('keeps a failed measurement on the map as an attempt', async ({ page }) => {
  await createSurvey(page, uniqueName('Attempt'));

  // A server that refuses the connection. The measurement fails for the reason
  // an operator's would: not a fake in the UI, a real error out of the meter.
  await page.getByTestId('throughput-target').fill('unreachable.invalid');
  await page.getByTestId('save-throughput-target').click();
  await page.getByTestId('survey-start').click();

  const surface = page.getByTestId('capture-surface');
  await expect(surface).toBeEnabled();
  const box = await surface.boundingBox();
  if (!box) {
    throw new Error('capture surface has no layout box');
  }
  await surface.click({ position: { x: box.width * 0.25, y: box.height * 0.3 } });
  await expect(page.getByTestId('capture-pin')).toHaveCount(1);

  await page.getByTestId('measure-throughput').click();
  await expect(page.getByTestId('capture-error')).toContainText(
    'could not reach the iperf3 server',
  );

  // The attempt is on the map — the operator can see where the survey tried —
  // and it is drawn as an attempt, not as a reading on the colour scale.
  await expect(page.getByTestId('capture-pin')).toHaveCount(2);
  const attempt = page.locator('[data-testid="capture-pin"][data-failure]');
  await expect(attempt).toHaveCount(1);
  await expect(attempt).toContainText('could not reach the iperf3 server');
  await expect(attempt.locator('circle')).toHaveCount(0);

  // And it feeds nothing. The RSSI layer draws the one passive point; the
  // download layer has no samples at all, because the only throughput point on
  // this floor measured nothing — and says so rather than drawing an empty map
  // or a map of the signal.
  await page.getByTestId('survey-complete').click();
  await page.getByTestId('plot-coverage').click();
  await expect(page.getByTestId('heatmap-image')).toBeVisible();
  await chooseLayer(page, 'Download speed');
  await expect(page.getByTestId('surface-message')).toContainText(
    'No Download speed measured on this floor',
  );
  await expect(page.getByTestId('surface-message')).not.toContainText('did not render');
  await expect(page.getByTestId('heatmap-image')).toHaveCount(0);
});

test('uploads a floor plan, calibrates it, and walks on it', async ({ page }) => {
  await createSurvey(page, uniqueName('Plan'));

  // Before a plan there is nothing to calibrate, and the surface is a blank
  // canvas in pixels with no relationship to a building.
  await expect(page.getByTestId('floor-plan-status')).toContainText('No plan on this floor');
  await expect(page.getByTestId('calibrate-floor-plan')).toHaveCount(0);

  await page.getByTestId('floor-plan-input').setInputFiles('e2e/fixtures/ninth-floor.png');
  await expect(page.getByTestId('floor-plan-status')).toContainText('no scale yet');

  // Two marks 400 px apart on the plan, called 10 metres, is 0.025 m per pixel.
  // The reading is stated as a distance a person can check against the
  // building, not as a metres-per-pixel figure nobody can.
  const calibration = page.getByTestId('calibration-surface');
  await expect(calibration).toBeVisible();
  const calibrationBox = await calibration.boundingBox();
  if (calibrationBox === null) {
    throw new Error('the calibration surface is not laid out');
  }
  // Clicked through the locator rather than at page coordinates: the panel sits
  // below the fold, and page.mouse.click takes viewport coordinates, so the
  // same arithmetic lands on whatever happens to be at that height instead.
  // A quarter and three quarters across the surface is 400 px of an 800 px
  // plan, whatever width the panel gives it.
  await calibration.click({
    position: { x: calibrationBox.width * 0.25, y: calibrationBox.height / 2 },
  });
  await calibration.click({
    position: { x: calibrationBox.width * 0.75, y: calibrationBox.height / 2 },
  });
  await expect(page.getByTestId('calibration-prompt')).toContainText('400 px');
  await page.getByTestId('calibration-metres').fill('10');
  await page.getByTestId('calibrate-floor-plan').click();
  await expect(page.getByTestId('floor-plan-status')).toContainText(
    '0.025 m per pixel — the plan is 20.0 m across',
  );

  // The surface is now drawn in the plan's own pixel space, so a click lands
  // where the operator pointed on the drawing. The fixture is 800x600 where the
  // blank surface is 800x500 — a surface that ignored the plan would put the
  // same click 100 px out.
  const surface = page.getByTestId('capture-surface');
  await expect(surface.locator('svg')).toHaveAttribute('viewBox', '0 0 800 600');
  await expect(surface.locator('image')).toHaveCount(1);

  await page.getByTestId('survey-start').click();
  const box = await surface.boundingBox();
  if (!box) {
    throw new Error('capture surface has no layout box');
  }
  await surface.click({ position: { x: box.width * 0.5, y: box.height * 0.5 } });
  await expect(page.getByTestId('capture-pin')).toHaveCount(1);

  // The mark is placed in the plan's own pixels: half way down a 600-pixel
  // plan, not half way down a 500-pixel canvas.
  const at = await page.getByTestId('capture-pin').getAttribute('transform');
  const y = Number(at?.match(/^translate\(\S+ (\S+)\)/)?.[1]);
  expect(y).toBeGreaterThan(280);
  expect(y).toBeLessThan(320);

  await page.getByTestId('survey-complete').click();
});

test('Import survey opens on the Surveys page and takes an AirMagnet export', async ({ page }) => {
  const name = uniqueName('Imported svd');
  await page.goto('/');

  // Folded until asked for, so the page opens on creating a survey.
  const panel = page.getByTestId('survey-import');
  await expect(panel.getByTestId('amp-file-input')).toBeHidden();
  await page.getByRole('button', { name: 'Import survey' }).click();
  await page.getByTestId('amp-file-input').setInputFiles('e2e/fixtures/no-noise-floor.svd');
  await expect(page.getByLabel('Imported survey name')).toHaveValue('no-noise-floor');
  await page.getByLabel('Imported survey name').fill(name);
  await page.getByRole('button', { name: 'Import', exact: true }).click();

  await expect(page.getByTestId('import-result')).toContainText(`Imported ${name}`);
  await expect(await surveyRow(page, name)).toBeVisible();
});
