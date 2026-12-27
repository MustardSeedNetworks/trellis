import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button, ButtonLink } from '@mustardseednetworks/ui-shared/Button';
import { FormField } from '@mustardseednetworks/ui-shared/FormField';
import { Input } from '@mustardseednetworks/ui-shared/Input';
import { Modal } from '@mustardseednetworks/ui-shared/Modal';
import { Select } from '@mustardseednetworks/ui-shared/Select';
import { Skeleton } from '@mustardseednetworks/ui-shared/Skeleton';
import { useLocale } from '@mustardseednetworks/ui-shared/useLocale';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import type { UpdateAttempt, UpdateStatus } from '@/gen/trellis/daemon/v1/daemon_pb';
import { daemonClient } from '@/lib/client';
import {
  requestUpdateInstall,
  requestUpdateRollback,
  setUpdateMode,
  stepUp,
} from '@/lib/hostAction';
import { SettingsFacts } from '@/ui/SettingsFacts';
import { UndoneUpdate } from '@/ui/UndoneUpdate';
import { UpdaterDown } from '@/ui/UpdaterDown';

const STATUS_KEY = ['update-status'];

/** How often the status is read again while a request waits for the trigger. */
export const PENDING_POLL_MS = 5_000;

/** Where macOS downloads a release when the check names no notes page. */
export const RELEASES_URL = 'https://github.com/MustardSeedNetworks/trellis/releases/latest';

const MODES = ['off', 'check', 'automatic'] as const;
type Mode = (typeof MODES)[number];

function isMode(value: string): value is Mode {
  return MODES.some((mode) => mode === value);
}

/** An RFC 3339 time in `locale`; empty stays empty. */
export function localTime(iso: string, locale: string): string {
  return iso === '' ? '' : new Date(iso).toLocaleString(locale);
}

const loadStatus = async () => (await daemonClient.getUpdateStatus({})).status;

/** The status after a refusal, which may say why. The page shows the refusal without it. */
const currentStatus = () =>
  loadStatus().catch((error: unknown) => {
    console.warn('no update status after a refusal', error);
    return undefined;
  });

/** A host action waiting for the operator's password. */
type Pending =
  | { kind: 'mode'; mode: Mode }
  | { kind: 'install' }
  | { kind: 'rollback'; version: string };

/**
 * Settings > Updates: whether Trellis looks for new releases, what it found
 * and its release notes, and the administrator's Install and Roll back.
 * Changing the mode, installing and rolling back change what runs on this
 * computer, so each asks for the password again. On macOS Trellis does not
 * update itself; a newer release is downloaded instead.
 */
export function UpdateSettings() {
  const { t } = useTranslation('common');
  const locale = useLocale();
  const queryClient = useQueryClient();
  const formId = useId();
  const query = useQuery({
    queryKey: STATUS_KEY,
    queryFn: loadStatus,
    refetchInterval: (q) => (q.state.data?.pendingAction ? PENDING_POLL_MS : false),
  });
  const [pending, setPending] = useState<Pending | null>(null);
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<unknown>(null);
  const [checking, setChecking] = useState(false);
  const [checkFailure, setCheckFailure] = useState<unknown>(null);

  function show(status: UpdateStatus | undefined) {
    queryClient.setQueryData(STATUS_KEY, status);
  }

  function close() {
    setPending(null);
    setPassword('');
    setFailure(null);
  }

  async function checkNow() {
    setCheckFailure(null);
    setChecking(true);
    try {
      show((await daemonClient.checkForUpdates({})).status);
    } catch (error) {
      setCheckFailure(error);
    } finally {
      setChecking(false);
    }
  }

  async function confirm(event: FormEvent) {
    event.preventDefault();
    if (pending === null) {
      return;
    }
    setFailure(null);
    setBusy(true);
    try {
      const token = await stepUp(password);
      const result =
        pending.kind === 'mode'
          ? await setUpdateMode(token, pending.mode)
          : pending.kind === 'install'
            ? await requestUpdateInstall(token)
            : await requestUpdateRollback(token, pending.version);
      show(result.status);
      close();
    } catch (error) {
      setPassword('');
      const now = pending.kind === 'mode' ? undefined : await currentStatus();
      if (now?.updater) {
        // The notice on the page says the same, in the user's language, and what helps.
        show(now);
        close();
      } else {
        setFailure(error);
      }
    } finally {
      setBusy(false);
    }
  }

  const status = query.data;
  const modeLabel = (mode: Mode) => {
    switch (mode) {
      case 'off':
        return t('updates.modes.off');
      case 'check':
        return t('updates.modes.check');
      case 'automatic':
        return t('updates.modes.automatic');
    }
  };
  const dialogTitle =
    pending?.kind === 'mode'
      ? t('updates.confirmMode', { mode: modeLabel(pending.mode) })
      : pending?.kind === 'rollback'
        ? t('updates.confirmRollback', { version: pending.version })
        : t('updates.confirmInstall', {
            version: status?.availability?.latestVersion ?? '',
          });

  return (
    <div className="flex flex-col gap-4" data-testid="settings-updates">
      <p className="text-sm text-text-muted">{t('updates.hint')}</p>
      {query.isError ? (
        <ActionFailure
          error={query.error}
          phrase={(message) => t('updates.statusFailed', { error: message })}
          onRetry={() => query.refetch()}
          data-testid="updates-status-error"
        />
      ) : status === undefined ? (
        <Skeleton lines={4} />
      ) : (
        <>
          <FormField label={t('updates.mode')} hint={t('updates.modeHint')}>
            {(control) => (
              <Select
                {...control}
                value={status.mode}
                placeholder={t('updates.modeUnset')}
                disabled={busy}
                onValueChange={(value) => {
                  if (isMode(value) && value !== status.mode) {
                    setPending({ kind: 'mode', mode: value });
                  }
                }}
                options={MODES.filter(
                  // macOS does not install in place, so it cannot install
                  // automatically either.
                  (mode) => mode !== 'automatic' || status.installSupported || status.mode === mode,
                ).map((mode) => ({
                  value: mode,
                  label: modeLabel(mode),
                }))}
                data-testid="updates-mode"
              />
            )}
          </FormField>
          <SettingsFacts
            facts={[
              { label: t('updates.running'), value: status.runningVersion },
              {
                label: t('updates.latest'),
                value: status.availability?.latestVersion ?? '',
              },
              {
                label: t('updates.checkedAt'),
                value: localTime(status.availability?.checkedAt ?? '', locale),
              },
              { label: t('updates.source'), value: status.source },
            ]}
          />
          {status.availability?.error ? (
            <Alert tone="warning" data-testid="updates-check-error">
              {t('updates.checkFailed', { error: status.availability.error })}
            </Alert>
          ) : null}
          <div>
            <Button
              type="button"
              onClick={checkNow}
              loading={checking}
              disabled={checking || status.mode === '' || status.mode === 'off'}
              data-testid="updates-check"
            >
              {t('updates.checkNow')}
            </Button>
          </div>
          <ActionFailure error={checkFailure} data-testid="updates-check-failure" />
          {status.updater && (status.rollback || status.availability?.available) ? (
            <UpdaterDown down={status.updater} />
          ) : null}
          {status.undone ? (
            <UndoneUpdate undone={status.undone} mode={isMode(status.mode) ? status.mode : 'off'} />
          ) : null}
          <Availability
            status={status}
            onInstall={() => setPending({ kind: 'install' })}
            busy={busy}
          />
          <Progress status={status} />
          {status.rollback ? (
            <section className="flex flex-col gap-2" data-testid="updates-rollback">
              <h3 className="heading-4">{t('updates.rollbackTitle')}</h3>
              <p className="text-sm text-text-muted">
                {t('updates.rollbackWhat', {
                  version: status.rollback.version,
                  at: localTime(status.rollback.at, locale),
                })}
              </p>
              <div>
                <Button
                  type="button"
                  variant="destructive"
                  onClick={() =>
                    setPending({ kind: 'rollback', version: status.rollback?.version ?? '' })
                  }
                  disabled={busy || status.pendingAction !== '' || status.runActive}
                  data-testid="updates-rollback-open"
                >
                  {t('updates.rollback', { version: status.rollback.version })}
                </Button>
              </div>
              {status.runActive ? (
                <p className="text-sm text-text-muted" data-testid="updates-rollback-walk">
                  {t('updates.rollbackDuringWalk')}
                </p>
              ) : null}
            </section>
          ) : null}
        </>
      )}
      <Modal
        open={pending !== null}
        onClose={close}
        title={dialogTitle}
        closeLabel={t('updates.cancel')}
        busy={busy}
        closeOnBackdrop={!busy}
        closeOnEscape={!busy}
        data-testid="updates-dialog"
        footer={
          <>
            <Button type="button" onClick={close} disabled={busy} data-testid="updates-cancel">
              {t('updates.cancel')}
            </Button>
            <Button
              type="submit"
              form={formId}
              variant={pending?.kind === 'rollback' ? 'destructive' : 'primary'}
              loading={busy}
              disabled={busy || password === ''}
              data-testid="updates-confirm"
            >
              {t('updates.confirm')}
            </Button>
          </>
        }
      >
        <form id={formId} onSubmit={confirm} className="flex flex-col gap-4">
          {pending?.kind === 'rollback' ? (
            <Alert tone="warning">{t('updates.rollbackWarning')}</Alert>
          ) : pending?.kind === 'install' ? (
            <p className="text-sm text-text-muted">{t('updates.installWhat')}</p>
          ) : null}
          <FormField label={t('updates.password')} hint={t('updates.passwordHint')}>
            {(control) => (
              <Input
                {...control}
                type="password"
                autoComplete="current-password"
                value={password}
                disabled={busy}
                onChange={(e) => setPassword(e.target.value)}
                data-testid="updates-password"
              />
            )}
          </FormField>
          <ActionFailure error={failure} data-testid="updates-error" />
        </form>
      </Modal>
    </div>
  );
}

/** The newer release, its notes, and how to get it on this platform. */
function Availability({
  status,
  onInstall,
  busy,
}: {
  status: UpdateStatus;
  onInstall: () => void;
  busy: boolean;
}) {
  const { t } = useTranslation('common');
  const availability = status.availability;
  if (availability === undefined) {
    return null;
  }
  if (!availability.available) {
    return availability.latestVersion !== '' ? (
      <p className="text-sm text-text-muted" data-testid="updates-current">
        {t('updates.upToDate')}
      </p>
    ) : null;
  }
  return (
    <section className="flex flex-col gap-2" data-testid="updates-available">
      <h3 className="heading-4">
        {t('updates.available', { version: availability.latestVersion })}
      </h3>
      <div className="flex flex-wrap items-center gap-2">
        {status.installSupported ? (
          <Button
            type="button"
            variant="primary"
            onClick={onInstall}
            disabled={busy || status.pendingAction !== ''}
            data-testid="updates-install"
          >
            {t('updates.install', { version: availability.latestVersion })}
          </Button>
        ) : (
          <ButtonLink
            variant="primary"
            href={availability.notesUrl || RELEASES_URL}
            target="_blank"
            rel="noreferrer"
            data-testid="updates-download"
          >
            {t('updates.download')}
          </ButtonLink>
        )}
        {availability.notesUrl ? (
          <ButtonLink
            variant="ghost"
            href={availability.notesUrl}
            target="_blank"
            rel="noreferrer"
            data-testid="updates-notes-link"
          >
            {t('updates.notes')}
          </ButtonLink>
        ) : null}
      </div>
      {status.installSupported ? null : (
        <p className="text-sm text-text-muted">{t('updates.macosDownload')}</p>
      )}
      {availability.changelogError ? (
        <p className="text-sm text-text-muted" data-testid="updates-changelog-error">
          {t('updates.changelogFailed', { error: availability.changelogError })}
        </p>
      ) : null}
      {availability.changelog.length > 0 ? (
        <ul className="flex flex-col gap-3" data-testid="updates-changelog">
          {availability.changelog.map((notes) => (
            <li key={notes.version} className="flex flex-col gap-1">
              <span className="text-sm font-medium">
                {t('updates.notesFor', { version: notes.version })}
              </span>
              {/* Release notes are the source's unsigned text: shown as text. */}
              <p className="whitespace-pre-wrap break-words text-sm text-text-secondary">
                {notes.body}
              </p>
              {notes.truncated ? (
                <span className="text-xs text-text-muted">{t('updates.truncated')}</span>
              ) : null}
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  );
}

// The undone notice says the same and more, so the attempt that led to it, or
// that passed the release over since, is not repeated below it. Another copy that
// had the data is news that the notice does not have.
function toldByUndone({ lastAttempt, undone }: UpdateStatus): boolean {
  return (
    lastAttempt !== undefined &&
    lastAttempt.cause !== 'in_use' &&
    (lastAttempt.outcome === 'held' || lastAttempt.cause !== '') &&
    lastAttempt.toVersion === undone?.version
  );
}

/** A request waiting for the update trigger, and how the last attempt ended. */
function Progress({ status }: { status: UpdateStatus }) {
  const { t } = useTranslation('common');
  const locale = useLocale();
  const attempt = status.lastAttempt;
  const outcome = (outcome: string, from: string, to: string) => {
    switch (outcome) {
      case 'installed':
        return t('updates.outcomes.installed', { from, to });
      case 'up_to_date':
        return t('updates.outcomes.upToDate');
      case 'rolled_back':
        return t('updates.outcomes.rolledBack', { from, to });
      case 'reverted':
        return t('updates.outcomes.reverted', { to });
      case 'rollback_refused':
        return t('updates.outcomes.rollbackRefused');
      case 'run_active':
        return t('updates.outcomes.runActive');
      case 'held':
        return t('updates.outcomes.held');
      case 'unsettled':
        return t('updates.outcomes.unsettled', { to });
      default:
        return t('updates.outcomes.failed');
    }
  };
  const attemptReason = (last: UpdateAttempt) => {
    if (last.cause !== 'in_use') return last.error ? ` ${last.error}` : '';
    return last.process
      ? ` ${t('updates.outcomes.inUseProcess', { process: String(last.process) })}`
      : ` ${t('updates.outcomes.inUse')}`;
  };
  return (
    <>
      {status.pendingAction !== '' ? (
        <Alert tone="info" data-testid="updates-pending">
          {status.pendingAction === 'rollback'
            ? t('updates.pendingRollback')
            : t('updates.pendingInstall')}
          {status.runActive && status.pendingAction === 'install'
            ? ` ${t('updates.waitingForWalk')}`
            : ''}
        </Alert>
      ) : null}
      {attempt?.cutShort ? (
        <Alert tone="error" title={t('updates.cutShort')} data-testid="updates-cut-short">
          <p>{t('updates.cutShortDetail', { to: attempt.toVersion })}</p>
        </Alert>
      ) : null}
      {attempt?.waiting ? (
        <p className="text-sm text-text-muted" data-testid="updates-waiting">
          {t('updates.waiting', { to: attempt.toVersion })}
        </p>
      ) : null}
      {attempt && !toldByUndone(status) ? (
        <p className="text-sm text-text-muted" data-testid="updates-last-attempt">
          {t('updates.lastAttempt', {
            at: localTime(attempt.at, locale),
            outcome: outcome(attempt.outcome, attempt.fromVersion, attempt.toVersion),
          })}
          {attemptReason(attempt)}
        </p>
      ) : null}
    </>
  );
}
