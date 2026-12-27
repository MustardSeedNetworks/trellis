import { Button } from '@mustardseednetworks/ui-shared/Button';
import { Minus, Plus } from 'lucide-react';
import { type ReactNode, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { bytesToDataUrl, formatSignal } from '@/lib/format';

/** Zoom bounds and step. 1 is fit-to-panel; 4 is where a 10 px cell is a
 *  readable block on a laptop panel. */
const MIN_ZOOM = 1;
const MAX_ZOOM = 4;
const ZOOM_STEP = 0.25;

/** One clamp for every way the zoom can change, so a gesture cannot reach a
 *  factor a button could not. */
function clampZoom(next: number) {
  return Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, Number(next.toFixed(2))));
}

export interface HeatmapSurfaceProps {
  png: Uint8Array;
  width: number;
  height: number;
  /** Row-major, one value per cellSize-by-cellSize block. */
  grid: number[];
  gridCols: number;
  gridRows: number;
  cellSize: number;
  /** "dBm" for rssi, "dB" for snr. */
  unit: string;
  metric: string;
  /** What to say where `grid` has negative infinity: nothing was heard there. */
  unheardLabel?: string;
  /** On a combined map, whose value each cell of `grid` is. */
  sources?: { owner: number[]; names: string[] } | undefined;
  /** Drawn over the image in its own pixels, so it follows the zoom. */
  overlay?: ReactNode;
}

/**
 * The measured surface: the rendered heatmap, the value under the pointer, and
 * zoom.
 *
 * The readout comes from the grid the service painted with, not from the
 * pixel under the cursor. Heat is composited at partial alpha over the floor
 * plan, so the colour on screen is not the colour the scale chose and reading
 * a value back from it would be confidently wrong.
 */
export function HeatmapSurface({
  png,
  width,
  height,
  grid,
  gridCols,
  gridRows,
  cellSize,
  unit,
  metric,
  unheardLabel = '',
  sources,
  overlay,
}: HeatmapSurfaceProps) {
  const { t } = useTranslation(['common', 'pages']);
  const imageRef = useRef<HTMLImageElement>(null);
  const viewportRef = useRef<HTMLElement>(null);
  const frameRef = useRef<HTMLDivElement>(null);
  const [zoom, setZoom] = useState(MIN_ZOOM);
  const [reading, setReading] = useState<{
    value: number;
    x: number;
    y: number;
    cell: number;
  } | null>(null);

  const readAt = useCallback(
    (clientX: number, clientY: number) => {
      const image = imageRef.current;
      if (!image || gridCols === 0 || gridRows === 0 || cellSize <= 0) {
        return;
      }

      /* The image is laid out at whatever width the panel allows and then
         scaled by the zoom transform, so a client position has to come back
         through both before it means an image pixel. Deriving the factor from
         the rendered box covers the two together. */
      const box = image.getBoundingClientRect();
      if (box.width === 0 || box.height === 0) {
        return;
      }
      const x = Math.floor(((clientX - box.left) / box.width) * width);
      const y = Math.floor(((clientY - box.top) / box.height) * height);

      const col = Math.floor(x / cellSize);
      const row = Math.floor(y / cellSize);
      /* Off the grid is not zero. The pointer can sit inside the image and
         past the last whole cell, and printing 0 dBm there would be a
         measurement nobody took. */
      if (col < 0 || col >= gridCols || row < 0 || row >= gridRows) {
        setReading(null);
        return;
      }

      /* NaN is a cell the layer has nothing to say about: a prediction error
         where the walk never went. */
      const cell = row * gridCols + col;
      const value = grid[cell];
      if (value === undefined || Number.isNaN(value)) {
        setReading(null);
        return;
      }
      setReading({ value, x, y, cell });
    },
    [cellSize, grid, gridCols, gridRows, height, width],
  );

  function changeZoom(delta: number) {
    setZoom((current) => clampZoom(current + delta));
  }

  /* Ctrl+wheel is the zoom gesture on a mouse, and a trackpad pinch arrives as
     the same event with ctrlKey set, so one handler covers both. It is
     attached here rather than as onWheel because React registers wheel at the
     root as a PASSIVE listener: preventDefault inside onWheel is ignored, and
     the browser would zoom the whole page on top of the surface. A plain wheel
     is left alone — the region scrolls, which is how an operator moves around
     a plan that is larger than the panel. */
  useEffect(() => {
    const viewport = viewportRef.current;
    if (!viewport) {
      return;
    }

    function zoomOnPinch(event: WheelEvent) {
      if (!event.ctrlKey) {
        return;
      }
      event.preventDefault();
      setZoom((current) => clampZoom(current + (event.deltaY < 0 ? ZOOM_STEP : -ZOOM_STEP)));
    }

    viewport.addEventListener('wheel', zoomOnPinch, { passive: false });
    return () => viewport.removeEventListener('wheel', zoomOnPinch);
  }, []);

  /* The reading follows the pointer over the frame rather than the image, so
     it still works under an overlay, which covers the image it is drawn on. A
     native listener for the same reason as the wheel: the frame is not a
     control, and the read-out is announced for those not using a pointer. */
  useEffect(() => {
    const frame = frameRef.current;
    if (!frame) {
      return;
    }
    const read = (event: MouseEvent) => readAt(event.clientX, event.clientY);
    const clear = () => setReading(null);
    frame.addEventListener('mousemove', read);
    frame.addEventListener('mouseleave', clear);
    return () => {
      frame.removeEventListener('mousemove', read);
      frame.removeEventListener('mouseleave', clear);
    };
  }, [readAt]);

  const prompt = t('pages:coverage.readingPrompt');
  const describe = useCallback(
    (value: number, x: number, y: number, adapter: string | undefined) => {
      const heard = value === Number.NEGATIVE_INFINITY ? unheardLabel : formatSignal(value, unit);
      const text = t('pages:coverage.readingAt', { value: heard, x, y });
      return adapter === undefined
        ? text
        : t('pages:combined.readingFrom', { reading: text, adapter });
    },
    [t, unheardLabel, unit],
  );
  const readout = reading
    ? describe(
        reading.value,
        reading.x,
        reading.y,
        sources?.names[sources.owner[reading.cell] ?? -1],
      )
    : prompt;

  /* Everything the read-out can grow to. The room for it is kept from the
     start: a read-out that takes a line more or less moves the map under the
     pointer, and a press then lands beside what it was meant for. */
  const longest = useMemo(() => {
    let low = Number.POSITIVE_INFINITY;
    let high = Number.NEGATIVE_INFINITY;
    let unheard = false;
    for (const value of grid) {
      if (value === Number.NEGATIVE_INFINITY) {
        unheard = true;
      } else if (!Number.isNaN(value)) {
        low = Math.min(low, value);
        high = Math.max(high, value);
      }
    }
    const values = [
      ...(low > high ? [] : [low, high]),
      ...(unheard ? [Number.NEGATIVE_INFINITY] : []),
    ];
    const texts = [undefined, ...(sources?.names ?? [])].flatMap((adapter) =>
      values.map((value) => describe(value, width, height, adapter)),
    );
    return [...new Set([prompt, ...texts])];
  }, [describe, grid, height, prompt, sources, width]);

  return (
    /* The controls sit inside the scrolling region rather than above it. A
       region that scrolls must be reachable from a keyboard, and the honest
       way to satisfy that is real focusable content inside it — tabIndex on
       the container itself is a non-interactive element pretending to be one.
       With the buttons in here, Tab reaches them and the arrow keys then pan
       the region they are in. Sticky keeps them in view while it scrolls. */
    <section
      ref={viewportRef}
      className="max-h-[70vh] overflow-auto rounded-xl border border-hairline"
      aria-label={t('pages:coverage.surfaceRegion')}
      data-testid="heatmap-viewport"
      data-zoom={zoom}
    >
      <div className="sticky top-0 z-10 flex flex-wrap items-center gap-2 border-b border-hairline bg-surface-raised px-3 py-2">
        <span className="kicker">{t('pages:coverage.zoom')}</span>
        <div className="flex gap-1">
          <Button
            variant="ghost"
            size="sm"
            iconOnly
            icon={<Minus className="h-4 w-4" />}
            onClick={() => changeZoom(-ZOOM_STEP)}
            disabled={zoom <= MIN_ZOOM}
            aria-label={t('pages:coverage.zoomOut')}
            data-testid="zoom-out"
          />
          <Button
            variant="ghost"
            size="sm"
            iconOnly
            icon={<Plus className="h-4 w-4" />}
            onClick={() => changeZoom(ZOOM_STEP)}
            disabled={zoom >= MAX_ZOOM}
            aria-label={t('pages:coverage.zoomIn')}
            data-testid="zoom-in"
          />
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setZoom(MIN_ZOOM)}
            disabled={zoom === MIN_ZOOM}
            aria-label={t('pages:coverage.zoomReset')}
            data-testid="zoom-reset"
          >
            {t('pages:coverage.zoomFit')}
          </Button>
        </div>
        <span className="figure text-xs text-text-muted" data-testid="zoom-level">
          {`${Math.round(zoom * 100)}%`}
        </span>

        <div className="figure ml-auto grid text-xs sm:text-right text-text-secondary">
          {longest.map((text) => (
            <span key={text} aria-hidden="true" className="invisible col-start-1 row-start-1">
              {text}
            </span>
          ))}
          {/* Announced rather than only drawn: a value that exists solely as a
              tooltip is invisible to a screen reader and to a keyboard user. */}
          <output
            aria-live="polite"
            className="col-start-1 row-start-1"
            data-testid="heatmap-readout"
          >
            {readout}
          </output>
        </div>
      </div>

      <div
        className="relative max-w-none"
        style={{ width: `${zoom * 100}%` }}
        ref={frameRef}
        data-testid="heatmap-frame"
      >
        <img
          ref={imageRef}
          src={bytesToDataUrl(png, 'image/png')}
          alt={t('pages:coverage.heatmapAlt', { metric: metric.toUpperCase() })}
          width={width}
          height={height}
          className="block w-full"
          data-testid="heatmap-image"
        />
        {overlay}
      </div>
    </section>
  );
}
