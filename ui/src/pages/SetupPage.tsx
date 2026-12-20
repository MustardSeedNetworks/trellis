import {
  isUpdatesChoice,
  type SetupStatus,
  type UpdatesChoice,
} from '@mustardseednetworks/auth-ui/firstrun';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { FormField } from '@mustardseednetworks/ui-shared/FormField';
import { Input } from '@mustardseednetworks/ui-shared/Input';
import { RadioGroup } from '@mustardseednetworks/ui-shared/RadioGroup';
import { type FormEvent, useCallback, useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { fetchSetupStatus, setup } from '@/lib/auth';
import { failureOf } from '@/lib/failure';
import { AuthCard, HostCommand } from './AuthCard';
import { useLocalFailure } from './authFailure';

/**
 * First run. An unclaimed daemon wrote a one-time setup code to a private file
 * on its host and logged where; this form reads the setup status for the
 * command that prints it and when it expires, takes the code and the
 * operator's chosen name and password and whether Trellis looks for updates,
 * and signs the browser in. Reading the
 * file is the proof that whoever claims the daemon controls its host.
 */
export function SetupPage({ onAuthenticated }: { onAuthenticated: (username: string) => void }) {
  const { t } = useTranslation('pages');
  const localFailure = useLocalFailure();
  const errorId = useId();

  const [code, setCode] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  // Unset until the status names the default, so the choice is never sent
  // for the operator without being shown.
  const [updates, setUpdates] = useState<UpdatesChoice | ''>('');
  const [failure, setFailure] = useState<unknown>(null);
  const [submitting, setSubmitting] = useState(false);
  const [status, setStatus] = useState<SetupStatus | null>(null);
  const [statusFailure, setStatusFailure] = useState<unknown>(null);

  const loadStatus = useCallback(() => {
    fetchSetupStatus().then(
      (next) => {
        setStatus(next);
        setStatusFailure(null);
        // The suggested name fills an untouched field; a typed one is kept.
        setUsername((typed) => typed || (next.defaultUsername ?? ''));
        setUpdates((chosen) => chosen || (next.defaultUpdates ?? ''));
      },
      (error: unknown) => setStatusFailure(error),
    );
  }, []);
  useEffect(loadStatus, [loadStatus]);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    if (!code || !username || !password || !updates) {
      setFailure(localFailure('empty'));
      return;
    }
    if (password !== confirm) {
      setFailure(localFailure('mismatch'));
      return;
    }
    setSubmitting(true);
    setFailure(null);
    try {
      onAuthenticated((await setup({ code, username, password, updates })) || username);
    } catch (error) {
      setFailure(error);
      // An expired code was replaced in the same file; the old one is useless,
      // and the new one has its own expiry.
      const refused = failureOf(error);
      if (refused?.code === 'precondition' && refused.field === 'code') {
        setCode('');
        loadStatus();
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthCard
      testId="setup-form"
      title={t('setup.title')}
      subtitle={
        <>
          <p>{t('setup.subtitle')}</p>
          <HostCommand step={status?.setupCodeStep ?? null} testId="setup-code-command" />
          {status?.expiresAt ? (
            <p className="mt-2" data-testid="setup-code-expires">
              {t('setup.expires', { time: new Date(status.expiresAt).toLocaleTimeString() })}
            </p>
          ) : null}
          {statusFailure ? (
            <div className="mt-2" data-testid="setup-status-error">
              <ActionFailure error={statusFailure} />
            </div>
          ) : null}
        </>
      }
      onSubmit={handleSubmit}
    >
      <div className="mt-4 flex flex-col gap-4">
        <FormField label={t('setup.code')}>
          {(control) => (
            <Input
              {...control}
              data-testid="setup-code"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              autoComplete="one-time-code"
              aria-describedby={failure ? errorId : undefined}
            />
          )}
        </FormField>
        <FormField label={t('login.username')}>
          {(control) => (
            <Input
              {...control}
              data-testid="setup-username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="username"
            />
          )}
        </FormField>
        <FormField label={t('login.password')} hint={t('auth.passwordHint')}>
          {(control) => (
            <Input
              {...control}
              data-testid="setup-password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="new-password"
            />
          )}
        </FormField>
        <FormField label={t('auth.confirmPassword')}>
          {(control) => (
            <Input
              {...control}
              data-testid="setup-confirm"
              type="password"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              autoComplete="new-password"
            />
          )}
        </FormField>
        <RadioGroup
          label={t('setup.updates')}
          hint={t('setup.updatesHint')}
          name="updates"
          data-testid="setup-updates"
          value={updates}
          onValueChange={(value) => {
            if (isUpdatesChoice(value)) setUpdates(value);
          }}
          options={[
            {
              value: 'on',
              label: t('setup.updatesOn'),
              description: t('setup.updatesOnHint'),
              'data-testid': 'setup-updates-on',
            },
            {
              value: 'off',
              label: t('setup.updatesOff'),
              description: t('setup.updatesOffHint'),
              'data-testid': 'setup-updates-off',
            },
          ]}
        />
      </div>

      {failure ? (
        <div id={errorId} className="mt-4" data-testid="setup-error">
          <ActionFailure error={failure} />
        </div>
      ) : null}

      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        data-testid="setup-submit"
        className="mt-6 w-full"
      >
        {submitting ? t('setup.submitting') : t('setup.submit')}
      </Button>
    </AuthCard>
  );
}
