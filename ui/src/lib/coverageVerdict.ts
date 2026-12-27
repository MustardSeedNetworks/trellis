import { Code, ConnectError } from '@connectrpc/connect';
import type { TFunction } from 'i18next';
import type { GetCoverageResponse } from '@/gen/trellis/survey/v1/survey_pb';
import type { Metric } from '@/lib/coverageLayers';
import { failureMessage } from '@/lib/failure';
import { formatCoverageScore } from '@/lib/format';
import type { VerdictState } from '@/lib/verdictState';

/**
 * FailedPrecondition on a layer is the service saying the walk never measured
 * that metric — SNR from a radio that reports no noise floor (#600). It is a
 * fact about the survey, told apart by its code rather than its message
 * (#607), and never a failure to render or analyse.
 */
export function isUnmeasured(error: unknown): boolean {
  return error != null && ConnectError.from(error).code === Code.FailedPrecondition;
}

/**
 * What an unmeasured layer says, on the surface and in the findings alike. The
 * SNR body explains a walk whose adapter reported no noise floor, so it is
 * only true of a survey that was walked.
 */
export function unmeasuredCopy(
  metric: Metric,
  metricLabel: string,
  t: TFunction<['common', 'pages']>,
  walked = true,
) {
  return {
    headline: t('pages:coverage.layerUnmeasured', { metric: metricLabel }),
    body: walked && metric === 'snr' ? t('pages:coverage.snrUnmeasuredBody') : undefined,
  };
}

type Recommendation = Pick<
  GetCoverageResponse['recommendations'][number],
  'finding' | 'zones' | 'above' | 'upTo'
>;

type Translate = TFunction<['common', 'pages']>;
type Figures = { count: number; above: number | undefined; upTo: number };

/** The advice on signal strength for everything the service can find. */
function rssiAdvice(figures: Figures, t: Translate) {
  return {
    critical: t('pages:coverage.advice.rssi.critical'),
    poor: t('pages:coverage.advice.rssi.poor'),
    moderate: t('pages:coverage.advice.rssi.moderate'),
    good: t('pages:coverage.advice.rssi.good'),
    excellent: t('pages:coverage.advice.rssi.excellent'),
    severeZones: t('pages:coverage.advice.rssi.severeZones', figures),
    moderateZones: t('pages:coverage.advice.rssi.moderateZones', figures),
    minorZones: t('pages:coverage.advice.rssi.minorZones', figures),
    fewSamples: t('pages:coverage.advice.rssi.fewSamples'),
    clean: t('pages:coverage.advice.rssi.clean'),
  };
}

/** The advice on the noise margin for everything the service can find. */
function snrAdvice(figures: Figures, t: Translate) {
  return {
    critical: t('pages:coverage.advice.snr.critical'),
    poor: t('pages:coverage.advice.snr.poor'),
    moderate: t('pages:coverage.advice.snr.moderate'),
    good: t('pages:coverage.advice.snr.good'),
    excellent: t('pages:coverage.advice.snr.excellent'),
    severeZones: t('pages:coverage.advice.snr.severeZones', figures),
    moderateZones: t('pages:coverage.advice.snr.moderateZones', figures),
    minorZones: t('pages:coverage.advice.snr.minorZones', figures),
    fewSamples: t('pages:coverage.advice.snr.fewSamples'),
    clean: t('pages:coverage.advice.snr.clean'),
  };
}

/**
 * The advice for each finding, in the page's language. The service's
 * TestEveryFindingHasItsAdvice holds the texts to what it can find.
 */
function adviceFor(metric: Metric, recommendations: Recommendation[], t: Translate): string[] {
  const advice = metric === 'snr' ? snrAdvice : rssiAdvice;
  return recommendations.map(({ finding, zones, above, upTo }) => {
    const texts = advice({ count: zones, above, upTo }, t);
    return texts[finding as keyof typeof texts];
  });
}

interface CoverageState {
  metric: Metric;
  metricLabel: string;
  threshold: number;
  unit: string;
  hasSurvey: boolean;
  /** The survey holds no samples, so no measured layer was asked for. */
  unwalked: boolean;
  loading: boolean;
  error: unknown;
  coverage:
    | {
        coverageScore: number;
        deadZoneCount: number;
        unprovenCount: number;
        recommendations: Recommendation[];
      }
    | undefined;
  sampleCount: number | undefined;
}

interface CoverageVerdict {
  state: VerdictState;
  headline: string;
  body?: string;
  figures: { label: string; value: string }[];
  recommendations: string[];
}

/** Turns the analysis into the sentence the findings panel leads with. */
export function describeCoverage(
  {
    metric,
    metricLabel,
    threshold,
    unit,
    hasSurvey,
    unwalked,
    loading,
    error,
    coverage,
    sampleCount,
  }: CoverageState,
  t: TFunction<['common', 'pages']>,
): CoverageVerdict {
  if (!hasSurvey) {
    return {
      state: 'unknown',
      headline: t('pages:coverage.noSurveySelected'),
      body: t('pages:coverage.noSurveySelectedBody'),
      figures: [],
      recommendations: [],
    };
  }
  if (unwalked || isUnmeasured(error)) {
    return {
      state: 'unknown',
      ...unmeasuredCopy(metric, metricLabel, t, !unwalked),
      figures: [],
      recommendations: [],
    };
  }
  if (error) {
    return {
      state: 'unknown',
      headline: t('pages:coverage.notArriving'),
      body: t('pages:coverage.surveyServiceSilent', {
        error: failureMessage(error, t('common:actionError.network')),
      }),
      figures: [],
      recommendations: [],
    };
  }
  if (loading || !coverage) {
    return {
      state: 'unknown',
      headline: t('pages:coverage.analysing'),
      figures: [],
      recommendations: [],
    };
  }

  const recommendations = adviceFor(metric, coverage.recommendations, t);
  const figures = [
    { label: t('common:labels.coverageScore'), value: formatCoverageScore(coverage.coverageScore) },
    { label: t('common:labels.deadZones'), value: String(coverage.deadZoneCount) },
    {
      label: t('common:labels.samples'),
      value: sampleCount === undefined ? '—' : String(sampleCount),
    },
  ];

  const unproven =
    coverage.unprovenCount > 0
      ? t('pages:coverage.unproven', { count: coverage.unprovenCount })
      : undefined;
  if (coverage.deadZoneCount === 0) {
    return {
      state: 'ok',
      headline: t('pages:coverage.noDeadZones', { threshold, unit }),
      body: unproven,
      figures,
      recommendations,
    };
  }
  return {
    state: 'warn',
    headline: t('pages:coverage.deadZones', { count: coverage.deadZoneCount, threshold, unit }),
    body: [
      metric === 'snr' ? t('pages:coverage.deadZoneBodySnr') : t('pages:coverage.deadZoneBodyRssi'),
      unproven,
    ]
      .filter(Boolean)
      .join(' '),
    figures,
    recommendations,
  };
}
