import { Skeleton } from '@mustardseednetworks/ui-shared/Skeleton';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { daemonClient } from '@/lib/client';
import { CaptureAdapters } from '@/ui/CaptureAdapters';
import { HostReadiness } from '@/ui/HostReadiness';
import { RestartTrellis } from '@/ui/RestartTrellis';
import { SettingsFacts } from '@/ui/SettingsFacts';
import { TrustCertificate } from '@/ui/TrustCertificate';

/**
 * What the running daemon was started with, read from its own API, and the
 * host actions an administrator takes on it. The facts are non-secret: the
 * daemon does not send the credential or key material, so there is nothing
 * here to hide.
 */
export function DaemonSettings() {
  const { t } = useTranslation('common');
  const query = useQuery({
    queryKey: ['daemon-config'],
    queryFn: () => daemonClient.getConfig({}),
  });

  const captureModeLabel = (mode: string) => {
    switch (mode) {
      case 'scan':
        return t('settings.captureModes.scan');
      case 'monitor':
        return t('settings.captureModes.monitor');
      case 'unavailable':
        return t('settings.captureModes.unavailable');
      default:
        return mode;
    }
  };
  const config = query.data;

  return (
    <div className="flex flex-col gap-4" data-testid="settings-daemon">
      <p className="text-sm text-text-muted">{t('settings.daemonHint')}</p>
      {query.isError ? (
        <ActionFailure
          error={query.error}
          phrase={(message) => t('settings.daemonUnavailable', { error: message })}
          onRetry={() => query.refetch()}
        />
      ) : config === undefined ? (
        <Skeleton lines={6} />
      ) : (
        <SettingsFacts
          facts={[
            { label: t('settings.listenAddr'), value: config.listenAddr },
            { label: t('settings.dataDir'), value: config.dataDir },
            {
              label: t('settings.captureMode'),
              value: captureModeLabel(config.captureMode),
            },
            { label: t('settings.logFile'), value: config.logFile || t('settings.logStdout') },
          ]}
        />
      )}
      <HostReadiness />
      <CaptureAdapters />
      <section className="flex flex-col gap-2" aria-labelledby="trust-certificate-title">
        <h3 id="trust-certificate-title" className="text-sm font-semibold">
          {t('trustCertificate.title')}
        </h3>
        <TrustCertificate />
      </section>
      <RestartTrellis />
    </div>
  );
}
