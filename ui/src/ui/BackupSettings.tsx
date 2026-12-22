import { Card } from '@mustardseednetworks/ui-shared/Card';
import { Skeleton } from '@mustardseednetworks/ui-shared/Skeleton';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { fetchHealth } from '@/lib/health';

interface HostCommands {
  stop: string;
  backup: string;
  restore: string;
  start: string;
}

/**
 * The macOS app is a program the operator runs, not a service; SIGTERM is how
 * it is asked to finish. The path is spelled out because the installer leaves
 * another `trellisd` already on the PATH in place.
 */
const MACOS: HostCommands = {
  stop: 'pkill -x trellisd',
  backup: '/Applications/Trellis.app/Contents/MacOS/trellisd backup',
  restore: '/Applications/Trellis.app/Contents/MacOS/trellisd restore ARCHIVE',
  start: 'open -a Trellis',
};

const WINDOWS: HostCommands = {
  stop: 'trellisd service stop',
  backup: 'trellisd backup',
  restore: 'trellisd restore ARCHIVE',
  start: 'trellisd service start',
};

const LINUX: HostCommands = {
  stop: 'sudo systemctl stop trellisd',
  backup: 'sudo trellisd backup',
  restore: 'sudo trellisd restore ARCHIVE',
  start: 'sudo systemctl start trellisd',
};

function commandsFor(os: string): HostCommands {
  switch (os) {
    case 'darwin':
      return MACOS;
    case 'windows':
      return WINDOWS;
    default:
      return LINUX;
  }
}

/**
 * Settings > Backup: the commands that back Trellis up and restore it, for the
 * system the daemon runs on rather than the one the browser does. They are
 * commands and not buttons because both need the daemon stopped, and a daemon
 * cannot copy or replace its own files from under itself.
 */
export function BackupSettings() {
  const { t } = useTranslation('common');
  const health = useQuery({
    queryKey: ['health'],
    queryFn: ({ signal }) => fetchHealth(signal),
    retry: false,
  });

  if (health.isPending) {
    return <Skeleton lines={8} />;
  }
  const os = health.data?.platform.os;
  if (os === undefined) {
    return (
      <ActionFailure
        error={health.error}
        phrase={(message) => t('backup.unreadable', { error: message })}
        onRetry={() => health.refetch()}
        data-testid="backup-unreadable"
      />
    );
  }
  const commands = commandsFor(os);

  return (
    <div className="flex flex-col gap-4" data-testid="settings-backup" data-os={os}>
      <p className="text-sm text-text-secondary">{t('backup.contents')}</p>
      {os === 'windows' ? (
        <p className="text-sm text-text-secondary">{t('backup.elevated')}</p>
      ) : null}

      <Card title={t('backup.backUp')} data-testid="backup-create">
        <p className="text-sm text-text-secondary">{t('backup.backUpIntro')}</p>
        <CommandLines lines={[commands.stop, commands.backup, commands.start]} />
        <p className="mt-2 text-sm text-text-secondary">{t('backup.secrets')}</p>
      </Card>

      <Card title={t('backup.restore')} data-testid="backup-restore">
        <p className="text-sm text-text-secondary">{t('backup.restoreIntro')}</p>
        <CommandLines lines={[commands.stop, commands.restore, commands.start]} />
        <p className="mt-2 text-sm text-text-secondary">{t('backup.restoreEffect')}</p>
      </Card>
    </div>
  );
}

function CommandLines({ lines }: { lines: string[] }) {
  return (
    <pre className="mt-2 whitespace-pre-wrap break-words font-mono text-sm text-text-primary">
      {lines.join('\n')}
    </pre>
  );
}
