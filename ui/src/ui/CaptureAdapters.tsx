import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { FormField } from '@mustardseednetworks/ui-shared/FormField';
import { Input } from '@mustardseednetworks/ui-shared/Input';
import { Modal } from '@mustardseednetworks/ui-shared/Modal';
import { Skeleton } from '@mustardseednetworks/ui-shared/Skeleton';
import { StatusPill } from '@mustardseednetworks/ui-shared/StatusPill';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import type { CaptureAdapter } from '@/gen/trellis/daemon/v1/daemon_pb';
import { daemonClient } from '@/lib/client';
import { refusalMessage } from '@/lib/failure';
import { approveCaptureAdapter, stepUp, withdrawCaptureAdapterApproval } from '@/lib/hostAction';

const ADAPTERS_KEY = ['capture-adapters'];

/** What the password dialog confirms: an approval, or withdrawing one. */
type Choice =
  | { action: 'approve'; adapter: CaptureAdapter; mode: string }
  | { action: 'withdraw'; adapter: CaptureAdapter };

/**
 * The Wi-Fi adapter Trellis surveys with, and how it reads it. Every adapter on
 * the host is listed; one Trellis has not been allowed to use is marked, and
 * choosing it asks for the password once, after which the approval is kept and
 * switching back to it asks nothing. Withdrawing an approval asks for the
 * password too. A choice applies at once, without a restart.
 */
export function CaptureAdapters() {
  const { t, i18n } = useTranslation('common');
  const queryClient = useQueryClient();
  const formId = useId();
  const query = useQuery({
    queryKey: ADAPTERS_KEY,
    queryFn: () => daemonClient.listCaptureAdapters({}),
  });
  const [choice, setChoice] = useState<Choice | null>(null);
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<unknown>(null);
  const [switchFailure, setSwitchFailure] = useState<unknown>(null);

  async function applied(adapters: CaptureAdapter[]) {
    queryClient.setQueryData(ADAPTERS_KEY, { adapters });
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['daemon-config'] }),
      queryClient.invalidateQueries({ queryKey: ['capture-capability'] }),
    ]);
  }

  async function switchTo(adapter: CaptureAdapter, mode: string) {
    setSwitchFailure(null);
    setBusy(true);
    try {
      const result = await daemonClient.selectCaptureAdapter({ name: adapter.name, mode });
      await applied(result.adapters);
    } catch (error) {
      setSwitchFailure(error);
    } finally {
      setBusy(false);
    }
  }

  function close() {
    setChoice(null);
    setPassword('');
    setFailure(null);
  }

  async function confirm(event: FormEvent) {
    event.preventDefault();
    if (choice === null) {
      return;
    }
    setFailure(null);
    setBusy(true);
    try {
      const token = await stepUp(password);
      const result =
        choice.action === 'approve'
          ? await approveCaptureAdapter(token, choice.adapter.name, choice.mode)
          : await withdrawCaptureAdapterApproval(token, choice.adapter.name);
      await applied(result.adapters);
      close();
    } catch (error) {
      setPassword('');
      setFailure(error);
    } finally {
      setBusy(false);
    }
  }

  const modeName = (mode: string) => {
    switch (mode) {
      case 'scan':
        return t('captureAdapter.modes.scan');
      case 'monitor':
        return t('captureAdapter.modes.monitor');
      default:
        return mode;
    }
  };
  const adapters = query.data?.adapters;
  const label = choice?.adapter.label ?? '';
  const withdrawing = choice?.action === 'withdraw';
  return (
    <section
      className="flex flex-col gap-2"
      aria-labelledby={`${formId}-title`}
      data-testid="capture-adapters"
    >
      <h3 id={`${formId}-title`} className="heading-4">
        {t('captureAdapter.title')}
      </h3>
      <p className="text-sm text-text-muted">{t('captureAdapter.what')}</p>
      {query.isError ? (
        <ActionFailure
          error={query.error}
          phrase={(message) => t('captureAdapter.listFailed', { error: message })}
          onRetry={() => query.refetch()}
          data-testid="capture-adapters-list-error"
        />
      ) : adapters === undefined ? (
        <Skeleton lines={2} />
      ) : adapters.length === 0 ? (
        <p className="text-sm text-text-muted" data-testid="capture-adapters-none">
          {t('captureAdapter.none')}
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {adapters.map((adapter) => (
            <li
              key={adapter.name}
              className="flex flex-col gap-1 rounded-md border border-hairline p-2"
              data-testid={`capture-adapter-${adapter.name}`}
            >
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm font-medium">{adapter.label}</span>
                {adapter.autoDetected ? (
                  <span className="text-xs text-text-muted">{t('captureAdapter.auto')}</span>
                ) : null}
              </div>
              {adapter.unsupportedReason ? (
                <p className="text-xs text-text-muted">
                  {refusalMessage(
                    adapter.unsupportedReason,
                    { adapter: adapter.label },
                    i18n.language,
                  )}
                </p>
              ) : null}
              <div className="flex flex-wrap items-center gap-2">
                {adapter.modes.map((m) =>
                  m.selected ? (
                    <span
                      key={m.mode}
                      data-testid={`capture-adapter-${adapter.name}-${m.mode}-selected`}
                    >
                      <StatusPill
                        tone="success"
                        label={t('captureAdapter.inUse', {
                          mode: modeName(m.mode),
                        })}
                      />
                    </span>
                  ) : (
                    <Button
                      key={m.mode}
                      type="button"
                      size="sm"
                      disabled={busy}
                      onClick={() =>
                        m.needsApproval
                          ? setChoice({ action: 'approve', adapter, mode: m.mode })
                          : switchTo(adapter, m.mode)
                      }
                      data-testid={`capture-adapter-${adapter.name}-${m.mode}`}
                    >
                      {m.needsApproval
                        ? t('captureAdapter.useNeedsApproval', {
                            mode: modeName(m.mode),
                          })
                        : t('captureAdapter.use', { mode: modeName(m.mode) })}
                    </Button>
                  ),
                )}
                {adapter.modes.some((m) => m.approved) ? (
                  <Button
                    type="button"
                    size="sm"
                    variant="destructive"
                    disabled={busy}
                    onClick={() => setChoice({ action: 'withdraw', adapter })}
                    data-testid={`capture-adapter-${adapter.name}-withdraw`}
                  >
                    {t('captureAdapter.withdraw')}
                  </Button>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      )}
      <ActionFailure error={switchFailure} data-testid="capture-adapter-switch-error" />
      <Modal
        open={choice !== null}
        onClose={close}
        title={
          withdrawing
            ? t('captureAdapter.withdrawTitle', { adapter: label })
            : t('captureAdapter.allowTitle', { adapter: label })
        }
        closeLabel={t('captureAdapter.cancel')}
        busy={busy}
        closeOnBackdrop={!busy}
        closeOnEscape={!busy}
        data-testid="capture-adapter-dialog"
        footer={
          <>
            <Button
              type="button"
              onClick={close}
              disabled={busy}
              data-testid="capture-adapter-cancel"
            >
              {t('captureAdapter.cancel')}
            </Button>
            <Button
              type="submit"
              form={formId}
              variant={withdrawing ? 'destructive' : 'primary'}
              loading={busy}
              disabled={busy || password === ''}
              data-testid="capture-adapter-confirm"
            >
              {withdrawing ? t('captureAdapter.withdrawConfirm') : t('captureAdapter.allow')}
            </Button>
          </>
        }
      >
        <form id={formId} onSubmit={confirm} className="flex flex-col gap-4">
          <p className="text-sm">
            {withdrawing
              ? t('captureAdapter.withdrawWhat', { adapter: label })
              : t('captureAdapter.allowWhat', { adapter: label })}
          </p>
          {choice?.action === 'approve' && choice.mode === 'monitor' ? (
            <Alert tone="warning">{t('captureAdapter.monitorWarning', { adapter: label })}</Alert>
          ) : null}
          <FormField
            label={t('captureAdapter.password')}
            hint={withdrawing ? t('captureAdapter.withdrawHint') : t('captureAdapter.passwordHint')}
          >
            {(control) => (
              <Input
                {...control}
                type="password"
                autoComplete="current-password"
                value={password}
                disabled={busy}
                onChange={(e) => setPassword(e.target.value)}
                data-testid="capture-adapter-password"
              />
            )}
          </FormField>
          <ActionFailure error={failure} data-testid="capture-adapter-error" />
        </form>
      </Modal>
    </section>
  );
}
