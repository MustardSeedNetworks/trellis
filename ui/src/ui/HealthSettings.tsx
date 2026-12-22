import { Button } from '@mustardseednetworks/ui-shared/Button';
import { Card, CardRow } from '@mustardseednetworks/ui-shared/Card';
import { type RollupState, StatusRollup } from '@mustardseednetworks/ui-shared/StatusRollup';
import { useLocale } from '@mustardseednetworks/ui-shared/useLocale';
import { useQuery } from '@tanstack/react-query';
import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';
import { failureMessage } from '@/lib/failure';
import { fetchHealth, type HealthCheckResult, type HealthReport } from '@/lib/health';

/**
 * Settings > Health: whether this daemon is ready, what build it runs, and how
 * to collect diagnostics for support. A failed read is `unknown`, never a quiet "ready":
 * the page cannot vouch for a daemon it could not ask.
 */
export function HealthSettings() {
  const { t } = useTranslation('common');
  const health = useQuery({
    queryKey: ['health'],
    queryFn: ({ signal }) => fetchHealth(signal),
    staleTime: 0,
    retry: false,
  });
  // A refresh that fails keeps the last report in the cache; showing it under
  // an unknown verdict would present a stale reading as current.
  const report = health.error ? undefined : health.data;
  const noReport = health.error ? t('health.noReport') : undefined;

  let state: RollupState = 'unknown';
  let headline = t('health.loading');
  let body: string | undefined;
  if (health.error) {
    headline = t('health.unreadable');
    body = failureMessage(health.error, t('actionError.network'));
  } else if (report?.status === 'ready') {
    state = 'ok';
    headline = t('health.ready');
  } else if (report?.status === 'not_ready') {
    state = 'crit';
    headline = t('health.notReady');
    body = t('health.notReadyBody');
  }

  return (
    <div className="flex flex-col gap-4" data-testid="settings-health">
      <div data-testid="health-rollup" data-state={state}>
        <StatusRollup
          state={state}
          stateLabels={{
            ok: t('status.ok'),
            warn: t('status.warn'),
            crit: t('status.crit'),
            unknown: t('status.unknown'),
            idle: t('status.idle'),
          }}
          headline={headline}
          {...(body === undefined ? {} : { body })}
          actions={
            <Button
              onClick={() => void health.refetch()}
              disabled={health.isFetching}
              data-testid="health-refresh"
            >
              {t('health.refresh')}
            </Button>
          }
        />
      </div>

      <Card
        title={t('health.daemon')}
        loading={health.isPending}
        empty={noReport}
        data-testid="health-daemon"
      >
        {report ? <DaemonRows report={report} t={t} /> : null}
      </Card>

      <Card
        title={t('health.readiness')}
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

      <Card title={t('health.diagnostics')} data-testid="health-support-bundle">
        <p className="text-sm text-text-secondary">{t('health.supportBundleIntro')}</p>
        <code className="mt-2 block font-mono text-sm text-text-primary">
          trellisd support-bundle
        </code>
        <p className="mt-2 text-sm text-text-secondary">{t('health.supportBundleRedacted')}</p>
      </Card>
    </div>
  );
}

interface RowProps {
  t: TFunction<'common'>;
}

function DaemonRows({ report, t }: RowProps & { report: HealthReport }) {
  const locale = useLocale();
  const startedAt = new Date(report.startedAt);

  return (
    <>
      <CardRow label={t('health.version')} value={report.version || '—'} mono />
      <CardRow label={t('health.commit')} value={report.commit.slice(0, 7) || '—'} mono />
      <CardRow label={t('health.uptime')} value={formatUptime(report.uptime, t)} />
      <CardRow
        label={t('health.startedAt')}
        value={Number.isNaN(startedAt.getTime()) ? '—' : startedAt.toLocaleString(locale)}
      />
      <CardRow
        label={t('health.platform')}
        value={`${report.platform.os}/${report.platform.arch}`}
        mono
      />
      <CardRow label={t('health.goVersion')} value={report.platform.goVersion} mono />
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
            ? t('health.checkOk')
            : t('health.checkError', { error: check.error ?? '' })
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
      return t('health.checks.surveyStore');
    case 'operatorAccount':
      return t('health.checks.operatorAccount');
    default:
      return name;
  }
}

function formatUptime(seconds: number, t: RowProps['t']): string {
  const days = Math.floor(seconds / 86_400);
  const hours = Math.floor((seconds % 86_400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (days > 0) {
    return t('health.uptimeDays', { days, hours });
  }
  if (hours > 0) {
    return t('health.uptimeHours', { hours, minutes });
  }
  if (minutes > 0) {
    return t('health.uptimeMinutes', { minutes });
  }
  return t('health.uptimeSeconds', { seconds });
}
