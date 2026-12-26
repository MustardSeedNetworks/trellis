import { toApiError } from '@mustardseednetworks/auth-ui/errors';
import { PasskeyRecovery } from '@mustardseednetworks/auth-ui/recovery';
import {
  type AuthGateAdapter,
  FileRecovery,
  type GateState,
  AuthGate as SharedAuthGate,
  type SignedOutNavigation,
  type SignedOutView,
  SignIn,
  useAuthGate,
} from '@mustardseednetworks/auth-ui/signin';
import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import type { ReactNode } from 'react';
import { createContext, use, useCallback, useLayoutEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { fetchSession, logout, onSessionLost, withSession } from '@/lib/auth';
import { isLeaving } from '@/lib/departure';
import { passkeyAvailability } from '@/lib/passkeys';
import { AuthFrame } from '@/pages/AuthFrame';
import { FirstRunSetup } from '@/pages/FirstRunSetup';
import {
  createPasskeyRecoveryAdapter,
  createRecoveryAdapter,
  createSignInAdapter,
  rateLimitedCopy,
  type SignInNotice,
} from '@/pages/signInAdapter';
import { DaemonUnreachable } from '@/ui/DaemonUnreachable';
import { TrustCertificate } from '@/ui/TrustCertificate';

interface AuthState {
  signOut: () => void;
  /** Asks the daemon again, after the session ended under a signed-in screen. */
  recheck: () => void;
}

const AuthContext = createContext<AuthState>({
  signOut: () => {},
  recheck: () => {},
});

/** useAuth gives the shell the sign-out action and the gate's re-probe. */
export function useAuth(): AuthState {
  return use(AuthContext);
}

/** How long to wait before asking an unreachable or failing daemon again. */
export const PROBE_RETRY_MS = 5_000;

/** A probe that got no usable answer; the probe keeps asking meanwhile. */
type ProbeFailure = { kind: 'unreachable' } | { kind: 'fault'; error: unknown };

function wait(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const timer = setTimeout(resolve, ms);
    signal.addEventListener('abort', () => clearTimeout(timer), { once: true });
  });
}

/**
 * AuthGate decides whether the operator sees setup, sign-in or the app, on the
 * fleet's shared gate and screens (auth-ui `signin`).
 *
 * Every daemon asks who the operator is (ADR-0012). An unclaimed one shows the
 * setup wizard; a claimed one shows sign-in until there is a session. A
 * session the daemon later refuses to renew sends the operator back to
 * sign-in, saying why.
 *
 * The probe does not give up on a daemon that is down or failing: it says
 * which, with a fault's next step and request ID, and asks again every few
 * seconds, so the page recovers on its own once the daemon answers.
 */
export function AuthGate({
  setupCode,
  children,
}: {
  /** The code from the first-run link (`/setup#code=`), taken once at load. */
  setupCode?: string | undefined;
  children: ReactNode;
}) {
  const { t } = useTranslation('pages');
  const { t: tc } = useTranslation('common');
  const [failure, setFailure] = useState<ProbeFailure | null>(null);
  // What the probe last found; until it answers, 'checking'.
  const [phase, setPhase] = useState<GateState | 'checking'>('checking');
  // Why the operator is at sign-in: a session the daemon refused to renew, or
  // a password just reset. A deliberate sign-out is neither.
  const [notice, setNotice] = useState<SignInNotice | undefined>();

  // Stable: a new adapter makes the shared gate probe again.
  const adapter = useMemo<AuthGateAdapter>(
    () => ({
      async probe(signal): Promise<GateState> {
        setPhase('checking');
        for (;;) {
          try {
            // The access token may have lapsed while the page was closed or
            // reloading. One renewal settles it; asking again says how it went.
            let lapsed = false;
            const session = await withSession(
              () => fetchSession(signal),
              (outcome) => {
                const renewable =
                  outcome.status === 'fulfilled' &&
                  outcome.value.state === 'anonymous' &&
                  outcome.value.renewable;
                lapsed ||= renewable;
                return renewable;
              },
            );
            if (lapsed && session.state === 'anonymous') setNotice('expired');
            const state: GateState =
              session.state === 'unclaimed'
                ? 'setup'
                : session.state === 'authenticated'
                  ? 'signed-in'
                  : 'signed-out';
            setFailure(null);
            setPhase(state);
            return state;
          } catch (error) {
            if (signal.aborted) throw error;
            // No response is a daemon that is down or starting. A daemon that
            // answered with a fault is up and failing, and its message and
            // log line say what to fix. A probe cancelled because the page is
            // being replaced says nothing about the daemon.
            if (!isLeaving()) {
              setFailure(
                toApiError(error).code === 'network'
                  ? { kind: 'unreachable' }
                  : { kind: 'fault', error },
              );
            }
            // A renewal shares the daemon's sign-in limit, so a refused one
            // waits as long as the daemon asked.
            const { retryAfter = 0 } = toApiError(error);
            await wait(Math.max(PROBE_RETRY_MS, retryAfter * 1_000), signal);
          }
        }
      },
      copy: {
        checking: t('login.checking'),
        unreachable: tc('connection.unreachableTitle'),
        rateLimited: rateLimitedCopy(t),
        retry: tc('actionError.retry'),
      },
      testIds: {
        checking: 'auth-checking',
        unreachable: 'auth-unreachable',
        retry: 'auth-retry',
      },
    }),
    [t, tc],
  );

  const recovered = useCallback(() => setNotice('recovered'), []);
  const signedIn = useCallback(() => setNotice(undefined), []);
  const expired = useCallback(() => setNotice('expired'), []);

  return (
    <>
      {failure ? <ProbeFailureView failure={failure} /> : null}
      <div className={frameClass(failure !== null, phase)}>
        <SharedAuthGate
          adapter={adapter}
          renderSetup={(recheck) => (
            <FirstRunSetup code={setupCode} onAlreadySetUp={recheck} onSignedIn={recheck} />
          )}
          renderSignedOut={(view, navigation) => (
            <SignedOut
              view={view}
              navigation={navigation}
              notice={notice}
              onSignedIn={signedIn}
              onRecovered={recovered}
            />
          )}
        >
          <SignedIn onExpired={expired}>{children}</SignedIn>
        </SharedAuthGate>
      </div>
    </>
  );
}

/**
 * The gate's own box: nothing around the signed-in app, the page's surface
 * behind the screens before it, and the checking state centred on it.
 */
function frameClass(failed: boolean, phase: GateState | 'checking'): string {
  if (failed) return 'hidden';
  if (phase === 'signed-in') return 'contents';
  const surface = 'min-h-screen bg-surface-base text-text-primary';
  return phase === 'checking' ? `${surface} flex items-center justify-center` : surface;
}

function ProbeFailureView({ failure }: { failure: ProbeFailure }) {
  const { t } = useTranslation('pages');
  if (failure.kind === 'unreachable') {
    return <DaemonUnreachable fullScreen />;
  }
  return (
    <div
      className="flex h-screen items-center justify-center bg-surface-base px-4 text-text-primary"
      data-testid="daemon-fault"
    >
      <div className="panel w-full max-w-md p-6">
        <h1 className="heading-1">{t('login.daemonFault')}</h1>
        <ActionFailure className="mt-4" error={failure.error} />
      </div>
    </div>
  );
}

/**
 * The sign-in form, or recovery behind its "Forgot password" link: from the
 * host file, or with a passkey where passkeys work.
 */
function SignedOut({
  view,
  navigation,
  notice,
  onSignedIn,
  onRecovered,
}: {
  view: SignedOutView;
  navigation: SignedOutNavigation;
  notice: SignInNotice | undefined;
  onSignedIn: () => void;
  onRecovered: () => void;
}) {
  const { t } = useTranslation('pages');
  // The probe that chose this screen read the daemon's passkey origin.
  const passkeys = passkeyAvailability();
  const passkeysHere = passkeys.state === 'here';
  const signIn = useMemo(
    () => createSignInAdapter(t, notice, passkeysHere),
    [t, notice, passkeysHere],
  );
  const [noToken, setNoToken] = useState<string>();
  const recovery = useMemo(
    () => createRecoveryAdapter({ t, onRecovered, noToken, onNoToken: setNoToken }),
    [t, onRecovered, noToken],
  );
  // Its own done screen says the password was saved, and Cancel leads back
  // the same way, so sign-in gets no notice from it.
  const passkeyRecovery = useMemo(
    () => createPasskeyRecoveryAdapter(t, () => navigation.show('sign-in')),
    [t, navigation],
  );

  if (view === 'passkey-recovery' && passkeysHere) {
    return (
      <AuthFrame className="max-w-lg">
        <PasskeyRecovery adapter={passkeyRecovery} />
      </AuthFrame>
    );
  }
  if (view !== 'sign-in') {
    return (
      <AuthFrame className="max-w-lg">
        <FileRecovery
          adapter={recovery}
          onSignIn={() => navigation.show('sign-in')}
          {...(passkeysHere ? { onUsePasskey: () => navigation.show('passkey-recovery') } : {})}
        />
      </AuthFrame>
    );
  }
  const noticeText =
    notice === 'recovered'
      ? t('recovery.done')
      : notice === 'expired'
        ? t('login.sessionExpired')
        : undefined;
  return (
    <AuthFrame>
      <SignIn
        adapter={signIn}
        notice={noticeText}
        onSignedIn={() => {
          onSignedIn();
          navigation.recheck();
        }}
        onForgotPassword={() => navigation.show('file-recovery')}
        extras={
          <>
            {passkeys.state === 'elsewhere' ? (
              <p className="text-xs text-text-muted" data-testid="login-passkey-elsewhere">
                {t('login.passkey.elsewhere', { origin: passkeys.origin })}
              </p>
            ) : null}
            <details className="text-xs text-text-muted" data-testid="sign-in-trust-certificate">
              <summary className="cursor-pointer">{t('login.trustCertificate')}</summary>
              <div className="mt-2">
                <TrustCertificate />
              </div>
            </details>
          </>
        }
      />
    </AuthFrame>
  );
}

/**
 * The signed-in app, with sign-out and session loss wired to the gate. A
 * sign-out the daemon did not confirm keeps the app up and says so: the
 * session may still be live, and the shell must not look signed out over it.
 */
function SignedIn({ onExpired, children }: { onExpired: () => void; children: ReactNode }) {
  const { t } = useTranslation('pages');
  const { recheck } = useAuthGate();
  const [signOutFailed, setSignOutFailed] = useState(false);

  const signOut = useCallback(() => {
    setSignOutFailed(false);
    logout().then(recheck, () => setSignOutFailed(true));
  }, [recheck]);
  const state = useMemo<AuthState>(() => ({ signOut, recheck }), [signOut, recheck]);

  // Before the app is on screen, not after: a refusal between the two would
  // reach no listener and leave the app up with no session.
  useLayoutEffect(
    () =>
      onSessionLost(() => {
        onExpired();
        recheck();
      }),
    [onExpired, recheck],
  );

  return (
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
  );
}
