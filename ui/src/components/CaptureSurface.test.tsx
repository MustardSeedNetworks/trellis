/**
 * The surface is the product's central action: a click becomes a stored
 * measurement. What matters is that the click reaches the service as integer
 * coordinates in the survey's space, that the pins are the *stored* points
 * read back rather than a memory of clicks, and that a failure names itself
 * instead of leaving a gap.
 */
import { create, type MessageInitShape } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { Code } from '@connectrpc/connect';
import enEspanol from '@locales/es/refusals.json';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { CaptureStatus } from '@/gen/trellis/survey/v1/survey_pb';
import { CaptureStatusSchema, SurveySampleSchema } from '@/gen/trellis/survey/v1/survey_pb';
import i18n from '@/i18n';
import { connectFailure } from '@/test/connectFailure';
import { CaptureSurface, SURFACE_HEIGHT, SURFACE_WIDTH } from './CaptureSurface';

const capturePoint = vi.fn();
const getSurvey = vi.fn();
const listSamples = vi.fn();
const startContinuousCapture = vi.fn();
const stopContinuousCapture = vi.fn();
const measureThroughput = vi.fn();

vi.mock('@/lib/client', () => ({
  surveyClient: {
    capturePoint: (req: unknown) => capturePoint(req),
    getSurvey: (req: unknown) => getSurvey(req),
    listSamples: (req: unknown) => listSamples(req),
    startContinuousCapture: (req: unknown) => startContinuousCapture(req),
    stopContinuousCapture: (req: unknown) => stopContinuousCapture(req),
    measureThroughput: (req: unknown) => measureThroughput(req),
  },
}));

const scan = {
  networks: [
    { ssid: 'Near', bssid: 'aa:bb:cc:00:00:02', signalDbm: -41 },
    { ssid: 'Faint', bssid: 'aa:bb:cc:00:00:01', signalDbm: -85 },
  ],
};

function sample(
  x: number,
  y: number,
  strongestDbm: number | undefined,
  atMs: number,
  interpolated = false,
) {
  return create(SurveySampleSchema, {
    x,
    y,
    strongestDbm,
    networkCount: strongestDbm === undefined ? 0 : 2,
    capturedAt: timestampFromMs(atMs),
    interpolated,
  });
}

/** A survey's continuous capture as the summary reports it. */
function captureStatus(over: MessageInitShape<typeof CaptureStatusSchema> = {}): CaptureStatus {
  return create(CaptureStatusSchema, { running: true, x: 100, y: 200, lastError: '', ...over });
}

function renderSurface(walking = true, capture?: CaptureStatus, throughputTarget = '') {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  function wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  }
  return render(
    <CaptureSurface
      surveyId="svy-9"
      surveyName="Head office"
      walking={walking}
      capture={capture}
      throughputTarget={throughputTarget}
    />,
    { wrapper },
  );
}

// jsdom lays nothing out, so the surface reports a zero box and the click math
// has nothing to scale by. Give it the surface's own size at half scale so the
// mapping through the viewBox is exercised rather than an identity.
//
// Pointer clicks carry detail: 1, as a browser's do; the default of 0 is what a
// keyboard activation produces, and the component reads it that way.
const halfScale = {
  left: 0,
  top: 0,
  width: SURFACE_WIDTH / 2,
  height: SURFACE_HEIGHT / 2,
} as DOMRect;

beforeEach(() => {
  capturePoint.mockReset();
  getSurvey.mockReset();
  getSurvey.mockResolvedValue({ survey: { scanningAgain: false, waitingForScan: false } });
  listSamples.mockReset();
  startContinuousCapture.mockReset();
  stopContinuousCapture.mockReset();
  measureThroughput.mockReset();
  startContinuousCapture.mockResolvedValue({ capture: captureStatus() });
  stopContinuousCapture.mockResolvedValue({});
  listSamples.mockResolvedValue({ samples: [] });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(halfScale);
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('CaptureSurface', () => {
  it('draws the stored points, not a memory of clicks', async () => {
    listSamples.mockResolvedValue({
      samples: [
        sample(120, 80, -52, 1_000),
        sample(600, 400, -81, 2_000),
        sample(10, 10, undefined, 3_000),
      ],
    });
    renderSurface(false);

    expect(await screen.findAllByTestId('capture-pin')).toHaveLength(3);
    expect(listSamples).toHaveBeenCalledWith({ surveyId: 'svy-9' });
    expect(screen.getByText('3 samples on this floor')).toBeInTheDocument();
    expect(screen.getByText('-52.0 dBm')).toBeInTheDocument();
    expect(screen.getByText('-81.0 dBm')).toBeInTheDocument();
    // A point where nothing was heard is still a point; it is not 0 dBm.
    expect(screen.getByText('—')).toBeInTheDocument();
  });

  it('is a picture when the survey is not walking', async () => {
    renderSurface(false);
    const surface = screen.getByTestId('capture-surface');
    expect(surface).toBeDisabled();
    expect(
      screen.getByText('The samples stored on this floor. Start the walk to capture more.'),
    ).toBeInTheDocument();
    fireEvent.click(surface, { clientX: 10, clientY: 10, detail: 1 });
    await screen.findByText('No samples yet. The first click starts the map.');
    expect(capturePoint).not.toHaveBeenCalled();
  });

  it('shows a value that has no room when its point is clicked, also on a finished survey', async () => {
    listSamples.mockResolvedValue({
      samples: [
        sample(100, 80, -52, 1_000),
        sample(130, 80, -61, 2_000),
        sample(160, 80, -70, 3_000),
      ],
    });
    renderSurface(false);
    await screen.findAllByTestId('capture-pin');
    expect(screen.queryByText('-61.0 dBm')).toBeNull();

    const surface = screen.getByRole('button', { name: 'The samples stored for Head office.' });
    fireEvent.click(surface, { detail: 1, clientX: 65, clientY: 40 });

    expect(screen.getByText('-61.0 dBm')).toBeInTheDocument();
    expect(capturePoint).not.toHaveBeenCalled();
  });

  it('stays usable when showing the only hidden value makes all of them fit', async () => {
    listSamples.mockResolvedValue({
      samples: [sample(610, 80, -52, 1_000), sample(760, 80, -61, 2_000)],
    });
    renderSurface(false);
    await screen.findAllByTestId('capture-pin');
    expect(screen.queryByText('-61.0 dBm')).toBeNull();

    const surface = screen.getByTestId('capture-surface');
    fireEvent.click(surface, { detail: 1, clientX: 380, clientY: 40 });

    expect(screen.getByText('-52.0 dBm')).toBeInTheDocument();
    expect(screen.getByText('-61.0 dBm')).toBeInTheDocument();
    expect(surface).toBeEnabled();
    expect(surface).toHaveFocus();
    expect(
      screen.getByText(
        /Where a value has no room, click its point or move the cursor onto it with the arrow keys/,
      ),
    ).toBeInTheDocument();
  });

  it('maps a click through the viewBox and sends integer coordinates', async () => {
    capturePoint.mockResolvedValue(scan);
    renderSurface();

    fireEvent.click(screen.getByTestId('capture-surface'), {
      clientX: 100.4,
      clientY: 60.2,
      detail: 1,
    });

    await waitFor(() => expect(capturePoint).toHaveBeenCalledTimes(1));
    // Half scale: 100.4 px on screen is 200.8 in survey space, rounded to 201.
    expect(capturePoint).toHaveBeenCalledWith({ surveyId: 'svy-9', x: 201, y: 120 });
  });

  it('re-reads the stored points after a capture and reports the reply', async () => {
    capturePoint.mockResolvedValue(scan);
    listSamples.mockResolvedValueOnce({ samples: [] });
    listSamples.mockResolvedValue({ samples: [sample(400, 200, -41, 5_000)] });
    renderSurface();

    expect(
      await screen.findByText('No samples yet. The first click starts the map.'),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByTestId('capture-surface'), {
      clientX: 200,
      clientY: 100,
      detail: 1,
    });

    expect(await screen.findAllByTestId('capture-pin')).toHaveLength(1);
    expect(listSamples).toHaveBeenCalledTimes(2);
    expect(screen.getByText('2 networks at (400, 200), strongest -41.0 dBm')).toBeInTheDocument();
    expect(screen.getByText('1 sample on this floor')).toBeInTheDocument();
  });

  it('ignores clicks while a scan is in flight rather than queueing them', async () => {
    let finish: (value: typeof scan) => void = () => {};
    capturePoint.mockImplementation(
      () =>
        new Promise<typeof scan>((resolve) => {
          finish = resolve;
        }),
    );
    renderSurface();

    const surface = screen.getByTestId('capture-surface');
    fireEvent.click(surface, { clientX: 10, clientY: 10, detail: 1 });
    await screen.findByText('Scanning the airspace…');
    fireEvent.click(surface, { clientX: 50, clientY: 50, detail: 1 });

    finish(scan);
    await screen.findByText(/networks at/);
    expect(capturePoint).toHaveBeenCalledTimes(1);
  });

  it('says when it scans the same place again, and asks only while it scans', async () => {
    getSurvey.mockResolvedValue({ survey: { scanningAgain: true } });
    let finish: (value: typeof scan) => void = () => {};
    capturePoint.mockImplementation(
      () =>
        new Promise<typeof scan>((resolve) => {
          finish = resolve;
        }),
    );
    renderSurface();
    expect(getSurvey).not.toHaveBeenCalled();

    fireEvent.click(screen.getByTestId('capture-surface'), { clientX: 10, clientY: 10, detail: 1 });
    await screen.findByText(
      /^Scanning again: an access point heard well at the nearest point was missing/,
    );
    expect(getSurvey).toHaveBeenCalledWith({ id: 'svy-9' });

    finish(scan);
    await screen.findByText(/networks at/);
    expect(screen.queryByText(/^Scanning again/)).not.toBeInTheDocument();
  });

  it('says that it waits while the system answers from memory', async () => {
    getSurvey.mockResolvedValue({ survey: { scanningAgain: true, waitingForScan: true } });
    capturePoint.mockReturnValue(new Promise(() => {}));
    renderSurface();

    fireEvent.click(screen.getByTestId('capture-surface'), { clientX: 10, clientY: 10, detail: 1 });
    await screen.findByText(/^macOS is still giving the results of the last scan\. Stay here/);
  });

  it('names a failed capture with the service message', async () => {
    capturePoint.mockRejectedValue(
      connectFailure(
        'capture: OS permission required to read network identifiers',
        Code.FailedPrecondition,
        {
          code: 'precondition',
          hint: 'Grant location access, then capture again.',
          requestId: 'req-cap',
        },
      ),
    );
    renderSurface();

    fireEvent.click(screen.getByTestId('capture-surface'), { clientX: 10, clientY: 10, detail: 1 });

    const error = await screen.findByTestId('capture-error');
    expect(error).toHaveTextContent('capture: OS permission required to read network identifiers');
    expect(error).not.toHaveTextContent('[failed_precondition]');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Grant location access, then capture again.',
    );
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-cap');
    expect(screen.queryAllByTestId('capture-pin')).toHaveLength(0);
  });

  it('names a failed read of the stored points', async () => {
    listSamples.mockRejectedValue(
      connectFailure('survey not found: svy-9', Code.NotFound, {
        code: 'not_found',
        hint: 'Open the survey list and pick another.',
        requestId: 'req-read',
      }),
    );
    renderSurface();
    expect(await screen.findByTestId('capture-error')).toHaveTextContent('survey not found: svy-9');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-read');
  });

  it('captures from the keyboard at a cursor the arrow keys move', async () => {
    capturePoint.mockResolvedValue(scan);
    renderSurface();

    const surface = screen.getByTestId('capture-surface');
    fireEvent.focus(surface);
    expect(screen.getByTestId('capture-cursor')).toBeInTheDocument();

    // Centre is (400, 250); two fast steps right and one slow step up.
    fireEvent.keyDown(surface, { key: 'ArrowRight', shiftKey: true });
    fireEvent.keyDown(surface, { key: 'ArrowRight', shiftKey: true });
    fireEvent.keyDown(surface, { key: 'ArrowUp' });
    // Enter on a button is a click with no pointer (detail 0); jsdom does not
    // synthesise it from the key, so it is dispatched as the browser would.
    fireEvent.click(surface);

    await waitFor(() => expect(capturePoint).toHaveBeenCalledTimes(1));
    expect(capturePoint).toHaveBeenCalledWith({ surveyId: 'svy-9', x: 500, y: 240 });
  });
});

describe('continuous capture', () => {
  it('starts a walk at the cursor rather than capturing a point', async () => {
    renderSurface(true);

    fireEvent.click(screen.getByTestId('toggle-continuous'));

    await waitFor(() => expect(startContinuousCapture).toHaveBeenCalled());
    // The centre of the surface is where the cursor starts.
    expect(startContinuousCapture.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      x: SURFACE_WIDTH / 2,
      y: SURFACE_HEIGHT / 2,
    });
    expect(capturePoint).not.toHaveBeenCalled();
  });

  it('moves the walk instead of taking a point while it is running', async () => {
    renderSurface(true, captureStatus());

    fireEvent.click(screen.getByTestId('capture-surface'), {
      clientX: 100,
      clientY: 50,
      detail: 1,
    });

    // The same gesture means "I am here now" during a walk. Taking a one-shot
    // point here would put a second reading at a position the daemon is already
    // sampling.
    await waitFor(() => expect(startContinuousCapture).toHaveBeenCalled());
    expect(startContinuousCapture.mock.calls[0]?.[0]).toMatchObject({ x: 200, y: 100 });
    expect(capturePoint).not.toHaveBeenCalled();
  });

  it('stops a running walk', async () => {
    renderSurface(true, captureStatus());

    fireEvent.click(screen.getByTestId('toggle-continuous'));

    await waitFor(() => expect(stopContinuousCapture).toHaveBeenCalledWith({ surveyId: 'svy-9' }));
    expect(startContinuousCapture).not.toHaveBeenCalled();
  });

  it('says why a walk stopped instead of letting the points just cease', async () => {
    renderSurface(true, captureStatus({ running: false, lastError: 'no_interface' }));

    const status = await screen.findByTestId('capture-status');
    expect(status).toHaveTextContent('No Wi-Fi interface was found on this host.');
    expect(status).toHaveClass('text-status-error');
  });

  it('says it in the page language, and shows a reason without a code as it is', async () => {
    await i18n.changeLanguage('es');
    try {
      renderSurface(true, captureStatus({ running: false, lastError: 'no_interface' }));
      expect(await screen.findByTestId('capture-status')).toHaveTextContent(
        enEspanol.no_interface.message,
      );
    } finally {
      await i18n.changeLanguage('en');
    }
    cleanup();
    renderSurface(true, captureStatus({ running: false, lastError: 'Cannot write /data.' }));
    expect(await screen.findByTestId('capture-status')).toHaveTextContent('Cannot write /data.');
  });

  it('says a running walk is waiting for its radio', async () => {
    renderSurface(true, captureStatus({ interruption: 'no_interface' }));

    const status = await screen.findByTestId('capture-status');
    expect(status).toHaveTextContent('waiting for the radio');
    expect(status).toHaveTextContent('No Wi-Fi interface was found on this host.');
    expect(status).toHaveClass('text-status-warning');
  });

  // The surface marked itself failed and said nothing: `failed` read both walk
  // mutations' isError, and the status line read neither of their errors. An
  // operator saw a walk that was not running and no reason — no radio, survey
  // not in progress, permission — which is the same silence the walkStopped
  // reading exists to prevent.
  it('says why a walk refused to start', async () => {
    startContinuousCapture.mockRejectedValue(
      connectFailure('capture: no Wi-Fi interface', Code.FailedPrecondition, {
        code: 'precondition',
        hint: 'Plug in a Wi-Fi adapter.',
        requestId: 'req-start',
      }),
    );
    renderSurface(true);

    fireEvent.click(screen.getByTestId('toggle-continuous'));

    expect(await screen.findByTestId('capture-error')).toHaveTextContent(
      'capture: no Wi-Fi interface',
    );
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent('Plug in a Wi-Fi adapter.');
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-start');
  });

  it('says why a stop refused, and does not claim the walk is still going', async () => {
    stopContinuousCapture.mockRejectedValue(
      connectFailure('survey is not in progress', Code.FailedPrecondition, {
        code: 'precondition',
        requestId: 'req-stop',
      }),
    );
    renderSurface(true, captureStatus());

    fireEvent.click(screen.getByTestId('toggle-continuous'));

    expect(await screen.findByTestId('capture-error')).toHaveTextContent(
      'survey is not in progress',
    );
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-stop');
    // The failure replaces the status line, so nothing still claims a walk.
    expect(screen.queryByTestId('capture-status')).not.toBeInTheDocument();
    expect(screen.queryByText(/walking at/i)).not.toBeInTheDocument();
  });

  it('offers no walk on a survey that is not in progress', () => {
    renderSurface(false);

    expect(screen.getByTestId('toggle-continuous')).toBeDisabled();
  });
});

describe('attempted points', () => {
  it('draws a failed measurement as an attempt, never as coverage', async () => {
    listSamples.mockResolvedValue({
      samples: [
        sample(10, 10, -50, 1000),
        create(SurveySampleSchema, {
          x: 200,
          y: 120,
          networkCount: 0,
          capturedAt: timestampFromMs(3000),
          failure: 'iperf3_server_unreachable',
        }),
      ],
    });
    renderSurface(true);

    const pins = await screen.findAllByTestId('capture-pin');
    const attempt = pins.find((pin) => pin.getAttribute('data-failure') !== null);
    if (!attempt) {
      throw new Error('the failed measurement was dropped from the map');
    }
    expect(attempt).toHaveAttribute('data-failure', 'iperf3_server_unreachable');

    // A cross, not a filled dot on the colour scale: the scale means signal,
    // and nothing was measured here. Shape carries it so a reader who cannot
    // use colour sees the same thing.
    expect(attempt.querySelector('circle')).toBeNull();
    expect(attempt.querySelectorAll('line')).toHaveLength(2);
    // The reason is readable rather than only in the DOM.
    expect(attempt.querySelector('title')?.textContent).toContain(
      'could not reach the iperf3 server',
    );
  });
});

describe('placed readings', () => {
  it('draws a reading whose position was worked out differently from one that was marked', async () => {
    listSamples.mockResolvedValue({
      samples: [sample(10, 10, -50, 1000), sample(60, 40, -50, 2000, true)],
    });
    renderSurface(true);

    const [marked, placed] = await screen.findAllByTestId('capture-pin');
    if (!marked || !placed) {
      throw new Error('expected a marked pin and a placed one');
    }
    expect(marked).not.toHaveAttribute('data-interpolated');
    expect(placed).toHaveAttribute('data-interpolated', 'true');

    // Told apart by shape, not only by colour: the colour is already carrying
    // the signal, and the difference has to survive a reader who cannot use it.
    expect(marked.querySelector('circle')).toHaveAttribute('r', '9');
    expect(placed.querySelector('circle')).toHaveAttribute('r', '5');
    expect(placed.querySelector('circle')?.getAttribute('class')).toContain('fill-none');

    // Only the marks are labelled — a walk stores a reading every few seconds,
    // and a value beside each one is an unreadable page.
    expect(marked.querySelector('text')).toHaveTextContent('-50.0 dBm');
    expect(placed.querySelector('text')).toBeNull();
  });
});

describe('active measurement', () => {
  it('offers no throughput test on a survey that names no server', () => {
    renderSurface(true);

    // A button that always fails is worse than an absent one, and the remedy —
    // name a target — is not something a click can discover.
    expect(screen.queryByTestId('measure-throughput')).not.toBeInTheDocument();
  });

  it('measures at the cursor and reports both directions', async () => {
    measureThroughput.mockResolvedValue({
      reading: {
        downloadMbps: 221.4,
        uploadMbps: 88.2,
        ssid: 'lab',
        bssid: 'aa:bb',
        signalDbm: -52,
      },
    });
    renderSurface(true, undefined, '10.44.10.9');

    fireEvent.click(screen.getByTestId('measure-throughput'));

    await waitFor(() => expect(measureThroughput).toHaveBeenCalled());
    expect(measureThroughput.mock.calls[0]?.[0]).toMatchObject({
      surveyId: 'svy-9',
      x: SURFACE_WIDTH / 2,
      y: SURFACE_HEIGHT / 2,
    });
    expect(await screen.findByTestId('capture-status')).toHaveTextContent(
      '221.4 Mbps down, 88.2 Mbps up',
    );
  });

  it('names the reason a test failed rather than leaving the surface calm', async () => {
    measureThroughput.mockRejectedValue(
      connectFailure('iperf3 is not installed', Code.FailedPrecondition, {
        code: 'precondition',
        hint: 'Install iperf3 on the survey host.',
        requestId: 'req-iperf',
      }),
    );
    renderSurface(true, undefined, '10.44.10.9');

    fireEvent.click(screen.getByTestId('measure-throughput'));

    expect(await screen.findByTestId('capture-error')).toHaveTextContent('iperf3 is not installed');
    expect(screen.getByTestId('action-error-hint')).toHaveTextContent(
      'Install iperf3 on the survey host.',
    );
    expect(screen.getByTestId('action-error-request-id')).toHaveTextContent('req-iperf');
  });

  it('re-reads the points after a failed test, because one was stored for it', async () => {
    // The daemon stores an attempted point when a measurement fails
    // (ADR-0009), so the read has to be aged on failure as well as on success —
    // invalidating only onSuccess leaves the attempt on disk and off the map
    // until something else happens to refetch.
    listSamples.mockResolvedValueOnce({ samples: [] }).mockResolvedValue({
      samples: [
        create(SurveySampleSchema, {
          x: 100,
          y: 200,
          capturedAt: timestampFromMs(4000),
          failure: 'iperf3_server_unreachable',
        }),
      ],
    });
    measureThroughput.mockRejectedValue(
      connectFailure('connection refused', Code.Unavailable, { code: 'unavailable' }),
    );
    renderSurface(true, undefined, '10.44.10.9');

    fireEvent.click(screen.getByTestId('measure-throughput'));

    const attempt = await screen.findByTestId('capture-pin');
    expect(attempt).toHaveAttribute('data-failure', 'iperf3_server_unreachable');
  });

  it('does not offer a throughput test during a walk', () => {
    // One radio, and the test takes seconds in each direction. Running it while
    // a walk is sampling would interleave two measurements on one adapter.
    renderSurface(true, captureStatus(), '10.44.10.9');

    expect(screen.getByTestId('measure-throughput')).toBeDisabled();
  });
});
