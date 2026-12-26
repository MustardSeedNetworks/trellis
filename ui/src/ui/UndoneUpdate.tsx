import {
  type UndoneUpdateCause,
  type UndoneUpdateMode,
  UndoneUpdateNotice,
} from '@mustardseednetworks/ui-shared/UndoneUpdateNotice';
import { useLocale } from '@mustardseednetworks/ui-shared/useLocale';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import type { UndoneUpdate as Undone } from '@/gen/trellis/daemon/v1/daemon_pb';
import { daemonClient } from '@/lib/client';
import { formatRoom } from '@/lib/format';

const loadLog = async () => (await daemonClient.getUndoneUpdateLog({})).lines;

/**
 * The newer release whose update failed here and was undone: why, when
 * automatic updates try it again, and the last lines it logged.
 */
export function UndoneUpdate({ undone, mode }: { undone: Undone; mode: UndoneUpdateMode }) {
  const { t } = useTranslation('common');
  const locale = useLocale();
  const { version } = undone;
  const local = (iso: string) => (iso === '' ? '' : new Date(iso).toLocaleString(locale));
  const causes: Record<UndoneUpdateCause, string> = {
    start_limit: t('updates.undone.cause.start_limit', { version }),
    start_silent: t('updates.undone.cause.start_silent', { version }),
    cut_short: t('updates.undone.cause.cut_short', { version }),
    no_room: t('updates.undone.cause.no_room', { version }),
    failed: t('updates.undone.cause.failed', { version }),
  };
  return (
    <UndoneUpdateNotice
      undone={undone}
      mode={mode}
      labels={{
        title: t('updates.undone.title', { version, time: local(undone.at) }),
        causes,
        waitsForNewer: t('updates.undone.waitsForNewer', { version }),
        waitsForRoom: t('updates.undone.waitsForRoom', {
          version,
          size: formatRoom(Number(undone.room), locale),
        }),
        waitsUntil: t('updates.undone.waitsUntil', { version, until: local(undone.until) }),
        triedAgain: t('updates.undone.triedAgain', { version }),
        onRequestOnly: t('updates.undone.onRequestOnly', { version }),
        log: t('updates.undone.log', { version }),
      }}
      loadLog={loadLog}
      renderLogError={(error) => (
        <ActionFailure
          error={error}
          phrase={(message) => t('updates.undone.logFailed', { reason: message })}
          data-testid="undone-update-log-error"
        />
      )}
    />
  );
}
