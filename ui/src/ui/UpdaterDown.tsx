import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { CopyButton } from '@mustardseednetworks/ui-shared/CopyButton';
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
  return (
    <Alert tone="error" title={t('updates.updater.title')} data-testid="updates-updater-down">
      <div className="flex flex-col gap-2">
        <p>{text()}</p>
        {log ? (
          <>
            <p>{t('updates.updater.log')}</p>
            <HostCommand command={log} shell={shell} testId="updates-updater-log" />
          </>
        ) : null}
        {fix ? (
          <>
            {log ? <p>{t('updates.updater.again')}</p> : null}
            <HostCommand command={fix} shell={shell} testId="updates-updater-fix" />
          </>
        ) : null}
        <p>{t('updates.updater.retry')}</p>
      </div>
    </Alert>
  );
}

/** One command to run on the Trellis host, and where to run it. */
function HostCommand({
  command,
  shell,
  testId,
}: {
  command: string;
  shell: string;
  testId: string;
}) {
  const { t } = useTranslation('common');
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <p className="text-xs text-text-muted">
        {shell === 'powershell-admin'
          ? t('updates.updater.powershell')
          : t('updates.updater.terminal')}
      </p>
      <div className="flex min-w-0 items-center gap-2 rounded border border-surface-border bg-surface-raised px-3 py-2">
        <code data-testid={testId} className="min-w-0 flex-1 select-all wrap-anywhere text-xs">
          {command}
        </code>
        <CopyButton
          text={command}
          labels={{
            copy: t('actionError.copy'),
            copied: t('actionError.copied'),
            failed: t('actionError.copyFailed'),
          }}
          data-testid={`${testId}-copy`}
        />
      </div>
    </div>
  );
}
