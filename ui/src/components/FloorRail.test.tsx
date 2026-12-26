/**
 * A survey opened to be walked has one floor, and a building has more. What
 * these pin is that the rail can add the others and move the walk onto one:
 * a floor that cannot be switched to cannot be measured.
 */
import { create } from '@bufbuild/protobuf';
import { Code } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { FloorSchema } from '@/gen/trellis/survey/v1/survey_pb';
import { connectFailure } from '@/test/connectFailure';
import { FloorRail } from './FloorRail';

const createFloor = vi.fn();
const setActiveFloor = vi.fn();
const updateFloor = vi.fn();
const deleteFloor = vi.fn();
const createSurvey = vi.fn();
const listCombinedMaps = vi.fn();
const onWalkAgain = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    createFloor: (req: unknown) => createFloor(req),
    setActiveFloor: (req: unknown) => setActiveFloor(req),
    updateFloor: (req: unknown) => updateFloor(req),
    deleteFloor: (req: unknown) => deleteFloor(req),
    createSurvey: (req: unknown) => createSurvey(req),
    listCombinedMaps: (req: unknown) => listCombinedMaps(req),
  },
}));

const ground = create(FloorSchema, {
  id: 'flr-1',
  name: 'Floor 1',
  level: 0,
  sampleCount: 12,
  hasFloorPlan: true,
  isActive: true,
});

const floors = [
  ground,
  create(FloorSchema, { id: 'flr-2', name: 'Basement', level: -1, revision: 'rev-2' }),
];

function renderRail(rows = floors) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  }
  return render(
    <FloorRail surveyId="svy-9" surveyName="Office" floors={rows} onWalkAgain={onWalkAgain} />,
    { wrapper },
  );
}

beforeEach(() => {
  createSurvey.mockReset();
  onWalkAgain.mockReset();
  listCombinedMaps.mockResolvedValue({ maps: [] });
  createFloor.mockReset();
  setActiveFloor.mockReset();
  updateFloor.mockReset();
  deleteFloor.mockReset();
  updateFloor.mockResolvedValue({ floor: { id: 'flr-2', name: 'Lower ground', level: 0 } });
  deleteFloor.mockResolvedValue({ floors: [ground] });
  createFloor.mockResolvedValue({
    floor: { id: 'flr-3', name: 'Mezzanine', level: 2, sampleCount: 0, isActive: false },
  });
  setActiveFloor.mockResolvedValue({ floor: { id: 'flr-2', isActive: true } });
});

describe('FloorRail', () => {
  it('lists every floor and marks the one being walked', () => {
    renderRail();

    expect(screen.getByTestId('floor-row-flr-1')).toHaveTextContent('Floor 1');
    expect(screen.getByTestId('floor-row-flr-2')).toHaveTextContent('Basement');
    // The active floor offers no "walk this floor" button — it is the walk.
    expect(screen.queryByTestId('walk-floor-flr-1')).not.toBeInTheDocument();
    expect(screen.getByTestId('walk-floor-flr-2')).toBeInTheDocument();
  });

  it('creates a floor with the name and level given', async () => {
    renderRail();

    fireEvent.change(screen.getByTestId('floor-name-input'), { target: { value: 'Mezzanine' } });
    fireEvent.change(screen.getByTestId('floor-level-input'), { target: { value: '2' } });
    fireEvent.click(screen.getByTestId('create-floor'));

    await waitFor(() => expect(createFloor).toHaveBeenCalled());
    expect(createFloor.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      name: 'Mezzanine',
      level: 2,
    });
  });

  it('offers Add floor only once the floor has a name', () => {
    renderRail();

    // The handler rejects an unnamed floor too; a disabled button says so
    // before the press, where a swallowed press said nothing at all.
    expect(screen.getByTestId('create-floor')).toBeDisabled();
    fireEvent.change(screen.getByTestId('floor-name-input'), { target: { value: '   ' } });
    expect(screen.getByTestId('create-floor')).toBeDisabled();
    fireEvent.click(screen.getByTestId('create-floor'));
    expect(createFloor).not.toHaveBeenCalled();
  });

  it('moves the walk onto another floor', async () => {
    renderRail();

    fireEvent.click(screen.getByTestId('walk-floor-flr-2'));

    await waitFor(() => expect(setActiveFloor).toHaveBeenCalled());
    expect(setActiveFloor.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      floorId: 'flr-2',
    });
  });

  it('renames a floor with the level it is given', async () => {
    renderRail();

    fireEvent.click(screen.getByTestId('rename-floor-flr-2'));
    fireEvent.change(screen.getByTestId('floor-rename-input-flr-2'), {
      target: { value: 'Lower ground' },
    });
    fireEvent.change(screen.getByTestId('floor-relevel-input-flr-2'), { target: { value: '0' } });
    fireEvent.click(screen.getByTestId('floor-rename-save-flr-2'));

    await waitFor(() => expect(updateFloor).toHaveBeenCalled());
    // Both fields travel on every call: a ground floor is level 0, which the
    // wire cannot tell from an absent field.
    expect(updateFloor.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      floorId: 'flr-2',
      name: 'Lower ground',
      level: 0,
    });
  });

  // The list is read again while the editor is open, and by then it may hold
  // another window's change. The save names what the operator saw.
  it('saves against the floor as it was when the rename began', async () => {
    const { rerender } = renderRail();
    fireEvent.click(screen.getByTestId('rename-floor-flr-2'));
    rerender(
      <FloorRail
        surveyName="Office"
        onWalkAgain={onWalkAgain}
        surveyId="svy-9"
        floors={floors.map((floor) =>
          floor.id === 'flr-2' ? { ...floor, name: 'Cellar', revision: 'rev-later' } : floor,
        )}
      />,
    );
    fireEvent.click(screen.getByTestId('floor-rename-save-flr-2'));

    await waitFor(() => expect(updateFloor).toHaveBeenCalled());
    expect(updateFloor.mock.calls[0]?.[0]).toMatchObject({ revision: 'rev-2' });
  });

  it('does not delete a floor until the confirmation is clicked', async () => {
    renderRail();

    fireEvent.click(screen.getByTestId('delete-floor-flr-2'));
    expect(deleteFloor).not.toHaveBeenCalled();

    // A floor holds measurements, so the destructive click is the one in the
    // confirmation dialog — the same step the survey delete uses.
    fireEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: /^Yes, delete/ }),
    );
    await waitFor(() => expect(deleteFloor).toHaveBeenCalled());
    expect(deleteFloor.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      floorId: 'flr-2',
    });
  });

  it('confirms one floor at a time, and can be talked out of it', () => {
    renderRail();

    fireEvent.click(screen.getByTestId('delete-floor-flr-2'));

    // The dialog names the floor it is about, so arming the basement cannot
    // be read as an offer to delete the ground floor.
    const dialog = screen.getByRole('dialog');
    expect(within(dialog).getByRole('button', { name: /^Yes, delete/ })).toHaveTextContent(
      'Basement',
    );
    fireEvent.click(within(dialog).getByRole('button', { name: 'Keep it' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(deleteFloor).not.toHaveBeenCalled();
  });

  it('links a failed add to the fields that made it', async () => {
    createFloor.mockRejectedValue(
      connectFailure('floor name taken', Code.AlreadyExists, {
        code: 'conflict',
        hint: 'Pick another name.',
        requestId: 'req-add',
      }),
    );
    renderRail();

    const nameInput = screen.getByTestId('floor-name-input');
    expect(nameInput).not.toHaveAttribute('aria-describedby');

    fireEvent.change(nameInput, { target: { value: 'Floor 1' } });
    fireEvent.click(screen.getByTestId('create-floor'));

    expect(await screen.findByTestId('floor-rail-error')).toHaveTextContent('floor name taken');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Pick another name.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-add');
    expect(nameInput).toHaveAccessibleDescription(expect.stringContaining('floor name taken'));
    expect(screen.getByTestId('floor-level-input')).toHaveAccessibleDescription(
      expect.stringContaining('floor name taken'),
    );
  });

  it("links a failed rename to the rename fields, not the add form's", async () => {
    updateFloor.mockRejectedValue(
      connectFailure('level out of range', Code.InvalidArgument, {
        code: 'invalid_input',
        hint: 'Use a level between -5 and 200.',
        requestId: 'req-rename',
      }),
    );
    renderRail();

    fireEvent.click(screen.getByTestId('rename-floor-flr-2'));
    fireEvent.click(screen.getByTestId('floor-rename-save-flr-2'));

    expect(await screen.findByTestId('floor-rail-error')).toHaveTextContent('level out of range');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-rename');
    // A refused rename closes the editor (the rail redraws what the server
    // holds); reopening it to try again is when the operator needs the reason.
    fireEvent.click(screen.getByTestId('rename-floor-flr-2'));
    expect(screen.getByTestId('floor-rename-input-flr-2')).toHaveAccessibleDescription(
      expect.stringContaining('level out of range'),
    );
    expect(screen.getByTestId('floor-relevel-input-flr-2')).toHaveAccessibleDescription(
      expect.stringContaining('level out of range'),
    );
    // The add form did nothing wrong; pointing it at this error would say so.
    expect(screen.getByTestId('floor-name-input')).not.toHaveAttribute('aria-describedby');
  });

  it('offers no delete on the last floor', () => {
    renderRail([ground]);

    // The handler refuses it; a button that can only fail is worse than none.
    expect(screen.queryByTestId('delete-floor-flr-1')).not.toBeInTheDocument();
  });

  it('names the combined maps that lose the floor before it is deleted', async () => {
    const walk = { surveyId: 'svy-9', floorId: 'flr-2' };
    listCombinedMaps.mockResolvedValue({
      maps: [
        { name: 'Both laptops', walks: [walk] },
        { name: 'Upstairs', walks: [{ surveyId: 'svy-9', floorId: 'flr-1' }] },
      ],
    });
    renderRail();

    fireEvent.click(await screen.findByTestId('delete-floor-flr-2'));
    const dialog = await screen.findByRole('dialog');
    await waitFor(() => expect(dialog).toHaveTextContent('lose this walk: Both laptops.'));
    expect(dialog).not.toHaveTextContent('Upstairs');
  });

  it('starts another walk on the plan of a floor, and opens it', async () => {
    createSurvey.mockResolvedValue({ survey: { id: 'svy-10' } });
    renderRail();

    /* The basement has no plan, so there is nothing to walk again on. */
    expect(screen.queryByTestId('walk-again-flr-2')).not.toBeInTheDocument();
    fireEvent.click(screen.getByTestId('walk-again-flr-1'));
    const name = await screen.findByLabelText('Name of the new survey');
    expect(name).toHaveValue('Office, walked again');
    fireEvent.change(name, { target: { value: ' Office, card 2 ' } });
    fireEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Create survey' }),
    );

    await waitFor(() => expect(onWalkAgain).toHaveBeenCalledWith('svy-10'));
    expect(createSurvey).toHaveBeenCalledWith({
      name: 'Office, card 2',
      sameFloorAs: { surveyId: 'svy-9', floorId: 'flr-1' },
    });
  });
});
