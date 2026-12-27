import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { EmptyState } from '@mustardseednetworks/ui-shared/EmptyState';
import { Skeleton } from '@mustardseednetworks/ui-shared/Skeleton';
import { Signal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { HeatmapSurface } from '@/components/HeatmapSurface';
import type { CombinedMap, CombinedMapParts } from '@/gen/trellis/survey/v1/survey_pb';
import { numberedAdapter } from '@/lib/combinedMap';
import type { Metric } from '@/lib/coverageLayers';
import { isUnmeasured, unmeasuredCopy } from '@/lib/coverageVerdict';
import { failureMessage } from '@/lib/failure';

interface CoverageSurfaceProps {
  unwalked: boolean;
  heatmapLoading: boolean;
  heatmapError: unknown;
  heatmap:
    | {
        png: Uint8Array;
        width: number;
        height: number;
        grid: number[];
        gridCols: number;
        gridRows: number;
        cellSize: number;
        combined?: CombinedMapParts | undefined;
      }
    | undefined;
  metric: Metric;
  metricLabel: string;
  unit: string;
  /** What to say where nothing was heard. */
  unheardLabel: string;
  /** The combined map in view when none of its walks can be drawn. */
  combinedMap: CombinedMap | undefined;
}

/**
 * The surface says which of its several failures happened. A blank card would
 * read as "this floor has no coverage" in every one of them.
 */
export function CoverageSurface({
  unwalked,
  heatmapLoading,
  heatmapError,
  heatmap,
  metric,
  metricLabel,
  unit,
  unheardLabel,
  combinedMap,
}: CoverageSurfaceProps) {
  const { t } = useTranslation(['common', 'pages']);
  if (combinedMap) {
    return (
      <div data-testid="surface-message">
        <EmptyState
          icon={<Signal className="h-6 w-6" />}
          title={t('pages:combined.empty')}
          hint={
            combinedMap.walks.length === 0
              ? t('pages:combined.emptyDeleted')
              : t('pages:combined.emptyBody')
          }
        />
      </div>
    );
  }
  if (unwalked || isUnmeasured(heatmapError)) {
    const copy = unmeasuredCopy(metric, metricLabel, t, !unwalked);
    /* A delta can be missing for several reasons — no scale, no BSSID placed,
       a walk that never heard one — and only the service knows which. */
    const body =
      metric === 'predicted_delta'
        ? failureMessage(heatmapError, t('common:actionError.network'))
        : copy.body;
    return (
      <div data-testid="surface-message">
        <EmptyState
          icon={<Signal className="h-6 w-6" />}
          title={copy.headline}
          {...(body ? { hint: body } : {})}
        />
      </div>
    );
  }
  if (heatmapError) {
    /* A survey with no floor plan is the common case here, and the service
       says so in its message — worth quoting rather than replacing. */
    return (
      <div data-testid="surface-message">
        <Alert tone="error">
          {t('pages:coverage.heatmapFailed', {
            error: failureMessage(heatmapError, t('common:actionError.network')),
          })}
        </Alert>
      </div>
    );
  }
  if (heatmapLoading || !heatmap) {
    return (
      <div className="flex flex-col gap-3" data-testid="surface-message">
        <Skeleton className="aspect-[4/3] max-h-[70vh]" />
        <p className="text-sm text-text-muted">{t('pages:coverage.renderingHeatmap')}</p>
      </div>
    );
  }
  return (
    <HeatmapSurface
      png={heatmap.png}
      width={heatmap.width}
      height={heatmap.height}
      grid={heatmap.grid}
      gridCols={heatmap.gridCols}
      gridRows={heatmap.gridRows}
      cellSize={heatmap.cellSize}
      unit={unit}
      metric={metric}
      unheardLabel={unheardLabel}
      sources={
        heatmap.combined && {
          owner: heatmap.combined.owner,
          names: heatmap.combined.adapters.map((part, i) => numberedAdapter(part, i, t)),
        }
      }
    />
  );
}
