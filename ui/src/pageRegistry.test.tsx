/**
 * Guards the rail <-> registry relationship, which is one-directional
 * here on purpose: every routed page must appear in the rail, but the
 * rail deliberately lists sections whose pages are not built yet, so
 * the reverse assertion the siblings make would fail by design.
 *
 * Both are hooks now that their labels are translated, so the assertions run
 * through renderHook. That makes this a copy check as well as a structural
 * one: a page whose title key is missing from the locale files renders as the
 * raw key and no longer matches its rail entry.
 */

import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, renderHook, screen, waitFor } from '@testing-library/react';
import { Suspense } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';
import { useNavGroups } from '@/navGroups';
import { usePages } from '@/pageRegistry';

vi.mock('@/lib/client', () => ({
  surveyClient: {
    listSurveys: vi.fn().mockResolvedValue({ surveys: [] }),
    generateReport: vi.fn(),
    createSurvey: vi.fn(),
    startSurvey: vi.fn(),
    capturePoint: vi.fn(),
    listSamples: vi.fn(),
    importAirMapper: vi.fn(),
    getHeatmap: vi.fn(),
    getCoverage: vi.fn().mockResolvedValue({
      coverageScore: 0,
      deadZoneCount: 0,
      recommendations: [],
    }),
  },
}));

describe('pageRegistry <-> navGroups', () => {
  it('exposes every routable page in the rail', () => {
    const { result: nav } = renderHook(() => useNavGroups());
    const { result: pages } = renderHook(() => usePages());

    const navPaths = new Set(nav.current.flatMap((group) => group.items.map((item) => item.path)));
    const missing = pages.current.map((page) => page.path).filter((path) => !navPaths.has(path));

    expect(missing, `pages missing from navGroups: ${missing.join(', ')}`).toEqual([]);
  });

  // Help that repeats the header's subtitle adds nothing when opened (#1251).
  it('gives every page help of its own, not its subtitle again', () => {
    const { result: pages } = renderHook(() => usePages());

    const repeats = pages.current
      .filter((page) => page.help === page.description)
      .map((page) => page.path);

    expect(repeats, `pages whose help is their description: ${repeats.join(', ')}`).toEqual([]);
  });

  // The other direction, which was not enforced and let the rail advertise
  // Floors, Interference and Capacity — three analyses with no page behind
  // them. A rail entry is a claim about what the product does.
  it('routes every rail entry to a page that exists', () => {
    const { result: nav } = renderHook(() => useNavGroups());
    const { result: pages } = renderHook(() => usePages());

    const pagePaths = new Set(pages.current.map((page) => page.path));
    const dangling = nav.current
      .flatMap((group) => group.items.map((item) => item.path))
      .filter((path) => !pagePaths.has(path));

    expect(dangling, `rail entries with no page: ${dangling.join(', ')}`).toEqual([]);
  });

  it('titles each page the same as its rail entry', () => {
    const { result: nav } = renderHook(() => useNavGroups());
    const { result: pages } = renderHook(() => usePages());

    const railLabel = new Map(
      nav.current.flatMap((group) => group.items.map((item) => [item.path, item.label] as const)),
    );
    for (const page of pages.current) {
      expect(page.title, `${page.path} title`).toBe(railLabel.get(page.path));
    }
  });

  /* trellis#476: Surveys was the one page with no subtitle, so its header sat
     a line shorter than every other page's. The type now requires one, which
     is the real guard; this asserts the copy behind it resolves. */
  it('gives every page a subtitle that is copy rather than a raw key', () => {
    const { result: pages } = renderHook(() => usePages());
    for (const page of pages.current) {
      expect(page.description, `${page.path} description`).not.toBe('');
      expect(page.description, `${page.path} description`).not.toContain('.json');
      expect(page.description, `${page.path} description`).not.toMatch(/^pages:/);
    }
  });

  it('resolves titles to copy rather than to raw keys', () => {
    const { result: pages } = renderHook(() => usePages());
    for (const page of pages.current) {
      expect(page.title, `${page.path} title`).not.toContain('.');
      expect(page.title, `${page.path} title`).not.toBe('');
    }
  });
});

/**
 * CI's phone-width job visits a hand-listed set of routes: the reusable
 * workflow cannot read this registry. A page added here but not there would
 * ship without ever being checked at 390px, with the job still green.
 */
describe('pageRegistry <-> phone-width routes', () => {
  it('checks every registered page at phone width', () => {
    const ci = readFileSync(resolve(import.meta.dirname, '../../.github/workflows/ci.yml'), 'utf8');
    const job = ci.slice(ci.indexOf('\n  phone-width:\n'));
    const routes = /^ {6}routes: '(.+)'$/m.exec(job)?.[1];
    expect(routes, 'phone-width job has no routes input').toBeDefined();

    const { result: pages } = renderHook(() => usePages());
    expect((JSON.parse(routes ?? '[]') as string[]).sort()).toEqual(
      pages.current.map((page) => page.path).sort(),
    );
  });
});

// Load the pages' code with this file, so the wait below measures rendering
// and not Vite compiling a page on its first import.
import.meta.glob('./pages/*Page.tsx', { eager: true });

/**
 * Each page.component is now React.lazy(), which resolves through a dynamic
 * import().then() mapping to the page's named export (see pageRegistry.tsx).
 * A typo in that mapping — the wrong export name, or an import path that
 * does not exist — throws only once React actually tries to render the lazy
 * component, which none of the per-page tests do (they import the named
 * export directly). This mounts each entry behind its own Suspense boundary
 * so a broken lazy mapping fails here instead of shipping silently.
 */
describe('pageRegistry lazy component mapping', () => {
  it("resolves every page's lazy component to real content", async () => {
    const { result: pages } = renderHook(() => usePages());
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    for (const page of pages.current) {
      const { unmount, container } = render(
        <QueryClientProvider client={client}>
          <MemoryRouter initialEntries={[page.path]}>
            <Suspense fallback="pending">
              <page.component />
            </Suspense>
          </MemoryRouter>
        </QueryClientProvider>,
      );

      await waitFor(
        () => {
          expect(screen.queryByText('pending')).not.toBeInTheDocument();
        },
        { timeout: 5000 },
      );
      expect(container, `${page.path} rendered nothing`).not.toBeEmptyDOMElement();

      unmount();
    }
    // Four sequential mounts, each waiting out its own lazy import and
    // data fetch; the default 5s test timeout is tight for that under load.
  }, 15000);
});
