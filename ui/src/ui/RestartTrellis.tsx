import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { FormField } from '@mustardseednetworks/ui-shared/FormField';
import { Input } from '@mustardseednetworks/ui-shared/Input';
import { Modal } from '@mustardseednetworks/ui-shared/Modal';
import { type FormEvent, useEffect, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { restartTrellis, stepUp } from '@/lib/hostAction';

/** How long the page waits for the restarted daemon before saying so. */
export const RESTART_WAIT_MS = 90_000;

type Phase = 'closed' | 'confirm' | 'restarting';

/**
 * Restart Trellis from Settings: the daemon shuts down gracefully and starts
 * again in place, so the service manager sees no failure. It changes the host,
 * so it asks for the password again (a step-up), and it warns first that
 * every session ends, a walk in progress included. Once the restarted daemon
 * answers, the page reloads onto the sign-in form.
 */
export function RestartTrellis({
  onRestarted = () => window.location.reload(),
}: {
  onRestarted?: () => void;
}) {
  const { t } = useTranslation('common');
  const formId = useId();
  const [phase, setPhase] = useState<Phase>('closed');
  const [password, setPassword] = useState('');
  const [failure, setFailure] = useState<unknown>(null);
  const abort = useRef<AbortController | null>(null);

  useEffect(() => () => abort.current?.abort(), []);

  function close() {
    setPhase('closed');
    setPassword('');
    setFailure(null);
  }

  async function confirm(event: FormEvent) {
    event.preventDefault();
    setFailure(null);
    let token: string;
    try {
      token = await stepUp(password);
    } catch (error) {
      setPassword('');
      setFailure(error);
      return;
    }
    setPhase('restarting');
    const controller = new AbortController();
    abort.current = controller;
    const timer = setTimeout(
      () => controller.abort(new Error(t('restart.timedOut'))),
      RESTART_WAIT_MS,
    );
    try {
      await restartTrellis(token, controller.signal);
      onRestarted();
    } catch (error) {
      setPhase('confirm');
      setPassword('');
      setFailure(error);
    } finally {
      clearTimeout(timer);
    }
  }

  const restarting = phase === 'restarting';
  return (
    <section
      className="flex flex-col gap-2"
      aria-labelledby={`${formId}-title`}
      data-testid="restart-trellis"
    >
      <h3 id={`${formId}-title`} className="text-sm font-semibold">
        {t('restart.title')}
      </h3>
      <p className="text-sm text-text-muted">{t('restart.what')}</p>
      <div>
        <Button
          type="button"
          size="sm"
          onClick={() => setPhase('confirm')}
          data-testid="restart-trellis-open"
        >
          {t('restart.open')}
        </Button>
      </div>
      <Modal
        open={phase !== 'closed'}
        onClose={close}
        title={t('restart.title')}
        closeLabel={t('restart.cancel')}
        busy={restarting}
        closeOnBackdrop={!restarting}
        closeOnEscape={!restarting}
        data-testid="restart-trellis-dialog"
        footer={
          <>
            <Button
              type="button"
              onClick={close}
              disabled={restarting}
              data-testid="restart-trellis-cancel"
            >
              {t('restart.cancel')}
            </Button>
            <Button
              type="submit"
              form={formId}
              variant="destructive"
              loading={restarting}
              disabled={restarting || password === ''}
              data-testid="restart-trellis-confirm"
            >
              {restarting ? t('restart.restarting') : t('restart.confirm')}
            </Button>
          </>
        }
      >
        <form id={formId} onSubmit={confirm} className="flex flex-col gap-4">
          <Alert tone="warning">{t('restart.warning')}</Alert>
          <FormField label={t('restart.password')} hint={t('restart.passwordHint')}>
            {(control) => (
              <Input
                {...control}
                type="password"
                autoComplete="current-password"
                value={password}
                disabled={restarting}
                onChange={(e) => setPassword(e.target.value)}
                data-testid="restart-trellis-password"
              />
            )}
          </FormField>
          {restarting ? (
            <p
              className="text-sm text-text-muted"
              role="status"
              data-testid="restart-trellis-waiting"
            >
              {t('restart.waiting')}
            </p>
          ) : null}
          <ActionFailure error={failure} data-testid="restart-trellis-error" />
        </form>
      </Modal>
    </section>
  );
}
