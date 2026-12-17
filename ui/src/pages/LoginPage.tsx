import type { RecoveryStatus } from '@mustardseednetworks/auth-ui/firstrun';
import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { FormField } from '@mustardseednetworks/ui-shared/FormField';
import { Input } from '@mustardseednetworks/ui-shared/Input';
import { type FormEvent, useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { fetchRecoveryStatus, login, recover } from '@/lib/auth';
import { failureOf } from '@/lib/failure';
import { TrustCertificate } from '@/ui/TrustCertificate';
import { AuthCard, HostCommand } from './AuthCard';
import { useLocalFailure, useSignInFailure } from './authFailure';

/**
 * The sign-in form a claimed daemon shows instead of the shell, with the
 * recovery form behind a link for an operator who has lost the password.
 */
export function LoginPage({
  onAuthenticated,
  sessionExpired = false,
}: {
  onAuthenticated: (username: string) => void;
  /** The daemon refused to renew a session that was live: say so before asking again. */
  sessionExpired?: boolean;
}) {
  const [recovering, setRecovering] = useState(false);
  const [recovered, setRecovered] = useState(false);

  if (recovering) {
    return (
      <RecoveryForm
        onCancel={() => setRecovering(false)}
        onRecovered={() => {
          setRecovered(true);
          setRecovering(false);
        }}
      />
    );
  }
  return (
    <SignInForm
      onAuthenticated={onAuthenticated}
      sessionExpired={sessionExpired}
      recovered={recovered}
      onForgot={() => setRecovering(true)}
    />
  );
}

function SignInForm({
  onAuthenticated,
  sessionExpired,
  recovered,
  onForgot,
}: {
  onAuthenticated: (username: string) => void;
  sessionExpired: boolean;
  recovered: boolean;
  onForgot: () => void;
}) {
  const { t } = useTranslation('pages');
  const localFailure = useLocalFailure();
  const signInFailure = useSignInFailure();
  const errorId = useId();

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [failure, setFailure] = useState<unknown>(null);
  const [submitting, setSubmitting] = useState(false);
  // Only the two failures about what was typed mark the fields invalid: an
  // empty field and a refused pair. A daemon that is down or rate-limiting has
  // nothing wrong with the input.
  const code = failureOf(failure)?.code;
  const invalid = code === 'invalid_input' || code === 'unauthenticated';

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    if (!username || !password) {
      setFailure(localFailure('empty'));
      return;
    }
    setSubmitting(true);
    setFailure(null);
    try {
      onAuthenticated((await login(username, password)) || username);
    } catch (error) {
      setFailure(signInFailure(error));
      // The password field is cleared on failure; the username is kept, since
      // retyping the half that was probably right is friction, not security.
      setPassword('');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthCard
      testId="login-form"
      title={t('login.title')}
      subtitle={t('login.subtitle')}
      onSubmit={handleSubmit}
    >
      <div className="mt-4 flex flex-col gap-4">
        <FormField label={t('login.username')}>
          {(control) => (
            <Input
              {...control}
              data-testid="login-username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="username"
              aria-invalid={invalid}
              aria-describedby={failure ? errorId : undefined}
            />
          )}
        </FormField>

        <FormField label={t('login.password')}>
          {(control) => (
            <Input
              {...control}
              data-testid="login-password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
              aria-invalid={invalid}
              aria-describedby={failure ? errorId : undefined}
            />
          )}
        </FormField>
      </div>

      {recovered && !failure ? (
        <div className="mt-4" data-testid="login-recovered">
          <Alert tone="success">{t('recovery.done')}</Alert>
        </div>
      ) : null}

      {sessionExpired && !recovered && !failure ? (
        <div className="mt-4" data-testid="login-session-expired">
          <Alert tone="warning">{t('login.sessionExpired')}</Alert>
        </div>
      ) : null}

      {failure ? (
        <div id={errorId} className="mt-4" data-testid="login-error">
          <ActionFailure error={failure} />
        </div>
      ) : null}

      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        data-testid="login-submit"
        className="mt-6 w-full"
      >
        {submitting ? t('login.submitting') : t('login.submit')}
      </Button>
      <Button
        type="button"
        variant="ghost"
        data-testid="login-forgot"
        className="mt-2 w-full"
        onClick={onForgot}
      >
        {t('login.forgot')}
      </Button>
      <details className="mt-4 text-xs text-text-muted" data-testid="sign-in-trust-certificate">
        <summary className="cursor-pointer">{t('login.trustCertificate')}</summary>
        <div className="mt-2">
          <TrustCertificate />
        </div>
      </details>
    </AuthCard>
  );
}

/** How often the open recovery form asks the daemon to look for the trigger. */
export const RECOVERY_POLL_MS = 2_000;

/**
 * Recovery needs the host: the operator creates a trigger file, the daemon
 * answers with a one-time token in a private file, and the token plus a new
 * password resets the account. It also clears every second factor and ends
 * every session.
 *
 * The daemon notices the trigger when the recovery status is asked for, so
 * the open form asks at once and every couple of seconds after; that is what
 * makes "within a few seconds" true, and what brings the token's step and
 * expiry onto the form.
 */
function RecoveryForm({
  onCancel,
  onRecovered,
}: {
  onCancel: () => void;
  onRecovered: () => void;
}) {
  const { t } = useTranslation('pages');
  const localFailure = useLocalFailure();
  const errorId = useId();

  const [token, setToken] = useState('');
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [failure, setFailure] = useState<unknown>(null);
  const [submitting, setSubmitting] = useState(false);

  // The asking is what makes the daemon notice the trigger file, so a daemon
  // that stops answering is shown here: the token will not appear until it does.
  const [pollFailure, setPollFailure] = useState<unknown>(null);
  const [status, setStatus] = useState<RecoveryStatus | null>(null);
  useEffect(() => {
    let live = true;
    const poll = () => {
      fetchRecoveryStatus().then(
        (next) => {
          if (!live) return;
          setStatus(next);
          setPollFailure(null);
        },
        (error: unknown) => {
          if (live) setPollFailure(error);
        },
      );
    };
    poll();
    const timer = setInterval(poll, RECOVERY_POLL_MS);
    return () => {
      live = false;
      clearInterval(timer);
    };
  }, []);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    if (!token || !password) {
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
      await recover({ token, password });
      onRecovered();
    } catch (error) {
      setFailure(error);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <AuthCard
      testId="recovery-form"
      title={t('recovery.title')}
      subtitle={
        <>
          <p>{t('recovery.stepTrigger')}</p>
          <HostCommand step={status?.triggerStep ?? null} testId="recovery-trigger-command" />
          <p className="mt-2">{t('recovery.stepToken')}</p>
          <HostCommand step={status?.tokenStep ?? null} testId="recovery-token-command" />
          {status?.expiresAt ? (
            <p className="mt-2" data-testid="recovery-token-expires">
              {t('recovery.expires', { time: new Date(status.expiresAt).toLocaleTimeString() })}
            </p>
          ) : null}
          <p className="mt-2">{t('recovery.clearsFactors')}</p>
        </>
      }
      onSubmit={handleSubmit}
    >
      <div className="mt-4 flex flex-col gap-4">
        <FormField label={t('recovery.token')}>
          {(control) => (
            <Input
              {...control}
              data-testid="recovery-token"
              value={token}
              onChange={(e) => setToken(e.target.value)}
              autoComplete="one-time-code"
              aria-describedby={failure ? errorId : undefined}
            />
          )}
        </FormField>
        <FormField label={t('auth.newPassword')} hint={t('auth.passwordHint')}>
          {(control) => (
            <Input
              {...control}
              data-testid="recovery-password"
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
              data-testid="recovery-confirm"
              type="password"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              autoComplete="new-password"
            />
          )}
        </FormField>
      </div>

      {failure ? (
        <div id={errorId} className="mt-4" data-testid="recovery-error">
          <ActionFailure error={failure} />
        </div>
      ) : pollFailure ? (
        <div className="mt-4" data-testid="recovery-poll-error">
          <ActionFailure error={pollFailure} />
        </div>
      ) : null}

      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        data-testid="recovery-submit"
        className="mt-6 w-full"
      >
        {t('recovery.submit')}
      </Button>
      <Button
        type="button"
        variant="ghost"
        data-testid="recovery-cancel"
        className="mt-2 w-full"
        onClick={onCancel}
      >
        {t('recovery.cancel')}
      </Button>
    </AuthCard>
  );
}
