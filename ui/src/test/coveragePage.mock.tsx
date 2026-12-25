/** What the Coverage page's test files share: one survey, its heatmap, the page. */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { CoveragePage } from '@/pages/CoveragePage';

export function renderPage(initialPath = '/coverage') {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[initialPath]}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  }
  return render(<CoveragePage />, { wrapper });
}

export const survey = {
  id: 'svy-1',
  name: 'Head office',
  status: 'complete',
  floorCount: 1,
  sampleCount: 42,
  hasFloorPlan: true,
};

/** A 1x1 PNG's first bytes are enough: the page only encodes what it is given. */
export const heatmapReply = {
  png: new Uint8Array([0x89, 0x50, 0x4e, 0x47]),
  width: 400,
  height: 300,
  min: -91.2,
  max: -41.5,
  sampleCount: 42,
  metric: 'rssi',
  /* 2x2 grid of 200 px cells over the 400x300 image, so a page test that
     renders the surface has something coherent to read from. */
  grid: [-52, -61, -70, -84],
  gridCols: 2,
  gridRows: 2,
  cellSize: 200,
  legend: [
    { value: -100, color: '#808080' },
    { value: -75, color: '#ffcc00' },
    { value: -30, color: '#22aa55' },
  ],
};
