import type { TFunction } from 'i18next';
import { surveyClient } from '@/lib/client';
import { COVERAGE_METRIC_COPY } from '@/lib/coverageThreshold';
import type { Band } from '@/lib/placement';

/* The layers Coverage draws, and how each one is asked for.

   Mbps is a glossary term like RSSI and SNR. The throughput layer has no
   glossary name: "Download" alone read as a file action rather than as the
   layer being plotted (trellis#476), so it carries ordinary English copy from
   the catalogue instead. */
export const METRICS = [
  { id: 'rssi', ...COVERAGE_METRIC_COPY.rssi },
  { id: 'snr', ...COVERAGE_METRIC_COPY.snr },
  { id: 'download', glossary: undefined, unit: 'Mbps' },
  { id: 'predicted_rssi', glossary: undefined, unit: 'dBm' },
  { id: 'predicted_delta', glossary: undefined, unit: 'dB' },
] as const;

export type Metric = (typeof METRICS)[number]['id'];

/** The layers drawn from placed APs, which are asked for one band at a time. */
export function isPredictedLayer(metric: Metric): boolean {
  return metric === 'predicted_rssi' || metric === 'predicted_delta';
}

/** A layer's name: its glossary term, or plain English where it has none. */
export function metricName(metric: Metric, t: TFunction<['common', 'pages']>): string {
  const glossary = METRICS.find((m) => m.id === metric)?.glossary;
  if (glossary !== undefined) {
    return glossary;
  }
  if (metric === 'predicted_rssi') {
    return t('pages:coverage.metricPredicted');
  }
  return metric === 'predicted_delta'
    ? t('pages:coverage.metricPredictedDelta')
    : t('pages:coverage.metricDownload');
}

/** The request field for one AP; absent, not empty, means every AP. */
export function apField(bssid: string) {
  return bssid === '' ? {} : { bssid };
}

/** What a map is of: a survey's floor, or a combined map. */
export type CoverageSubject = { surveyId: string; floorId: string } | { combinedMapId: string };

/** The start of a query key about the subject. */
export function subjectKey(subject: CoverageSubject | undefined) {
  if (subject === undefined) {
    return [undefined];
  }
  return 'combinedMapId' in subject ? [subject.combinedMapId] : [subject.surveyId, subject.floorId];
}

/**
 * One heatmap request, shared by the map on screen and the heard-AP list. The
 * band is only part of a predicted layer's request: the measured layers ignore
 * it, and keying them on it would re-fetch the same map when the band changes.
 */
export function heatmapOptions(
  subject: CoverageSubject | undefined,
  metric: Metric,
  bssid: string,
  band: Band,
  /** False while the answer is already known: a survey with no samples has no measured layer. */
  enabled = true,
) {
  const forBand = isPredictedLayer(metric) ? { band } : {};
  return {
    queryKey: ['heatmap', ...subjectKey(subject), metric, bssid, forBand],
    queryFn: () =>
      surveyClient.getHeatmap({
        ...subject,
        metric,
        ...forBand,
        ...apField(bssid),
      }),
    enabled: subject !== undefined && enabled,
  };
}
