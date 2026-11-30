import type { ReactNode } from 'react';
import { createContext, use, useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import {
  DaemonUnreachableError,
  fetchSession,
  logout,
  onSessionLost,
  type Session,
} from '@/lib/auth';
import { LoginPage } from '@/pages/LoginPage';
import { SetupPage } from '@/pages/SetupPage';
import { Alert } from '@/shared/Alert';
import { DaemonUnreachable } from '@/ui/DaemonUnreachable';

interface AuthState {
  signOut: () => void;
}

const AuthContext = createContext<AuthState>({ signOut: () => {} });

/** useAuth gives the shell the sign-out action. */
export function useAuth(): AuthState {
  return use(AuthContext);
}

/** How long to wait before asking an unreachable daemon again. */
export const PROBE_RETRY_MS = 5_000;

type View =
  | Session
  | { state: 'checking' }
  | { state: 'unreachable' }
  | { state: 'fault'; error: unknown };

/**
 * AuthGate decides whether the operator sees setup, sign-in or the app.
 *
 * Every daemon asks who the operator is (ADR-0012). An unclaimed one shows the
 * setup form with the path of its setup-code file; a claimed one shows the
 * sign-in form until there is a session. A session the daemon later refuses to
 * renew sends the operator back to the form, saying why.
 *
 * Signing out or losing the session asks the daemon again by remounting the
 * probe, so each answer starts from a clean view.
 */
export function AuthGate({ children }: { children: ReactNode }) {
  const { t } = useTranslation('pages');
  const [generation, setGeneration] = useState(0);
  // Set only when the daemon refused to renew a session that had been live. A
  // deliberate sign-out is not an expiry, and must not read as one.
  const [expired, setExpired] = useState(false);

  // Set when the daemon did not confirm a sign-out. The session may still be
  // live, so the app stays and says so rather than looking signed out.
  const [signOutFailed, setSignOutFailed] = useState(false);

  const signOut = useCallback(() => {
    setSignOutFailed(false);
    logout().then(
      () => {
        setExpired(false);
        setGeneration((n) => n + 1);
      },
      () => setSignOutFailed(true),
    );
  }, []);
  const state = useMemo<AuthState>(() => ({ signOut }), [signOut]);

  useEffect(
    () =>
      onSessionLost(() => {
        setExpired(true);
        setGeneration((n) => n + 1);
      }),
    [],
  );

  return (
    <SessionProbe key={generation} expired={expired} onSignedIn={() => setExpired(false)}>
      <AuthContext value={state}>
        {signOutFailed ? (
          <div
            className="fixed inset-x-0 top-0 z-50 mx-auto max-w-lg p-3"
            data-testid="sign-out-failed"
          >
            <Alert
              tone="error"
              onDismiss={() => setSignOutFailed(false)}
              dismissLabel={t('signOutFailed.dismiss')}
            >
              {t('signOutFailed.message')}
            </Alert>
          </div>
        ) : null}
        {children}
      </AuthContext>
    </SessionProbe>
  );
}

/**
 * SessionProbe asks the daemon once, on mount, and shows the screen its answer
 * calls for. A daemon that cannot be reached gets neither form, which would
 * invite an operator to type a password at nothing: it says the daemon is
 * unreachable and asks again until it answers.
 */
function SessionProbe({
  expired,
  onSignedIn,
  children,
}: {
  expired: boolean;
  onSignedIn: () => void;
  children: ReactNode;
}) {
  const { t } = useTranslation('pages');
  const [view, setView] = useState<View>({ state: 'checking' });

  useEffect(() => {
    let live = true;
    let retry: ReturnType<typeof setTimeout> | undefined;

    const probe = () => {
      fetchSession()
        .then((session) => {
          if (live) {
            setView(session);
          }
        })
        .catch((error: unknown) => {
          if (!live) {
            return;
          }
          // No response is a daemon that is down or starting. A daemon that
          // answered with a fault is up and failing, and its message and log
          // line say what to fix. Either way the probe asks again, so the page
          // recovers once the daemon answers.
          setView(
            error instanceof DaemonUnreachableError
              ? { state: 'unreachable' }
              : { state: 'fault', error },
          );
          retry = setTimeout(probe, PROBE_RETRY_MS);
        });
    };
    probe();

    return () => {
      live = false;
      clearTimeout(retry);
    };
  }, []);

  const signedIn = (username: string) => {
    onSignedIn();
    setView({ state: 'authenticated', username });
  };

  switch (view.state) {
    case 'checking':
      return (
        <div
          className="flex h-screen items-center justify-center bg-surface-base text-sm text-text-secondary"
          data-testid="auth-checking"
        >
          {t('login.checking')}
        </div>
      );
    case 'unreachable':
      return <DaemonUnreachable fullScreen />;
    case 'fault':
      return (
        <div
          className="flex h-screen items-center justify-center bg-surface-base px-4 text-text-primary"
          data-testid="daemon-fault"
        >
          <div className="panel w-full max-w-md p-6">
            <h1 className="text-lg font-semibold">{t('login.daemonFault')}</h1>
            <ActionFailure className="mt-4" error={view.error} />
          </div>
        </div>
      );
    case 'unclaimed':
      return <SetupPage setupCodePath={view.setupCodePath} onAuthenticated={signedIn} />;
    case 'anonymous':
      return (
        <LoginPage
          sessionExpired={expired}
          recoveryTriggerPath={view.recoveryTriggerPath}
          recoveryTokenPath={view.recoveryTokenPath}
          onAuthenticated={signedIn}
        />
      );
    case 'authenticated':
      return children;
  }
}
