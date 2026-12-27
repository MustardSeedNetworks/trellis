import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { HostCommand } from '@mustardseednetworks/ui-shared/HostCommand';
import { useTranslation } from 'react-i18next';
import type { UpdaterDown as Down } from '@/gen/trellis/daemon/v1/daemon_pb';

/**
 * Why the updater on this host would not take an install or a rollback, and what
 * helps: the package again, the command that switches it on, or its log and the
 * command that starts it again.
 */
export function UpdaterDown({ down }: { down: Down }) {
  const { t } = useTranslation('common');
  const { state, name, fix, log, shell } = down;
  const text = () => {
    switch (state) {
      case 'missing':
        return t('updates.updater.missing', { name });
      case 'off':
        return t('updates.updater.off', { name });
      default:
        return t('updates.updater.failed', { name });
    }
  };
  const host = {
    where:
      shell === 'powershell-admin'
        ? t('updates.updater.powershell')
        : t('updates.updater.terminal'),
    labels: {
      copy: t('actionError.copy'),
      copied: t('actionError.copied'),
      failed: t('actionError.copyFailed'),
    },
  };
  return (
    <Alert tone="error" title={t('updates.updater.title')} data-testid="updates-updater-down">
      <div className="flex flex-col gap-2">
        <p>{text()}</p>
        {log ? (
          <>
            <p>{t('updates.updater.log')}</p>
            <HostCommand command={log} {...host} data-testid="updates-updater-log" />
          </>
        ) : null}
        {fix ? (
          <>
            {log ? <p>{t('updates.updater.again')}</p> : null}
            <HostCommand command={fix} {...host} data-testid="updates-updater-fix" />
          </>
        ) : null}
        <p>{t('updates.updater.retry')}</p>
      </div>
    </Alert>
  );
}
