/**
 * Every story's controls and titles sit on the shared scale, and the key
 * survey and coverage stories match their screenshots at desktop and phone
 * width.
 */

import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import {
  findOffScaleControls,
  findOffScaleTitles,
} from '@mustardseednetworks/ui-shared/e2e/controlScale';
import { expect, type Page, test } from '@playwright/test';

interface StoryIndex {
  entries: Record<string, { id: string; title: string; type: string }>;
}

/** The survey and coverage screens a surveyor spends the day in. */
const SCREENSHOT_TITLES = [
  'Surveys/SurveyList',
  'Surveys/SurveyCreateForm',
  'Surveys/SurveyLifecycle',
  'Coverage/HeatmapSurface',
  'Coverage/CoverageFindings',
  'Live/NeighbourTable',
];

const WIDTHS = [
  { name: 'desktop', width: 1280, height: 800 },
  { name: 'phone', width: 390, height: 844 },
];

async function openStory(page: Page, id: string): Promise<void> {
  await page.goto(`/iframe.html?id=${id}&viewMode=story`, { waitUntil: 'networkidle' });
  // Attached, not visible: a story may render only a portal (a modal) or an
  // empty state into the root.
  await page.locator('#storybook-root > *').first().waitFor({ state: 'attached' });
  await page.evaluate(() => document.fonts.ready);
}

test('every story keeps its controls and titles on the shared scale', async ({ page, request }) => {
  test.setTimeout(10 * 60_000);
  const index = (await (await request.get('/index.json')).json()) as StoryIndex;
  const stories = Object.values(index.entries).filter((e) => e.type === 'story');
  expect(stories.length).toBeGreaterThan(0);

  const offScale: string[] = [];
  for (const story of stories) {
    await openStory(page, story.id);
    for (const c of await findOffScaleControls(page)) {
      offScale.push(`${story.id}: ${c.selector} is ${c.height}px`);
    }
    for (const t of await findOffScaleTitles(page)) {
      offScale.push(`${story.id}: ${t.selector} is ${t.fontSize}/${t.fontWeight}`);
    }
  }
  // The ceiling: the off-scale controls trellis still owes, one line each. A new
  // one fails, and so does one that is fixed until it is dropped from the
  // file, so the list only shrinks. --update-snapshots rewrites it.
  const ceilingPath = resolve(import.meta.dirname, '__screenshots__/off-scale.json');
  if (
    test.info().config.updateSnapshots === 'all' ||
    test.info().config.updateSnapshots === 'changed'
  ) {
    // The first run comes before any screenshot has created the folder.
    mkdirSync(dirname(ceilingPath), { recursive: true });
    writeFileSync(ceilingPath, `${JSON.stringify(offScale.sort(), null, 2)}\n`);
  }
  const ceiling: string[] = existsSync(ceilingPath)
    ? JSON.parse(readFileSync(ceilingPath, 'utf8'))
    : [];
  expect(offScale.sort()).toEqual(ceiling);
});

for (const { name, width, height } of WIDTHS) {
  test(`key sections match their screenshots at ${name} width`, async ({ page, request }) => {
    await page.setViewportSize({ width, height });
    const index = (await (await request.get('/index.json')).json()) as StoryIndex;
    for (const title of SCREENSHOT_TITLES) {
      const story = Object.values(index.entries).find(
        (e) => e.type === 'story' && e.title === title,
      );
      expect(story, `no story titled ${title}`).toBeDefined();
      if (!story) continue;
      await openStory(page, story.id);
      await expect(page).toHaveScreenshot(`${story.id}-${name}.png`, { fullPage: true });
    }
  });
}
