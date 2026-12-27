/**
 * The plan is what a survey's points are drawn on, and the scale is what turns
 * a pixel distance into a metre. Both reach the service or neither means
 * anything, so those are what these pin.
 */
import { Code } from '@connectrpc/connect';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { connectFailure } from '@/test/connectFailure';
import { FloorPlanPanel } from './FloorPlanPanel';

const setFloorPlan = vi.fn();
const calibrateFloorPlan = vi.fn();
const getFloorPlanImage = vi.fn();
const createFloor = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    setFloorPlan: (req: unknown) => setFloorPlan(req),
    calibrateFloorPlan: (req: unknown) => calibrateFloorPlan(req),
    getFloorPlanImage: (req: unknown) => getFloorPlanImage(req),
    createFloor: (req: unknown) => createFloor(req),
  },
}));

function renderPanel(hasPlan = false, scaleM = 0, nextLevel = 1) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  }
  return render(
    <FloorPlanPanel
      surveyId="svy-9"
      floorId="flr-1"
      hasPlan={hasPlan}
      scaleM={scaleM}
      nextLevel={nextLevel}
    />,
    { wrapper },
  );
}

beforeEach(() => {
  setFloorPlan.mockReset();
  calibrateFloorPlan.mockReset();
  getFloorPlanImage.mockReset();
  createFloor.mockReset();
  createFloor.mockResolvedValue({ floor: { id: 'flr-9', name: 'Ninth', level: 1 } });
  setFloorPlan.mockResolvedValue({ floor: { id: 'flr-1', hasFloorPlan: true } });
  calibrateFloorPlan.mockResolvedValue({ floor: { id: 'flr-1', scaleM: 0.025 } });
  getFloorPlanImage.mockResolvedValue({
    image: new Uint8Array([0x89, 0x50, 0x4e, 0x47]),
    width: 800,
    height: 600,
  });
});

describe('FloorPlanPanel', () => {
  it('sends the chosen file as the floor plan', async () => {
    renderPanel();

    const file = new File([new Uint8Array([1, 2, 3])], 'ninth-floor.png', { type: 'image/png' });
    fireEvent.change(screen.getByTestId('floor-plan-input'), { target: { files: [file] } });

    await waitFor(() => expect(setFloorPlan).toHaveBeenCalled());
    expect(setFloorPlan.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      floorId: 'flr-1',
    });
    expect(setFloorPlan.mock.calls[0]?.[0].image).toBeInstanceOf(Uint8Array);
  });

  it('says why the plan of the floor cannot be shown', async () => {
    getFloorPlanImage.mockRejectedValue(
      connectFailure('the floor plan cannot be shown', Code.FailedPrecondition, {
        code: 'precondition',
        hint: 'Upload the same floor plan image here.',
      }),
    );
    renderPanel(true);

    expect(await screen.findByTestId('floor-plan-error')).toHaveTextContent(
      'the floor plan cannot be shown',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Upload the same floor plan image here.',
    );
  });

  it('offers no calibration until there is a plan to calibrate', () => {
    renderPanel(false);

    // The two points a calibration is expressed in are points on the plan.
    expect(screen.queryByTestId('calibrate-floor-plan')).not.toBeInTheDocument();
    expect(screen.getByTestId('floor-plan-status')).toHaveTextContent('No plan on this floor');
  });

  it('calibrates from two points marked on the plan', async () => {
    renderPanel(true);

    await waitFor(() => expect(getFloorPlanImage).toHaveBeenCalled());
    const surface = await screen.findByTestId('calibration-surface');
    vi.spyOn(surface, 'getBoundingClientRect').mockReturnValue({
      left: 0,
      top: 0,
      width: 800,
      height: 600,
      right: 800,
      bottom: 600,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    });

    fireEvent.click(surface, { clientX: 100, clientY: 100, detail: 1 });
    fireEvent.click(surface, { clientX: 500, clientY: 100, detail: 1 });
    fireEvent.change(screen.getByTestId('calibration-metres'), { target: { value: '20' } });
    fireEvent.click(screen.getByTestId('calibrate-floor-plan'));

    await waitFor(() => expect(calibrateFloorPlan).toHaveBeenCalled());
    // The two points the operator marked, not the plan's outer edge. The
    // previous UI sent (0,0)→(width,0) whatever was on the drawing.
    expect(calibrateFloorPlan.mock.calls[0]?.[0]).toMatchObject({
      x1: 100,
      y1: 100,
      x2: 500,
      y2: 100,
      metres: 20,
    });
  });

  it('links a refused calibration to the distance field', async () => {
    calibrateFloorPlan.mockRejectedValue(
      connectFailure('the two points are the same point', Code.InvalidArgument, {
        code: 'invalid_input',
        hint: 'Mark two different points.',
        requestId: 'req-cal',
      }),
    );
    renderPanel(true);

    const surface = await screen.findByTestId('calibration-surface');
    vi.spyOn(surface, 'getBoundingClientRect').mockReturnValue({
      left: 0,
      top: 0,
      width: 800,
      height: 600,
      right: 800,
      bottom: 600,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    });
    const metres = screen.getByTestId('calibration-metres');
    expect(metres).not.toHaveAttribute('aria-describedby');

    fireEvent.click(surface, { clientX: 100, clientY: 100, detail: 1 });
    fireEvent.click(surface, { clientX: 500, clientY: 100, detail: 1 });
    fireEvent.change(metres, { target: { value: '20' } });
    fireEvent.click(screen.getByTestId('calibrate-floor-plan'));

    await waitFor(() =>
      expect(screen.getByTestId('calibration-metres')).toHaveAccessibleDescription(
        expect.stringContaining('the two points are the same point'),
      ),
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Mark two different points.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-cal');
  });

  it('says a plan is uncalibrated rather than implying a scale nobody set', async () => {
    renderPanel(true, 0);

    expect(await screen.findByTestId('floor-plan-status')).toHaveTextContent(
      'The plan has no scale yet',
    );
  });

  it('reports the scale as a distance a person can check', async () => {
    renderPanel(true, 0.025);

    // 0.025 m/px across 800 px is 20 m. A metres-per-pixel figure alone is not
    // something anyone can sanity-check against a building.
    // Withheld until the plan's dimensions arrive: 0.0 m across is a reading
    // nobody measured, and it would be on screen for as long as the fetch takes.
    expect(await screen.findByTestId('floor-plan-status')).toHaveTextContent('0.025 m per pixel.');
    await waitFor(() =>
      expect(screen.getByTestId('floor-plan-status')).toHaveTextContent(
        '0.025 m per pixel — the plan is 20.0 m across',
      ),
    );
  });

  it('names a rejected upload rather than leaving the panel calm', async () => {
    setFloorPlan.mockRejectedValue(
      connectFailure('floor plan is not a PNG or JPEG image', Code.InvalidArgument, {
        code: 'invalid_input',
        hint: 'Upload a PNG or JPEG.',
        requestId: 'req-img',
      }),
    );
    renderPanel();

    const file = new File([new Uint8Array([1])], 'notes.txt', { type: 'text/plain' });
    fireEvent.change(screen.getByTestId('floor-plan-input'), { target: { files: [file] } });

    const error = await screen.findByTestId('floor-plan-error');
    expect(error).toHaveTextContent('floor plan is not a PNG or JPEG image');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Upload a PNG or JPEG.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-img');
    // The refusal is announced, not merely coloured: the alert is a live region.
    expect(screen.getByRole('alert')).toBeInTheDocument();
    // The status line does not carry the failure.
    expect(screen.getByTestId('floor-plan-status')).not.toHaveTextContent('PNG or JPEG');
    // And linked to the control that caused it, so it is heard on return too.
    expect(screen.getByTestId('upload-floor-plan')).toHaveAccessibleDescription(
      expect.stringContaining('not a PNG or JPEG image'),
    );
    // An ordinary refusal gets no hint: there is nothing to explain beyond
    // "that was not an image".
    expect(screen.queryByTestId('floor-plan-stranded-hint')).toBeNull();
  });

  // The one refusal an operator can act on. Reporting it alone reads as the
  // product being broken; the point is that a same-sized plan works and a
  // differently-sized one would move every measured point.
  it('explains a plan refused because it would strand the measurements', async () => {
    setFloorPlan.mockRejectedValue(
      connectFailure(
        'replacing the floor plan would strand the measurements taken on it: ' +
          '3 measurements on this floor were taken against a 800x600 plan, not 1024x768',
        Code.FailedPrecondition,
        { code: 'precondition', requestId: 'req-strand' },
      ),
    );
    renderPanel();

    const file = new File([new Uint8Array([1])], 'plan.png', { type: 'image/png' });
    fireEvent.change(screen.getByTestId('floor-plan-input'), { target: { files: [file] } });

    const error = await screen.findByTestId('floor-plan-error');
    // The server says how much is at stake; three points is a different
    // decision from three hundred.
    expect(error).toHaveTextContent('3 measurements');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-strand');
    const hint = await screen.findByTestId('floor-plan-stranded-hint');
    expect(hint).toHaveTextContent(/same dimensions/i);
    expect(hint).toHaveTextContent(/delete the measurements/i);
  });

  // The route TR-1 was written to have and could not build: the plan a floor
  // refused is a plan of a different storey often enough that offering the new
  // floor is the fix, not an apology.
  it('puts the refused plan on a new floor without asking for the file again', async () => {
    setFloorPlan.mockRejectedValueOnce(
      connectFailure(
        'replacing the floor plan would strand the measurements taken on it: 3 …',
        Code.FailedPrecondition,
        { code: 'precondition', requestId: 'req-strand' },
      ),
    );
    renderPanel();

    const file = new File([new Uint8Array([1, 2, 3])], 'ninth.png', { type: 'image/png' });
    fireEvent.change(screen.getByTestId('floor-plan-input'), { target: { files: [file] } });
    await screen.findByTestId('floor-plan-stranded-hint');

    fireEvent.change(screen.getByTestId('strand-new-floor-name'), { target: { value: 'Ninth' } });
    fireEvent.click(screen.getByTestId('strand-new-floor'));

    await waitFor(() => expect(createFloor).toHaveBeenCalled());
    expect(createFloor.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      name: 'Ninth',
      level: 1,
    });
    // The bytes the operator already chose go straight onto the new floor.
    await waitFor(() => expect(setFloorPlan).toHaveBeenCalledTimes(2));
    expect(setFloorPlan.mock.calls[1]?.[0]).toMatchObject({ floorId: 'flr-9' });
    expect(setFloorPlan.mock.calls[1]?.[0].image).toBeInstanceOf(Uint8Array);
  });

  it('offers the new-floor route only on the refusal that has one', async () => {
    setFloorPlan.mockRejectedValue(
      connectFailure('floor plan is not a PNG or JPEG image', Code.InvalidArgument, {
        code: 'invalid_input',
      }),
    );
    renderPanel();

    const file = new File([new Uint8Array([1])], 'notes.txt', { type: 'text/plain' });
    fireEvent.change(screen.getByTestId('floor-plan-input'), { target: { files: [file] } });

    await screen.findByTestId('floor-plan-error');
    expect(screen.queryByTestId('strand-new-floor')).toBeNull();
  });

  it('keeps the offer and the bytes when the new floor cannot be made', async () => {
    setFloorPlan.mockRejectedValueOnce(
      connectFailure(
        'replacing the floor plan would strand the measurements taken on it: 3 …',
        Code.FailedPrecondition,
        { code: 'precondition', requestId: 'req-strand' },
      ),
    );
    createFloor.mockRejectedValueOnce(
      connectFailure('the daemon went away', Code.Unavailable, {
        code: 'unavailable',
        hint: 'Start the daemon again.',
        requestId: 'req-floor',
      }),
    );
    renderPanel();

    const file = new File([new Uint8Array([1, 2, 3])], 'ninth.png', { type: 'image/png' });
    fireEvent.change(screen.getByTestId('floor-plan-input'), { target: { files: [file] } });
    await screen.findByTestId('floor-plan-stranded-hint');

    fireEvent.change(screen.getByTestId('strand-new-floor-name'), { target: { value: 'Ninth' } });
    fireEvent.click(screen.getByTestId('strand-new-floor'));

    // What just went wrong, not the refusal that is still standing behind it.
    await waitFor(() =>
      expect(screen.getByTestId('floor-plan-error')).toHaveTextContent('the daemon went away'),
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Start the daemon again.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-floor');
    // The name field owns this failure now; the upload's refusal is not shown.
    expect(screen.getByTestId('strand-new-floor-name')).toHaveAccessibleDescription(
      expect.stringContaining('the daemon went away'),
    );
    expect(screen.getByTestId('upload-floor-plan')).not.toHaveAttribute('aria-describedby');
    // And the offer survives with the file already chosen: making the operator
    // re-pick it is the thing this route exists to avoid.
    expect(screen.getByTestId('strand-new-floor')).toBeInTheDocument();

    createFloor.mockResolvedValueOnce({ floor: { id: 'flr-9', name: 'Ninth', level: 1 } });
    fireEvent.click(screen.getByTestId('strand-new-floor'));
    await waitFor(() => expect(setFloorPlan).toHaveBeenCalledTimes(2));
    expect(setFloorPlan.mock.calls[1]?.[0]).toMatchObject({ floorId: 'flr-9' });
  });
});
