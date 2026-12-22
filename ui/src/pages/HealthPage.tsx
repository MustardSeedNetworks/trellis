import { Button } from '@mustardseednetworks/ui-shared/Button';
import { Card, CardRow } from '@mustardseednetworks/ui-shared/Card';
import { type RollupState, StatusRollup } from '@mustardseednetworks/ui-shared/StatusRollup';
import { useQuery } from '@tanstack/react-query';
import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';
import { failureMessage } from '@/lib/failure';
import { fetchHealth, type HealthCheckResult, type HealthReport } from '@/lib/health';

/**
 * Health — whether this daemon is ready, what build it runs, and how to collect
 * diagnostics for support. A failed read is `unknown`, never a quiet "ready":
 * the page cannot vouch for a daemon it could not ask.
 */
export function HealthPage() {
  const { t } = useTranslation(['common', 'pages']);
  const health = useQuery({
    queryKey: ['health'],
    queryFn: ({ signal }) => fetchHealth(signal),
    staleTime: 0,
    retry: false,
  });
  // A refresh that fails keeps the last report in the cache; showing it under
  // an unknown verdict would present a stale reading as current.
  const report = health.error ? undefined : health.data;
  const noReport = health.error ? t('pages:health.noReport') : undefined;

  let state: RollupState = 'unknown';
  let headline = t('pages:health.loading');
  let body: string | undefined;
  if (health.error) {
    headline = t('pages:health.unreadable');
    body = failureMessage(health.error, t('common:actionError.network'));
  } else if (report?.status === 'ready') {
    state = 'ok';
    headline = t('pages:health.ready');
  } else if (report?.status === 'not_ready') {
    state = 'crit';
    headline = t('pages:health.notReady');
    body = t('pages:health.notReadyBody');
  }

  return (
    <div className="flex flex-col gap-4">
      <div data-testid="health-rollup" data-state={state}>
        <StatusRollup
          state={state}
          stateLabels={{
            ok: t('common:status.ok'),
            warn: t('common:status.warn'),
            crit: t('common:status.crit'),
            unknown: t('common:status.unknown'),
            idle: t('common:status.idle'),
          }}
          headline={headline}
          {...(body === undefined ? {} : { body })}
          actions={
            <Button
              onClick={() => void health.refetch()}
              disabled={health.isFetching}
              data-testid="health-refresh"
            >
              {t('pages:health.refresh')}
            </Button>
          }
        />
      </div>

      <Card
        title={t('pages:health.daemon')}
        loading={health.isPending}
        empty={noReport}
        data-testid="health-daemon"
      >
        {report ? <DaemonRows report={report} t={t} /> : null}
      </Card>

      <Card
        title={t('pages:health.readiness')}
        loading={health.isPending}
        empty={noReport}
        data-testid="health-checks"
      >
        {report
          ? Object.entries(report.checks).map(([name, check]) => (
              <CheckRow key={name} name={name} check={check} t={t} />
            ))
          : null}
      </Card>

      <Card title={t('pages:health.diagnostics')} data-testid="health-support-bundle">
        <p className="text-sm text-text-secondary">{t('pages:health.supportBundleIntro')}</p>
        <code className="mt-2 block font-mono text-sm text-text-primary">
          trellisd support-bundle
        </code>
        <p className="mt-2 text-sm text-text-secondary">
          {t('pages:health.supportBundleRedacted')}
        </p>
      </Card>
    </div>
  );
}

interface RowProps {
  t: TFunction<['common', 'pages']>;
}

function DaemonRows({ report, t }: RowProps & { report: HealthReport }) {
  const startedAt = new Date(report.startedAt);

  return (
    <>
      <CardRow label={t('pages:health.version')} value={report.version || '—'} mono />
      <CardRow label={t('pages:health.commit')} value={report.commit.slice(0, 7) || '—'} mono />
      <CardRow label={t('pages:health.uptime')} value={formatUptime(report.uptime, t)} />
      <CardRow
        label={t('pages:health.startedAt')}
        value={Number.isNaN(startedAt.getTime()) ? '—' : startedAt.toLocaleString()}
      />
      <CardRow
        label={t('pages:health.platform')}
        value={`${report.platform.os}/${report.platform.arch}`}
        mono
      />
      <CardRow label={t('pages:health.goVersion')} value={report.platform.goVersion} mono />
    </>
  );
}

function CheckRow({ name, check, t }: RowProps & { name: string; check: HealthCheckResult }) {
  return (
    <div data-testid="health-check" data-check={name} data-status={check.status}>
      <CardRow
        label={checkLabel(name, t)}
        status={check.status === 'ok' ? 'success' : 'error'}
        value={
          check.status === 'ok'
            ? t('pages:health.checkOk')
            : t('pages:health.checkError', { error: check.error ?? '' })
        }
        wrap
      />
    </div>
  );
}

/* Each known check is a literal key so the key checker can see it; a check this
   build does not know yet is shown by its wire name rather than hidden. */
function checkLabel(name: string, t: RowProps['t']): string {
  switch (name) {
    case 'surveyStore':
      return t('pages:health.checks.surveyStore');
    case 'operatorAccount':
      return t('pages:health.checks.operatorAccount');
    default:
      return name;
  }
}

function formatUptime(seconds: number, t: RowProps['t']): string {
  const days = Math.floor(seconds / 86_400);
  const hours = Math.floor((seconds % 86_400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (days > 0) {
    return t('pages:health.uptimeDays', { days, hours });
  }
  if (hours > 0) {
    return t('pages:health.uptimeHours', { hours, minutes });
  }
  if (minutes > 0) {
    return t('pages:health.uptimeMinutes', { minutes });
  }
  return t('pages:health.uptimeSeconds', { seconds });
}
