/**
 * Coverage — the Canvas page.
 *
 * These pin the things the page exists to get right: the image is described by
 * the scale the service painted it with, a failure says which failure it was
 * instead of rendering an empty floor, and each metric's dead-zone threshold
 * stays in that metric's own unit.
 */
import { Code, ConnectError } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { connectFailure } from '@/test/connectFailure';
import { CoveragePage } from './CoveragePage';

const listSurveys = vi.fn();
const listFloors = vi.fn();
const getHeatmap = vi.fn();
const getCoverage = vi.fn();
const getFloorPlanImage = vi.fn();
const listAPPlacements = vi.fn();
const listCombinedMaps = vi.fn();
const listWalksOnPlan = vi.fn();
const createCombinedMap = vi.fn();
const updateCombinedMap = vi.fn();
const deleteCombinedMap = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    listSurveys: (req: unknown) => listSurveys(req),
    listFloors: (req: unknown) => listFloors(req),
    getHeatmap: (req: unknown) => getHeatmap(req),
    getCoverage: (req: unknown) => getCoverage(req),
    getFloorPlanImage: (req: unknown) => getFloorPlanImage(req),
    listAPPlacements: (req: unknown) => listAPPlacements(req),
    listCombinedMaps: (req: unknown) => listCombinedMaps(req),
    listWalksOnPlan: (req: unknown) => listWalksOnPlan(req),
    createCombinedMap: (req: unknown) => createCombinedMap(req),
    updateCombinedMap: (req: unknown) => updateCombinedMap(req),
    deleteCombinedMap: (req: unknown) => deleteCombinedMap(req),
  },
}));

/** The layer is a select, so a layer is chosen by the name an operator reads. */
function chooseMetric(name: string) {
  const select = screen.getByTestId('coverage-metric');
  const option = within(select).getByRole('option', { name });
  fireEvent.change(select, { target: { value: (option as HTMLOptionElement).value } });
}

function renderPage(initialPath = '/coverage') {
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

const survey = {
  id: 'svy-1',
  name: 'Head office',
  status: 'complete',
  floorCount: 1,
  sampleCount: 42,
  hasFloorPlan: true,
};

/** A 1x1 PNG's first bytes are enough: the page only encodes what it is given. */
const heatmapReply = {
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

beforeEach(() => {
  listSurveys.mockReset();
  listFloors.mockReset();
  getHeatmap.mockReset();
  getCoverage.mockReset();
  listSurveys.mockResolvedValue({ surveys: [survey] });
  listFloors.mockResolvedValue({ floors: [] });
  getHeatmap.mockResolvedValue(heatmapReply);
  getCoverage.mockResolvedValue({ coverageScore: 82.4, deadZoneCount: 2, recommendations: [] });
  getFloorPlanImage.mockResolvedValue({ image: heatmapReply.png, width: 400, height: 300 });
  listAPPlacements.mockResolvedValue({ placements: [] });
  listCombinedMaps.mockReset();
  listCombinedMaps.mockResolvedValue({ maps: [] });
  createCombinedMap.mockReset();
  updateCombinedMap.mockReset();
});

describe('CoveragePage', () => {
  it('draws the legend from the scale the service painted the image with', async () => {
    const { container } = renderPage();

    expect(await screen.findByTestId('heatmap-image')).toBeInTheDocument();
    const gradient = container.querySelector('[data-testid="legend-gradient"]');
    /* -75 sits halfway between -100 and -30 by value but is the middle of
       three stops by index; the gradient has to place it by value. */
    expect(gradient?.getAttribute('style')).toContain('rgb(255, 204, 0) 35.7%');
    expect(screen.getByText('-100 dBm')).toBeInTheDocument();
  });

  it('reports the coverage verdict as a sentence about this floor', async () => {
    renderPage();

    expect(await screen.findByText('2 dead zones below -75 dBm')).toBeInTheDocument();
    /* The service sends a percentage; rendering 82.4 as 8240% was the bug. */
    expect(screen.getByText('82%')).toBeInTheDocument();
    expect(screen.getByTestId('coverage-findings')).toHaveAttribute('data-state', 'warn');
  });

  it('says which failure happened rather than showing an empty floor', async () => {
    getHeatmap.mockRejectedValue(
      connectFailure('the renderer ran out of memory', Code.Internal, { code: 'internal' }),
    );

    renderPage();

    await waitFor(() =>
      expect(screen.getByTestId('surface-message')).toHaveTextContent(
        'The heatmap did not render: the renderer ran out of memory',
      ),
    );
    expect(screen.queryByTestId('heatmap-image')).not.toBeInTheDocument();
  });

  it('refuses to print coverage figures it does not have', async () => {
    getCoverage.mockRejectedValue(new Error('service unavailable'));

    renderPage();

    const findings = await screen.findByTestId('coverage-findings');
    await waitFor(() => expect(findings).toHaveTextContent('Coverage analysis is not arriving'));
    expect(findings).toHaveAttribute('data-state', 'unknown');
    expect(findings).not.toHaveTextContent('0%');
  });

  it('names the empty case as empty, not as a floor with no signal', async () => {
    listSurveys.mockResolvedValue({ surveys: [] });

    renderPage();

    // Nothing to plot is an empty state with one way forward, not a toolbar
    // over a blank canvas and a findings card that says "no data".
    expect(await screen.findByTestId('empty-state')).toHaveTextContent('No surveys to plot');
    expect(screen.getByRole('link', { name: 'Go to Surveys' })).toHaveAttribute('href', '/');
    expect(screen.queryByTestId('coverage-toolbar')).not.toBeInTheDocument();
    expect(screen.queryByTestId('coverage-findings')).not.toBeInTheDocument();
    expect(screen.queryByText(/all clear/i)).not.toBeInTheDocument();
    expect(getHeatmap).not.toHaveBeenCalled();
  });

  it('analyses the survey the URL names, so a link opens the floor it promised', async () => {
    listSurveys.mockResolvedValue({ surveys: [survey, { ...survey, id: 'svy-2', name: 'Depot' }] });

    renderPage('/coverage?survey=svy-2');

    await waitFor(() =>
      expect(getHeatmap).toHaveBeenCalledWith({ surveyId: 'svy-2', metric: 'rssi', floorId: '' }),
    );
  });

  /**
   * Metrics — the analysis speaks about RSSI and SNR, and they are different
   * questions with different units. The threshold of one is meaningless under
   * the other, so the control must not carry a number across.
   */
  it("analyses the SNR map in dB, and keeps the layers' thresholds apart", async () => {
    renderPage();
    await screen.findByTestId('coverage-findings');
    expect(screen.getByTestId('coverage-threshold-unit')).toHaveTextContent('dBm');
    expect(screen.getByTestId('coverage-threshold')).toHaveValue(-75);

    chooseMetric('SNR');

    await waitFor(() =>
      expect(getCoverage).toHaveBeenCalledWith({
        surveyId: 'svy-1',
        metric: 'snr',
        threshold: 20,
        floorId: '',
      }),
    );
    expect(screen.getByTestId('coverage-threshold-unit')).toHaveTextContent('dB');
    expect(screen.getByTestId('coverage-threshold')).toHaveValue(20);
    expect(screen.getByTestId('coverage-findings')).toHaveTextContent(/SNR margin findings/i);
    expect(await screen.findByText('2 dead zones below 20 dB')).toBeInTheDocument();

    // A threshold set under SNR stays under SNR: the dBm box is still -75.
    fireEvent.change(screen.getByTestId('coverage-threshold'), { target: { value: '25' } });
    chooseMetric('RSSI');
    await waitFor(() => expect(screen.getByTestId('coverage-threshold')).toHaveValue(-75));
    expect(screen.getByTestId('coverage-threshold-unit')).toHaveTextContent('dBm');
    for (const call of getCoverage.mock.calls) {
      if (call[0].metric === 'rssi') {
        expect(call[0].threshold).toBeLessThan(0);
      } else {
        expect(call[0].threshold).toBeGreaterThan(0);
      }
    }
  });

  /*
   * A walk on a radio that reports no noise floor has signal and no SNR
   * (#600). The service says so with FailedPrecondition, and the page must
   * read that as a fact about the survey rather than as the service failing
   * (#607) — on both the findings panel and the surface.
   */
  it('reads an unmeasured SNR layer as a fact about the survey, not a failure', async () => {
    renderPage();
    await screen.findByTestId('coverage-findings');
    const unmeasured = new ConnectError(
      'the survey did not measure this metric: snr',
      Code.FailedPrecondition,
    );
    getHeatmap.mockRejectedValue(unmeasured);
    getCoverage.mockRejectedValue(unmeasured);

    chooseMetric('SNR');

    const findings = screen.getByTestId('coverage-findings');
    await waitFor(() => expect(findings).toHaveTextContent('No SNR measured on this floor'));
    expect(findings).toHaveTextContent('reports no noise floor');
    expect(findings).not.toHaveTextContent('not arriving');
    expect(findings).toHaveAttribute('data-state', 'unknown');

    const surface = screen.getByTestId('surface-message');
    expect(surface).toHaveTextContent('No SNR measured on this floor');
    expect(surface).not.toHaveTextContent('did not render');
    expect(surface).not.toHaveClass('text-status-error');
  });

  it('does not ask for a measured layer of a survey nobody walked', async () => {
    listSurveys.mockResolvedValue({ surveys: [{ ...survey, sampleCount: 0 }] });
    // Named in the URL, so the page knows which survey before the list answers.
    renderPage('/coverage?survey=svy-1');

    const findings = await screen.findByTestId('coverage-findings');
    expect(findings).toHaveTextContent('No RSSI measured on this floor');
    expect(screen.getByTestId('surface-message')).toHaveTextContent(
      'No RSSI measured on this floor',
    );

    // The SNR body explains an adapter with no noise floor, which is not why
    // a survey nobody walked has no SNR.
    chooseMetric('SNR');
    await waitFor(() => expect(findings).toHaveTextContent('No SNR measured on this floor'));
    expect(findings).not.toHaveTextContent('reports no noise floor');
    expect(getHeatmap).not.toHaveBeenCalled();
    expect(getCoverage).not.toHaveBeenCalled();
  });

  it('keeps a real heatmap failure an error on the SNR layer', async () => {
    renderPage();
    await screen.findByTestId('coverage-findings');
    getHeatmap.mockRejectedValue(new ConnectError('boom', Code.Internal));

    chooseMetric('SNR');

    await waitFor(() =>
      expect(screen.getByTestId('surface-message')).toHaveTextContent('The heatmap did not render'),
    );
    expect(within(screen.getByTestId('surface-message')).getByRole('alert')).toBeInTheDocument();
  });

  it('drops the threshold and the findings on a layer the analysis cannot speak about', async () => {
    renderPage();
    await screen.findByTestId('coverage-findings');

    chooseMetric('Download speed');

    await waitFor(() =>
      expect(getHeatmap).toHaveBeenCalledWith(expect.objectContaining({ metric: 'download' })),
    );
    // The service refuses a metric it has no dead-zone rule for, so the page
    // must not ask: there is no throughput finding to show.
    expect(screen.queryByTestId('coverage-threshold')).toBeNull();
    expect(screen.queryByTestId('coverage-findings')).toBeNull();
    for (const call of getCoverage.mock.calls) {
      expect(call[0].metric).not.toBe('download');
    }
    // The map is a real reading and keeps rendering.
    expect(await screen.findByTestId('surface-meta')).toBeInTheDocument();
  });

  it('names the metric its findings are about', async () => {
    renderPage();

    const findings = await screen.findByTestId('coverage-findings');
    expect(findings).toHaveTextContent(/RSSI coverage findings/i);
  });

  /**
   * Floors — the picker exists so a multi-floor survey can be read one storey
   * at a time. The service answers about the active floor when a request names
   * none, so an unnamed floor must stay unnamed rather than being filled in.
   */
  describe('floors', () => {
    const twoFloors = { ...survey, floorCount: 2 };
    const floors = [
      {
        id: 'flr-basement',
        name: 'Basement',
        level: -1,
        sampleCount: 3,
        hasFloorPlan: false,
        isActive: false,
      },
      {
        id: 'flr-ground',
        name: 'Floor 1',
        level: 0,
        sampleCount: 2,
        hasFloorPlan: true,
        isActive: true,
      },
    ];

    it('does not ask for floors a single-floor survey cannot have', async () => {
      renderPage();

      await waitFor(() => expect(getHeatmap).toHaveBeenCalled());
      expect(listFloors).not.toHaveBeenCalled();
      expect(screen.queryByTestId('coverage-floor')).not.toBeInTheDocument();
      // Empty, not the active floor's id: the page does not know it.
      expect(getHeatmap).toHaveBeenCalledWith({ surveyId: 'svy-1', metric: 'rssi', floorId: '' });
    });

    it('analyses the floor the picker names, heatmap and coverage together', async () => {
      listSurveys.mockResolvedValue({ surveys: [twoFloors] });
      listFloors.mockResolvedValue({ floors });

      renderPage('/coverage?survey=svy-1');

      const picker = await screen.findByTestId('coverage-floor');
      // The active floor is the selection until someone chooses otherwise.
      expect(picker).toHaveValue('');

      fireEvent.change(picker, { target: { value: 'flr-basement' } });

      await waitFor(() =>
        expect(getHeatmap).toHaveBeenCalledWith({
          surveyId: 'svy-1',
          metric: 'rssi',
          floorId: 'flr-basement',
        }),
      );
      // Coverage follows the same floor: a score for one storey beside a
      // picture of another is the defect this guards.
      await waitFor(() =>
        expect(getCoverage).toHaveBeenCalledWith({
          surveyId: 'svy-1',
          metric: 'rssi',
          threshold: -75,
          floorId: 'flr-basement',
        }),
      );
    });

    it('falls back to the active floor when the URL names one this survey lacks', async () => {
      listSurveys.mockResolvedValue({ surveys: [twoFloors] });
      listFloors.mockResolvedValue({ floors });

      renderPage('/coverage?survey=svy-1&floor=flr-of-another-survey');

      await waitFor(() => expect(screen.getByTestId('heatmap-image')).toBeInTheDocument());
      for (const call of getHeatmap.mock.calls) {
        expect(call[0].floorId).not.toBe('flr-of-another-survey');
      }
    });
  });

  /* T-C24 draws one access point's map when the request names its BSSID;
     these pin that the page offers the floor's APs and sends the one chosen. */
  describe('one access point', () => {
    const accessPoints = [
      { bssid: '02:00:00:00:00:01', ssid: 'Trellis Lab', channel: 36, samples: 3 },
      { bssid: '02:00:00:00:00:03', ssid: '', channel: 100, samples: 3 },
    ];

    beforeEach(() => {
      getHeatmap.mockResolvedValue({ ...heatmapReply, accessPoints });
    });

    function lastRequest(mock: typeof getHeatmap) {
      return mock.mock.calls.at(-1)?.[0];
    }

    it('lists the heard access points by network name and channel', async () => {
      renderPage();

      const select = await screen.findByTestId('coverage-access-point');
      const options = Array.from(select.querySelectorAll('option')).map((o) => o.textContent);
      expect(options).toEqual([
        'All access points',
        'Trellis Lab · channel 36 · 02:00:00:00:00:01',
        'Hidden network · channel 100 · 02:00:00:00:00:03',
      ]);
      expect(screen.getByLabelText('Access point')).toBe(select);
    });

    it('sends the chosen BSSID to the map and the findings, and none for all', async () => {
      renderPage();

      const select = await screen.findByTestId('coverage-access-point');
      expect(lastRequest(getHeatmap)).not.toHaveProperty('bssid');

      fireEvent.change(select, { target: { value: '02:00:00:00:00:01' } });
      await waitFor(() =>
        expect(lastRequest(getHeatmap)).toEqual({
          surveyId: 'svy-1',
          metric: 'rssi',
          floorId: '',
          bssid: '02:00:00:00:00:01',
        }),
      );
      await waitFor(() =>
        expect(lastRequest(getCoverage)).toEqual({
          surveyId: 'svy-1',
          metric: 'rssi',
          threshold: -75,
          floorId: '',
          bssid: '02:00:00:00:00:01',
        }),
      );

      // Back to the whole floor: both requests drop the field, not send ''.
      getHeatmap.mockClear();
      getCoverage.mockClear();
      fireEvent.change(select, { target: { value: '' } });
      chooseMetric('SNR');
      await waitFor(() => expect(lastRequest(getHeatmap)).toMatchObject({ metric: 'snr' }));
      expect(lastRequest(getHeatmap)).not.toHaveProperty('bssid');
      await waitFor(() => expect(lastRequest(getCoverage)).toMatchObject({ metric: 'snr' }));
      expect(lastRequest(getCoverage)).not.toHaveProperty('bssid');
    });

    it('keeps the way back when the chosen AP has no reading for the layer', async () => {
      getHeatmap.mockImplementation((req: { metric: string; bssid?: string }) =>
        req.bssid === undefined
          ? Promise.resolve({ ...heatmapReply, metric: req.metric, accessPoints })
          : Promise.reject(new ConnectError('no SNR measured', Code.FailedPrecondition)),
      );
      renderPage();

      await screen.findByTestId('coverage-metric');
      chooseMetric('SNR');
      fireEvent.change(await screen.findByTestId('coverage-access-point'), {
        target: { value: '02:00:00:00:00:03' },
      });

      await waitFor(() =>
        expect(screen.getByTestId('surface-message')).toHaveTextContent('No SNR measured'),
      );
      const select = screen.getByTestId('coverage-access-point');
      expect(select).toHaveValue('02:00:00:00:00:03');
      fireEvent.change(select, { target: { value: '' } });
      expect(await screen.findByTestId('heatmap-image')).toBeInTheDocument();
    });

    it('offers no AP choice on the throughput layer, which has no per-AP reading', async () => {
      renderPage();

      const select = await screen.findByTestId('coverage-access-point');
      fireEvent.change(select, { target: { value: '02:00:00:00:00:01' } });
      chooseMetric('Download speed');

      await waitFor(() => expect(lastRequest(getHeatmap)).toMatchObject({ metric: 'download' }));
      expect(lastRequest(getHeatmap)).not.toHaveProperty('bssid');
      expect(screen.queryByTestId('coverage-access-point')).not.toBeInTheDocument();
    });
  });

  describe('the predicted layer', () => {
    it('asks for the chosen band, and only the predicted layer carries one', async () => {
      renderPage();

      await screen.findByTestId('coverage-metric');
      chooseMetric('Predicted signal');
      await waitFor(() =>
        expect(getHeatmap).toHaveBeenCalledWith(
          expect.objectContaining({ metric: 'predicted_rssi', band: '5 GHz' }),
        ),
      );
      fireEvent.change(screen.getByTestId('coverage-band'), { target: { value: '6 GHz' } });
      await waitFor(() =>
        expect(getHeatmap).toHaveBeenCalledWith(
          expect.objectContaining({ metric: 'predicted_rssi', band: '6 GHz' }),
        ),
      );
      for (const [request] of getHeatmap.mock.calls) {
        expect(request.band === undefined).toBe(request.metric !== 'predicted_rssi');
      }

      chooseMetric('RSSI');
      expect(screen.queryByTestId('coverage-band')).not.toBeInTheDocument();
    });

    it('swaps the findings for the planned APs, with no dead-zone analysis', async () => {
      renderPage();

      await screen.findByTestId('coverage-metric');
      chooseMetric('Predicted signal');
      expect(await screen.findByTestId('placement-panel')).toBeInTheDocument();
      expect(screen.queryByTestId('coverage-findings')).not.toBeInTheDocument();
      expect(screen.queryByTestId('coverage-threshold')).not.toBeInTheDocument();
      expect(getCoverage).not.toHaveBeenCalledWith(
        expect.objectContaining({ metric: 'predicted_rssi' }),
      );
    });
  });

  describe('the prediction error layer', () => {
    it('is offered, and drawn as a map for the chosen band with no findings', async () => {
      renderPage();

      await screen.findByTestId('coverage-metric');
      chooseMetric('Prediction error');
      await waitFor(() =>
        expect(getHeatmap).toHaveBeenCalledWith(
          expect.objectContaining({ metric: 'predicted_delta', band: '5 GHz' }),
        ),
      );
      fireEvent.change(screen.getByTestId('coverage-band'), { target: { value: '2.4 GHz' } });
      await waitFor(() =>
        expect(getHeatmap).toHaveBeenCalledWith(
          expect.objectContaining({ metric: 'predicted_delta', band: '2.4 GHz' }),
        ),
      );
      expect(await screen.findByTestId('surface-meta')).toBeInTheDocument();
      expect(screen.queryByTestId('placement-panel')).not.toBeInTheDocument();
      expect(screen.queryByTestId('coverage-findings')).not.toBeInTheDocument();
      expect(getCoverage).not.toHaveBeenCalledWith(
        expect.objectContaining({ metric: 'predicted_delta' }),
      );
    });

    it("quotes the service's reason when there is nothing to compare", async () => {
      renderPage();
      await screen.findByTestId('coverage-findings');
      getHeatmap.mockRejectedValue(
        new ConnectError(
          "no walked point heard a placed AP's BSSID on 5 GHz",
          Code.FailedPrecondition,
        ),
      );

      chooseMetric('Prediction error');

      const surface = await screen.findByText("no walked point heard a placed AP's BSSID on 5 GHz");
      expect(surface.parentElement).not.toHaveClass('text-status-error');
    });
  });
});

describe('CoveragePage with a combined map', () => {
  const laptop = { model: 'Laptop card', name: 'wlan0', mode: 'managed' };
  const walkOf = (id: string, surveyName: string, readings: number) => ({
    surveyId: `svy-${id}`,
    floorId: `flr-${id}`,
    surveyName,
    floorName: 'Ground',
    readings,
    adapters: [laptop],
  });
  const first = walkOf('1', 'Head office', 42);
  const second = walkOf('2', 'Second walk', 20);
  const map = {
    id: 'map-1',
    name: 'Both cards',
    walks: [first, second],
    mainFloorId: '',
    revision: 'rev-1',
  };
  const mainPart = {
    adapter: laptop,
    unitKnown: true,
    floorIds: ['flr-1'],
    readings: 42,
    versions: [{ driver: 'iwlwifi', driverVersion: '6.1', firmware: '' }],
    commonPlaces: 0,
  };
  const otherPart = {
    ...mainPart,
    unitKnown: false,
    floorIds: ['flr-2'],
    readings: 20,
    commonPlaces: 14,
    medianDifferenceDb: -6.2,
  };
  const combined = { adapters: [mainPart, otherPart], owner: [0, 0, 1, 1], leftOut: [] };

  beforeEach(() => {
    listCombinedMaps.mockResolvedValue({ maps: [map] });
    getHeatmap.mockResolvedValue({ ...heatmapReply, combined });
  });

  it('opens from the survey list with its own layers and findings', async () => {
    renderPage();
    await screen.findByTestId('heatmap-image');
    fireEvent.change(screen.getByTestId('coverage-survey'), { target: { value: 'map:map-1' } });

    const panel = await screen.findByTestId('combined-map');
    expect(panel).toHaveTextContent('Both cards');
    expect(getHeatmap).toHaveBeenCalledWith({ combinedMapId: 'map-1', metric: 'rssi' });
    expect(getCoverage).toHaveBeenCalledWith(
      expect.objectContaining({ combinedMapId: 'map-1', metric: 'rssi' }),
    );
    expect(
      within(screen.getByTestId('coverage-metric'))
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).not.toContain('Predicted signal');
  });

  it('says whose readings are shown and how the adapters differ', async () => {
    renderPage('/coverage?map=map-1');

    const [main, other] = await screen.findAllByTestId('combined-adapter');
    expect(main).toHaveTextContent('1. Laptop card');
    expect(main).toHaveTextContent('42 readings: Head office');
    expect(other).toHaveTextContent('it read 6 dB lower than the main adapter');
    expect(other).toHaveTextContent('the middle value of 14 places');
    expect(other).toHaveTextContent('does not say which unit');
    expect(main).not.toHaveTextContent('does not say which unit');
    const [mainKey, otherKey] = screen.getAllByTestId('combined-hatching');
    expect(mainKey?.style.backgroundImage).toBe('');
    expect(otherKey?.style.backgroundImage).toContain('repeating-linear-gradient');
  });

  it('gives no figure from too few places, and names what changed', async () => {
    const { medianDifferenceDb: _, ...fewPlaces } = otherPart;
    getHeatmap.mockResolvedValue({
      ...heatmapReply,
      combined: {
        ...combined,
        adapters: [
          {
            ...mainPart,
            versions: [
              ...mainPart.versions,
              { driver: 'iwlwifi', driverVersion: '6.2', firmware: '' },
            ],
          },
          fewPlaces,
        ],
        leftOut: [{ walk: { ...second, surveyName: 'Old plan' }, mismatch: 'plan' }],
      },
    });
    renderPage('/coverage?map=map-1');

    const [main, other] = await screen.findAllByTestId('combined-adapter');
    expect(other).toHaveTextContent('Too few common places');
    expect(main).toHaveTextContent('iwlwifi 6.1; iwlwifi 6.2');
    expect(screen.getByTestId('combined-map')).toHaveTextContent(
      '“Old plan” is not on this map: its floor plan was replaced.',
    );
  });

  it('changes the walks from one that is on the map, not from a main walk that left it', async () => {
    const third = walkOf('3', 'Third walk', 9);
    listCombinedMaps.mockResolvedValue({
      maps: [{ ...map, walks: [first, second, third], mainFloorId: 'flr-1' }],
    });
    getHeatmap.mockResolvedValue({
      ...heatmapReply,
      combined: {
        adapters: [{ ...mainPart, floorIds: ['flr-2', 'flr-3'] }],
        owner: [0, 0, 0, 0],
        leftOut: [{ walk: first, mismatch: 'plan' }],
      },
    });
    listWalksOnPlan.mockImplementation(async ({ floorId }: { floorId: string }) => ({
      walks: (floorId === 'flr-1' ? [first] : [second, third]).map((walk) => ({
        walk,
        sameScale: true,
      })),
    }));
    renderPage('/coverage?map=map-1');
    await screen.findByTestId('combined-adapter');
    fireEvent.click(screen.getByTestId('combined-change'));

    const boxes = await screen.findAllByRole('checkbox', { checked: true });
    expect(boxes).toHaveLength(2);
    expect(screen.getByTestId('combine-gone')).toHaveTextContent('“Head office · Ground”');
    expect(
      within(screen.getByTestId('combine-main')).getByRole('option', {
        name: 'Second walk · Ground',
      }),
    ).toBeInTheDocument();
  });

  it('asks for no map when none of its walks has readings', async () => {
    listCombinedMaps.mockResolvedValue({
      maps: [{ ...map, walks: [{ ...first, readings: 0 }] }],
    });
    renderPage('/coverage?map=map-1');

    expect(await screen.findByText('This map has no walk with readings left')).toBeInTheDocument();
    expect(screen.getByTestId('combined-delete')).toBeInTheDocument();
    expect(screen.getByText(/^Its walks have no readings/)).toBeInTheDocument();
    expect(getHeatmap).not.toHaveBeenCalled();
  });

  it('does not offer to change a map whose walks were all deleted', async () => {
    listCombinedMaps.mockResolvedValue({ maps: [{ ...map, walks: [] }] });
    renderPage('/coverage?map=map-1');

    expect(await screen.findByText(/^Every walk on it was deleted/)).toBeInTheDocument();
    expect(screen.queryByTestId('combined-change')).not.toBeInTheDocument();
  });

  it('makes a map from the walks chosen, and opens it', async () => {
    listCombinedMaps.mockResolvedValue({ maps: [] });
    const scaled = walkOf('3', 'Other scale', 9);
    listWalksOnPlan.mockResolvedValue({
      walks: [
        { walk: first, sameScale: true },
        { walk: second, sameScale: true },
        { walk: scaled, sameScale: false },
      ],
    });
    createCombinedMap.mockImplementation(async () => {
      listCombinedMaps.mockResolvedValue({ maps: [map] });
      return { map };
    });
    renderPage();
    fireEvent.click(await screen.findByTestId('combine-open'));

    const boxes = await screen.findAllByRole('checkbox');
    expect(boxes.map((box) => (box as HTMLInputElement).checked)).toEqual([true, false, false]);
    expect(boxes[2]).toBeDisabled();
    fireEvent.change(screen.getByTestId('combine-name'), { target: { value: 'Both cards' } });
    expect(screen.getByTestId('combine-save')).toBeDisabled();
    fireEvent.click(boxes[1] as HTMLElement);
    fireEvent.change(screen.getByTestId('combine-main'), { target: { value: 'flr-2' } });
    fireEvent.click(screen.getByTestId('combine-save'));

    expect(await screen.findByTestId('combined-map')).toBeInTheDocument();
    expect(createCombinedMap).toHaveBeenCalledWith({
      name: 'Both cards',
      walks: [
        { surveyId: 'svy-1', floorId: 'flr-1' },
        { surveyId: 'svy-2', floorId: 'flr-2' },
      ],
      mainFloorId: 'flr-2',
    });
  });

  it('keeps the choice and says why when a change is refused', async () => {
    listWalksOnPlan.mockResolvedValue({
      walks: [
        { walk: first, sameScale: true },
        { walk: second, sameScale: true },
      ],
    });
    updateCombinedMap.mockRejectedValue(
      connectFailure('the map was changed elsewhere', Code.AlreadyExists, { code: 'conflict' }),
    );
    renderPage('/coverage?map=map-1');
    fireEvent.click(await screen.findByTestId('combined-change'));
    fireEvent.change(await screen.findByTestId('combine-name'), { target: { value: 'New' } });
    fireEvent.click(screen.getByTestId('combine-save'));

    expect(await screen.findByTestId('combine-error')).toHaveTextContent(
      'the map was changed elsewhere',
    );
    expect(screen.getByTestId('combine-name')).toHaveValue('New');
    expect(updateCombinedMap).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'map-1', revision: 'rev-1', name: 'New' }),
    );
  });

  it('names a walk deleted while its map is changed, and then saves without it', async () => {
    const third = walkOf('3', 'Third walk', 9);
    const three = { ...map, walks: [first, second, third] };
    const usable = (...walks: (typeof first)[]) => ({
      walks: walks.map((walk) => ({ walk, sameScale: true })),
    });
    listCombinedMaps.mockResolvedValue({ maps: [three] });
    listWalksOnPlan.mockResolvedValue(usable(first, second, third));
    updateCombinedMap.mockImplementationOnce(async () => {
      /* The first walk is the one the list was asked with. */
      listCombinedMaps.mockResolvedValue({
        maps: [{ ...map, walks: [second, third], revision: 'rev-2' }],
      });
      listWalksOnPlan.mockResolvedValue(usable(second, third));
      throw connectFailure('This was changed', Code.AlreadyExists, { code: 'conflict' });
    });
    updateCombinedMap.mockResolvedValue({ map });
    renderPage('/coverage?map=map-1');
    fireEvent.click(await screen.findByTestId('combined-change'));
    fireEvent.change(await screen.findByTestId('combine-name'), { target: { value: 'New' } });
    expect(screen.queryByTestId('combine-gone')).not.toBeInTheDocument();
    fireEvent.click(screen.getByTestId('combine-save'));

    expect(await screen.findByTestId('combine-gone')).toHaveTextContent(
      '“Head office · Ground” can no longer be on this map',
    );
    expect(screen.getByTestId('combine-name')).toHaveValue('New');
    await waitFor(() => expect(screen.getByTestId('combine-save')).not.toBeDisabled());
    fireEvent.click(screen.getByTestId('combine-save'));
    await waitFor(() => expect(updateCombinedMap).toHaveBeenCalledTimes(2));
    expect(updateCombinedMap).toHaveBeenLastCalledWith({
      id: 'map-1',
      revision: 'rev-2',
      name: 'New',
      walks: [
        { surveyId: 'svy-2', floorId: 'flr-2' },
        { surveyId: 'svy-3', floorId: 'flr-3' },
      ],
      mainFloorId: '',
    });
  });

  it('does not write over a change made in another window', async () => {
    listWalksOnPlan.mockResolvedValue({
      walks: [first, second].map((walk) => ({ walk, sameScale: true })),
    });
    updateCombinedMap.mockImplementation(async () => {
      listCombinedMaps.mockResolvedValue({
        maps: [{ ...map, name: 'Renamed there', revision: 'rev-2' }],
      });
      throw connectFailure('This was changed', Code.AlreadyExists, { code: 'conflict' });
    });
    renderPage('/coverage?map=map-1');
    fireEvent.click(await screen.findByTestId('combined-change'));
    fireEvent.click(await screen.findByTestId('combine-save'));
    await screen.findByTestId('combine-error');
    await screen.findByText('Renamed there');
    fireEvent.click(screen.getByTestId('combine-save'));

    await waitFor(() => expect(updateCombinedMap).toHaveBeenCalledTimes(2));
    expect(updateCombinedMap.mock.lastCall?.[0]).toMatchObject({ revision: 'rev-1' });
  });

  it('says when a walk of the map no longer fits before the map is saved', async () => {
    listWalksOnPlan.mockResolvedValue({
      walks: [
        { walk: first, sameScale: true },
        { walk: second, sameScale: false },
      ],
    });
    renderPage('/coverage?map=map-1');
    fireEvent.click(await screen.findByTestId('combined-change'));

    expect(await screen.findByTestId('combine-gone')).toHaveTextContent('“Second walk · Ground”');
    expect(screen.getByTestId('combine-save')).toBeDisabled();
  });
});
