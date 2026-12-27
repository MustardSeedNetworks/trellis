/** Coverage with a combined map: several walks of one floor in one picture. */
import { Code } from '@connectrpc/connect';
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { connectFailure } from '@/test/connectFailure';
import { heatmapReply, renderPage, survey } from '@/test/coveragePage.mock';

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

beforeEach(() => {
  vi.resetAllMocks();
  listSurveys.mockResolvedValue({ surveys: [survey] });
  listFloors.mockResolvedValue({ floors: [] });
  getHeatmap.mockResolvedValue(heatmapReply);
  getCoverage.mockResolvedValue({
    coverageScore: 82.4,
    deadZoneCount: 2,
    unprovenCount: 0,
    recommendations: [],
  });
  getFloorPlanImage.mockResolvedValue({ image: heatmapReply.png, width: 400, height: 300 });
  listAPPlacements.mockResolvedValue({ placements: [] });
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

  it('offers to combine walks only on a floor that has a plan', async () => {
    listCombinedMaps.mockResolvedValue({ maps: [] });
    listSurveys.mockResolvedValue({ surveys: [{ ...survey, floorCount: 2 }] });
    listFloors.mockResolvedValue({
      floors: [
        { id: 'flr-1', name: 'Ground', level: 0, isActive: true, hasFloorPlan: false },
        { id: 'flr-2', name: 'Upper', level: 1, isActive: false, hasFloorPlan: true },
      ],
    });
    renderPage('/coverage?survey=svy-1&floor=flr-2');
    expect(await screen.findByTestId('combine-open')).toBeTruthy();
    fireEvent.change(screen.getByTestId('coverage-floor'), { target: { value: '' } });
    await waitFor(() => expect(screen.queryByTestId('combine-open')).toBeNull());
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
