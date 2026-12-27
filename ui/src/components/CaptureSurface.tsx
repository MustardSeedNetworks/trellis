import { timestampMs } from '@bufbuild/protobuf/wkt';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type KeyboardEvent, type MouseEvent, useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import type { CaptureStatus, SurveySample } from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';
import { reasonText } from '@/lib/failure';
import { formatSignal } from '@/lib/format';
import { markAt, type PlacedValue, placeValues } from '@/lib/planValues';

interface CaptureSurfaceProps {
  surveyId: string;
  surveyName: string;
  /** The iperf3 server active measurements run against; empty when none is set. */
  throughputTarget: string;
  /** The floor's plan, when it has one. The surface is drawn in its pixel space. */
  plan?: { width: number; height: number; imageUrl: string };
  /** Only a survey in progress accepts a point; otherwise the surface is a picture. */
  walking: boolean;
  /** The survey's continuous capture, from the summary. Absent when it has never had one. */
  capture?: CaptureStatus;
}

/**
 * The surface is drawn in the survey's own coordinate space, which is the
 * floor-plan pixel space imported samples use. There is no plan to draw yet —
 * floor import and scale calibration come later — so the space is this fixed
 * canvas and the heatmap sizes itself to the points captured on it.
 */
export const SURFACE_WIDTH = 800;
export const SURFACE_HEIGHT = 500;

/** Signal at or above this is a comfortable point; below `WEAK_DBM` is a weak one. */
const GOOD_DBM = -60;
const WEAK_DBM = -75;

/** How often the stored points are re-read while a continuous capture runs. */
const WALK_POLL_MS = 2000;
const SCAN_POLL_MS = 500;

/** Arrow keys move the keyboard cursor by this much; with Shift, five times it. */
const KEY_STEP = 10;
const KEY_STEP_FAST = 50;

/** A point's radius on a plan drawn at full size, and the least it shrinks to, in pixels. */
const PIN_RADIUS = 9;
const MIN_PIN_RADIUS = 5;

interface Point {
  x: number;
  y: number;
}

/**
 * CaptureSurface is both survey modes over one surface.
 *
 * **Stop-and-go**: the operator stands at a point, clicks where they are, and
 * the radio samples there. One click is one point, matching the unary RPC — an
 * active scan takes seconds and cannot be cancelled, so further clicks are
 * ignored until it returns rather than queued.
 *
 * **Continuous**: the daemon samples repeatedly at the position the operator
 * last marked, and a click moves that position rather than taking a point. It is
 * the same gesture meaning "I am here now" instead of "sample here" — which is
 * what walking a floor actually is, and why the two modes share a surface
 * instead of being two controls that look alike.
 *
 * The mode is a toggle rather than two buttons because the two are exclusive on
 * one radio, and a surface offering both at once would invite a click that means
 * nothing.
 *
 * The keyboard gets the same walk: the surface takes focus, the arrow keys move
 * a cursor across it and Enter or Space captures there. A surface that only a
 * mouse can drive would leave the product's central action unreachable.
 *
 * The pins are the stored points, read back from the service, not a local
 * record of this session's clicks. A walk is interrupted by glancing at the
 * heatmap, by a reload, by the daemon restarting; the dots have to survive all
 * of those or the operator cannot see where they have already been.
 */
export function CaptureSurface({
  surveyId,
  surveyName,
  walking,
  capture,
  throughputTarget,
  plan,
}: CaptureSurfaceProps) {
  const { t, i18n } = useTranslation(['common', 'pages']);
  const queryClient = useQueryClient();
  const [cursor, setCursor] = useState<Point>({ x: SURFACE_WIDTH / 2, y: SURFACE_HEIGHT / 2 });
  const [focused, setFocused] = useState(false);

  // The plan's own pixel space when there is one, so a click lands where the
  // operator pointed on the drawing rather than on a canvas that has no
  // relationship to the building. Without a plan the surface keeps its fixed
  // space, which is what every survey walked before plans could be uploaded
  // was measured in.
  const width = plan?.width || SURFACE_WIDTH;
  const height = plan?.height || SURFACE_HEIGHT;

  const capturing = capture?.running === true;
  const samplesQuery = useQuery({
    queryKey: ['samples', surveyId],
    queryFn: () => surveyClient.listSamples({ surveyId }),
    // Polled only while the daemon is walking: nothing else adds a point behind
    // this component's back, and pins that only appear on a reload would make a
    // running walk look stalled.
    refetchInterval: capturing ? WALK_POLL_MS : false,
  });
  const pins = samplesQuery.data?.samples ?? [];

  const surface = useRef<HTMLButtonElement>(null);
  const [drawnWidth, setDrawnWidth] = useState(0);
  useLayoutEffect(() => {
    const element = surface.current;
    if (!element) {
      return;
    }
    const measure = () => setDrawnWidth(element.clientWidth);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  // The plan shrinks to the screen; its points and values must stay readable,
  // so both are laid out in screen pixels.
  const scale = drawnWidth > 0 ? drawnWidth / width : 1;
  const pinScale = Math.max(scale, MIN_PIN_RADIUS / PIN_RADIUS);
  const toScreen = (point: Point): Point => ({ x: point.x * scale, y: point.y * scale });
  // Only the marks are labelled. A walk stores a reading every few seconds, and
  // a value beside each one is an unreadable page.
  const marks = pins.filter((pin) => !pin.failure && !pin.interpolated);
  const markPoints = marks.map((pin) => ({ ...toScreen(pin), text: signalText(pin.strongestDbm) }));
  const place = (shown?: number) =>
    placeValues(
      markPoints,
      PIN_RADIUS * pinScale,
      { width: width * scale, height: height * scale },
      shown,
    );
  // Decided without the cursor: the value it brings out can make all of them
  // fit, and the surface would be disabled under the arrow keys.
  const settled = place();
  const valuesHidden = settled.size < marks.length;
  const placed = valuesHidden ? place(markAt(markPoints, toScreen(cursor))) : settled;
  const values = new Map(marks.map((pin, index) => [pin, placed.get(index)]));

  const captureMutation = useMutation({
    mutationFn: (point: Point) => surveyClient.capturePoint({ surveyId, x: point.x, y: point.y }),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['samples', surveyId] }),
        queryClient.invalidateQueries({ queryKey: ['surveys'] }),
        // The floor rail counts this survey's samples per floor, so a stored
        // point ages that list too.
        queryClient.invalidateQueries({ queryKey: ['floors', surveyId] }),
      ]);
    },
  });

  // Asked only while a point is being taken: the daemon may scan the place again,
  // and the operator has to stay there.
  const scanQuery = useQuery({
    queryKey: ['scanning-again', surveyId, captureMutation.submittedAt],
    queryFn: () => surveyClient.getSurvey({ id: surveyId }),
    enabled: captureMutation.isPending,
    refetchInterval: SCAN_POLL_MS,
    gcTime: 0,
  });

  const walkMutation = useMutation({
    // The last measurement would stand in place of what the walk has to say.
    onMutate: () => throughputMutation.reset(),
    mutationFn: (point: Point) =>
      surveyClient.startContinuousCapture({ surveyId, x: point.x, y: point.y }),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['surveys'] }),
        queryClient.invalidateQueries({ queryKey: ['floors', surveyId] }),
      ]);
    },
  });

  // Active measurement: a throughput test at the cursor. Its own control rather
  // than a mode of the surface, because it is a different measurement — the
  // surface's click says where, and this says what to measure there. It runs
  // for seconds in each direction, so it is stop-and-go by nature and has no
  // continuous form.
  const throughputMutation = useMutation({
    mutationFn: (point: Point) =>
      surveyClient.measureThroughput({ surveyId, x: point.x, y: point.y }),
    // onSettled, not onSuccess: a failed test stores an attempted point
    // (ADR-0009), so the failure ages the point list exactly as a reading does.
    // Invalidating only on success would leave the attempt on disk and off the
    // map until something unrelated refetched.
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['samples', surveyId] }),
        queryClient.invalidateQueries({ queryKey: ['surveys'] }),
        // The floor rail counts this survey's samples per floor, so a stored
        // point ages that list too.
        queryClient.invalidateQueries({ queryKey: ['floors', surveyId] }),
      ]);
    },
  });

  const stopMutation = useMutation({
    mutationFn: () => surveyClient.stopContinuousCapture({ surveyId }),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['samples', surveyId] }),
        queryClient.invalidateQueries({ queryKey: ['surveys'] }),
        // The floor rail counts this survey's samples per floor, so a stored
        // point ages that list too.
        queryClient.invalidateQueries({ queryKey: ['floors', surveyId] }),
      ]);
    },
  });

  // While walking, activating the surface moves the capture; otherwise it takes
  // one point. The pending guard is only the one-shot mode's: moving a walking
  // capture is a position write, not a scan, so it does not have to wait for the
  // sweep in flight.
  function markPosition(point: Point) {
    if (!walking) {
      return;
    }
    if (capturing) {
      walkMutation.mutate(clampTo(point, width, height));
      return;
    }
    if (captureMutation.isPending) {
      return;
    }
    captureMutation.mutate(clampTo(point, width, height));
  }

  function handleClick(event: MouseEvent<HTMLButtonElement>) {
    // Enter and Space arrive as a click too, with no pointer behind it: the
    // browser reports detail 0 for a keyboard activation. That capture goes at
    // the cursor; a pointer click goes where it landed.
    if (event.detail === 0) {
      markPosition(cursor);
      return;
    }
    // Safari does not focus a button on click, and the arrow keys go on from here.
    event.currentTarget.focus();
    // The surface scales to its container; the service wants integer
    // coordinates in the surface's own space, so map the click back through
    // the viewBox.
    const rect = event.currentTarget.getBoundingClientRect();
    if (rect.width === 0 || rect.height === 0) {
      return;
    }
    const point = {
      x: Math.round(((event.clientX - rect.left) / rect.width) * width),
      y: Math.round(((event.clientY - rect.top) / rect.height) * height),
    };
    // A tap on a point whose value has no room shows the value. It takes no
    // sample: the next tap there does.
    const hit = markAt(markPoints, toScreen(point));
    const pin = hit === undefined ? undefined : marks[hit];
    if (pin && !values.get(pin)) {
      setCursor({ x: pin.x, y: pin.y });
      return;
    }
    setCursor(clampTo(point, width, height));
    markPosition(point);
  }

  // Arrow keys only; Enter and Space are the button's own activation and reach
  // handleClick as a click with no pointer.
  function handleKeyDown(event: KeyboardEvent<HTMLButtonElement>) {
    const step = event.shiftKey ? KEY_STEP_FAST : KEY_STEP;
    const moves: Record<string, Point> = {
      ArrowLeft: { x: -step, y: 0 },
      ArrowRight: { x: step, y: 0 },
      ArrowUp: { x: 0, y: -step },
      ArrowDown: { x: 0, y: step },
    };
    const move = moves[event.key];
    if (move) {
      event.preventDefault();
      setCursor((current) =>
        clampTo({ x: current.x + move.x, y: current.y + move.y }, width, height),
      );
    }
  }

  const captured = captureMutation.data;
  const capturedAt = captureMutation.variables;
  // The action that failed most recently in the order the operator would
  // look for it, with the words for what did not happen. Each mutation's error
  // stays until that action runs again.
  const failure = throughputMutation.isError
    ? {
        error: throughputMutation.error,
        phrase: (message: string) => t('pages:surveys.throughputFailed', { error: message }),
      }
    : walkMutation.isError
      ? {
          error: walkMutation.error,
          phrase: (message: string) => t('pages:surveys.walkStartFailed', { error: message }),
        }
      : stopMutation.isError
        ? // Ahead of the walking reading on purpose: the walk may well still
          // be running, and "walking at 12, 40" over a refused stop tells the
          // operator the opposite of what just happened.
          {
            error: stopMutation.error,
            phrase: (message: string) => t('pages:surveys.walkStopFailed', { error: message }),
          }
        : captureMutation.isError
          ? {
              error: captureMutation.error,
              phrase: (message: string) => t('pages:surveys.captureFailed', { error: message }),
            }
          : samplesQuery.isError
            ? {
                error: samplesQuery.error,
                phrase: (message: string) => t('pages:surveys.samplesFailed', { error: message }),
              }
            : null;
  // A walk that stopped by itself says why. Points that simply cease appearing,
  // with a calm surface above them, is the failure this reading exists for.
  const walkStopped =
    capture?.running === false && capture.lastError && !throughputMutation.data
      ? reasonText(capture.lastError, i18n.language)
      : null;
  // A walk whose radio went away, or whose readings cannot be stored, keeps running
  // and tries again; the operator needs to know their steps are not being recorded.
  const walkInterrupted =
    capture?.running === true && capture.interruption
      ? reasonText(capture.interruption, i18n.language)
      : null;
  const status = throughputMutation.data
    ? t('pages:surveys.measured', {
        download: throughputMutation.data.reading?.downloadMbps.toFixed(1) ?? '0',
        upload: throughputMutation.data.reading?.uploadMbps.toFixed(1) ?? '0',
      })
    : walkStopped
      ? t('pages:surveys.walkStopped', { error: walkStopped.message })
      : walkInterrupted
        ? capture?.notStored
          ? t('pages:surveys.walkNotStored', { error: walkInterrupted.message })
          : t('pages:surveys.walkInterrupted', { error: walkInterrupted.message })
        : capturing
          ? t('pages:surveys.walkingAt', { x: capture.x, y: capture.y, count: pins.length })
          : captureMutation.isPending
            ? scanQuery.data?.survey?.waitingForScan
              ? t('pages:surveys.capturingWaits')
              : scanQuery.data?.survey?.scanningAgain
                ? t('pages:surveys.capturingAgain')
                : t('pages:surveys.capturing')
            : captured && capturedAt
              ? t('pages:surveys.captured', {
                  count: captured.networks.length,
                  x: capturedAt.x,
                  y: capturedAt.y,
                  signal: signalText(captured.networks[0]?.signalDbm),
                })
              : pins.length === 0
                ? t('pages:surveys.noSamples')
                : '';

  return (
    <section className="flex flex-col gap-3" aria-labelledby="capture-title">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h3 id="capture-title" className="kicker">
          {t('pages:surveys.captureTitle')}
        </h3>
        <div className="flex items-center gap-3">
          <span className="text-xs text-text-muted" data-testid="capture-count">
            {t('pages:surveys.samplesOnFloor', { count: pins.length })}
          </span>
          {/* Only offered while the survey is walking: continuous capture on a
              paused or completed survey has nothing to write into. */}
          {/* Offered only when the survey names a server. A button that always
              fails is worse than an absent one, and the remedy — name a target
              — is not something a click can discover. */}
          {throughputTarget === '' ? null : (
            <Button
              size="sm"
              disabled={!walking || capturing}
              loading={throughputMutation.isPending}
              onClick={() => throughputMutation.mutate(clampTo(cursor, width, height))}
              data-testid="measure-throughput"
            >
              {throughputMutation.isPending
                ? t('pages:surveys.testing')
                : t('pages:surveys.throughputTest')}
            </Button>
          )}
          <Button
            size="sm"
            disabled={!walking}
            loading={walkMutation.isPending || stopMutation.isPending}
            onClick={() =>
              capturing
                ? stopMutation.mutate()
                : walkMutation.mutate(clampTo(cursor, width, height))
            }
            data-testid="toggle-continuous"
          >
            {capturing ? t('pages:surveys.stopWalking') : t('pages:surveys.startWalking')}
          </Button>
        </div>
      </div>
      <p className="text-sm text-text-secondary">
        {!walking
          ? t('pages:surveys.captureHintIdle')
          : capturing
            ? t('pages:surveys.captureHintWalking')
            : t('pages:surveys.captureHint')}
        {valuesHidden ? ` ${t('pages:surveys.captureHintValues')}` : null}
      </p>

      {/* raw-control: one button, not a clickable picture: the whole surface is a single
          control whose activation samples at a position — where the pointer
          landed, or at the cursor for a keyboard activation. It is not
          disabled while a scan runs: a disabled button drops focus, and the
          click is ignored in capture() instead. It is disabled when the survey
          is not walking, because then it is a picture of stored points, unless
          some of their values have to be asked for. */}
      <button
        ref={surface}
        type="button"
        disabled={!(walking || valuesHidden)}
        aria-label={
          walking
            ? t('pages:surveys.surfaceLabel', { name: surveyName })
            : t('pages:surveys.surfaceLabelIdle', { name: surveyName })
        }
        aria-busy={captureMutation.isPending}
        onClick={handleClick}
        onKeyDown={handleKeyDown}
        onFocus={() => setFocused(true)}
        onBlur={() => setFocused(false)}
        className={`block w-full rounded-xl border border-hairline bg-surface-sunken p-0 focus:outline-2 focus:outline-brand-primary ${
          captureMutation.isPending ? 'cursor-progress' : walking ? 'cursor-crosshair' : ''
        }`}
        data-testid="capture-surface"
        data-walking={walking}
      >
        <svg viewBox={`0 0 ${width} ${height}`} aria-hidden="true" className="block w-full">
          {plan ? <image href={plan.imageUrl} x={0} y={0} width={width} height={height} /> : null}
          {focused && (walking || valuesHidden) ? (
            <g className="stroke-brand-primary" strokeWidth={1.5} data-testid="capture-cursor">
              <line x1={cursor.x - 14} y1={cursor.y} x2={cursor.x + 14} y2={cursor.y} />
              <line x1={cursor.x} y1={cursor.y - 14} x2={cursor.x} y2={cursor.y + 14} />
            </g>
          ) : null}
          {pins.map((pin) =>
            pin.failure ? (
              /* A measurement was attempted here and produced nothing. It is
                 drawn as a cross rather than as a dot on the colour scale,
                 because the scale means signal and no signal was measured — a
                 dot in any colour would read as coverage. Shape, not colour, so
                 a reader who cannot use colour sees the same distinction. */
              <g
                key={pinKey(pin)}
                transform={`translate(${pin.x} ${pin.y}) scale(${pinScale / scale})`}
                data-testid="capture-pin"
                data-failure={pin.failure}
              >
                <title>
                  {t('pages:surveys.sampleFailedHere', {
                    error: reasonText({ code: pin.failure }, i18n.language).message,
                  })}
                </title>
                <g className="stroke-status-error" strokeWidth={2}>
                  <line x1={-7} y1={-7} x2={7} y2={7} />
                  <line x1={-7} y1={7} x2={7} y2={-7} />
                </g>
              </g>
            ) : (
              <g
                key={pinKey(pin)}
                transform={`translate(${pin.x} ${pin.y}) scale(${1 / scale})`}
                data-testid="capture-pin"
                data-interpolated={pin.interpolated ? 'true' : undefined}
              >
                {/* A placed reading is drawn hollow and smaller: its position was
                  worked out from the marks on either side of it, not recorded,
                  and a survey that drew the two alike would show a claim about
                  a position as a record of one. Shape, not only colour — the
                  colour is already carrying the signal. */}
                <circle
                  r={(pin.interpolated ? 5 : PIN_RADIUS) * pinScale}
                  className={
                    pin.interpolated
                      ? `fill-none ${strokeClass(pin.strongestDbm)}`
                      : `${pinClass(pin.strongestDbm)} stroke-surface-raised`
                  }
                  strokeWidth={2 * pinScale}
                />
                <PinValue at={values.get(pin)} text={signalText(pin.strongestDbm)} />
              </g>
            ),
          )}
        </svg>
      </button>

      {failure ? (
        <ActionFailure error={failure.error} phrase={failure.phrase} data-testid="capture-error" />
      ) : status ? (
        <p
          className={`text-sm ${walkStopped ? 'text-status-error' : walkInterrupted ? 'text-status-warning' : 'text-text-secondary'}`}
          data-testid="capture-status"
        >
          {status}
          {walkStopped?.hint ? (
            <span className="block text-text-secondary">{walkStopped.hint}</span>
          ) : null}
        </p>
      ) : null}
    </section>
  );
}

function PinValue({ at, text }: { at: PlacedValue | undefined; text: string }) {
  return at ? (
    <text x={at.dx} y={at.dy} className="figure fill-text-primary text-xs" data-testid="pin-value">
      {text}
    </text>
  ) : null;
}

/**
 * Capture time plus position identifies a point. Two captures at one spot are
 * two points, and they cannot share a millisecond: a scan takes seconds.
 */
function pinKey(pin: SurveySample): string {
  const at = pin.capturedAt ? timestampMs(pin.capturedAt) : 0;
  return `${at}:${pin.x}:${pin.y}`;
}

function clampTo(point: Point, width: number, height: number): Point {
  return {
    x: Math.min(Math.max(point.x, 0), width),
    y: Math.min(Math.max(point.y, 0), height),
  };
}

function signalText(strongestDbm: number | undefined): string {
  return strongestDbm === undefined ? '—' : formatSignal(strongestDbm, 'dBm');
}

function pinClass(strongestDbm: number | undefined): string {
  if (strongestDbm === undefined) {
    return 'fill-text-muted';
  }
  if (strongestDbm >= GOOD_DBM) {
    return 'fill-status-success';
  }
  if (strongestDbm >= WEAK_DBM) {
    return 'fill-status-warning';
  }
  return 'fill-status-error';
}

/**
 * The outline colour for a placed reading, matching the fill a pinned one gets
 * so the same signal reads the same either way.
 */
function strokeClass(strongestDbm: number | undefined): string {
  if (strongestDbm === undefined) {
    return 'stroke-text-muted';
  }
  if (strongestDbm >= GOOD_DBM) {
    return 'stroke-status-success';
  }
  if (strongestDbm >= WEAK_DBM) {
    return 'stroke-status-warning';
  }
  return 'stroke-status-error';
}
