import { type ApiError, toApiError } from '@mustardseednetworks/auth-ui/errors';
import type {
  PasskeyRecoveryAdapter,
  PasskeyRecoveryTestIds,
} from '@mustardseednetworks/auth-ui/recovery';
import type {
  FileRecoveryAdapter,
  FileRecoveryCopy,
  FileRecoveryTestIds,
  SignInAdapter,
  SignInTestIds,
} from '@mustardseednetworks/auth-ui/signin';
import { localeFor } from '@mustardseednetworks/ui-shared/useLocale';
import type { TFunction } from 'i18next';
import i18n from '@/i18n';
import { AuthError, fetchRecoveryStatus, login, loginTotp, recover } from '@/lib/auth';
import {
  beginPasskeyRecovery,
  beginPasskeySignIn,
  completePasskeyRecovery,
  finishPasskeyRecovery,
  finishPasskeySignIn,
} from '@/lib/passkeys';

/**
 * Trellis's half of the shared sign-in and recovery screens (auth-ui
 * `signin` and `recovery`): the session routes, the operator's wording and the
 * test IDs the E2E suite has always used. Passkey sign-in and passkey recovery
 * are offered only on the origin the daemon's passkeys work on.
 */

export type PagesT = TFunction<'pages'>;
export type CommonT = TFunction<'common'>;

/** Why the operator is at the sign-in form, when there is something to say. */
export type SignInNotice = 'expired' | 'recovered';

export const signInTestIds: SignInTestIds = {
  page: 'login-form',
  heading: 'login-heading',
  notice: 'login-notice',
  usernameInput: 'login-username',
  passwordInput: 'login-password',
  submit: 'login-submit',
  forgotPassword: 'login-forgot',
  passkey: 'login-passkey',
  totpCodeInput: 'login-totp-code',
  totpSubmit: 'login-totp-submit',
  totpBack: 'login-totp-back',
  error: 'login-error',
};

/** Each notice keeps the test ID it had before the screen was shared. */
const noticeTestIds: Record<SignInNotice, string> = {
  expired: 'login-session-expired',
  recovered: 'login-recovered',
};

export const recoveryTestIds: FileRecoveryTestIds = {
  page: 'recovery-form',
  heading: 'recovery-heading',
  triggerStep: 'recovery-trigger-command',
  triggerCopy: 'recovery-trigger-copy',
  tokenStep: 'recovery-token-command',
  tokenCopy: 'recovery-token-copy',
  expires: 'recovery-token-expires',
  tokenInput: 'recovery-token',
  passwordInput: 'recovery-password',
  submit: 'recovery-submit',
  cancel: 'recovery-cancel',
  usePasskey: 'recovery-use-passkey',
  statusError: 'recovery-poll-error',
  error: 'recovery-error',
  done: 'recovery-done',
  signIn: 'recovery-sign-in',
};

/**
 * signInFailure words a sign-in the daemon could not complete in the
 * operator's language. The shared form shows wrong credentials and rate limits
 * in its own copy and any other failure as one sentence, so a fault carries
 * its next step and the request ID that finds its log line in that sentence.
 * The daemon's sentences are English; a failure is told apart by its code.
 */
export function signInFailure(t: PagesT, tc: CommonT, error: unknown): ApiError {
  const failure = toApiError(error);
  const worded = (message: string): AuthError => new AuthError({ ...failure, message });
  switch (failure.code) {
    case 'network':
      return worded(`${tc('actionError.network')} ${tc('actionError.networkHint')}`);
    case 'invalid_input':
      return worded(`${t('login.errors.badRequest')} ${t('login.errors.badRequestHint')}`);
    case 'internal': {
      const id = failure.requestId
        ? ` ${t('login.errors.requestId', { id: failure.requestId })}`
        : '';
      return worded(`${t('login.errors.fault')} ${t('login.errors.faultHint')}${id}`);
    }
    default:
      return failure;
  }
}

/** rateLimitedCopy words a refused attempt, with the wait when the daemon gave one. */
export function rateLimitedCopy(t: PagesT): (seconds: number | undefined) => string {
  return (seconds) =>
    seconds === undefined
      ? t('login.errors.rateLimited')
      : t('login.errors.rateLimitedFor', { count: seconds });
}

export function createSignInAdapter(
  t: PagesT,
  tc: CommonT,
  notice: SignInNotice | undefined,
  passkeysHere: boolean,
): SignInAdapter {
  const reword = async <T>(work: Promise<T>): Promise<T> => {
    try {
      return await work;
    } catch (error) {
      throw signInFailure(t, tc, error);
    }
  };
  return {
    password: ({ username, password }, signal) => reword(login(username, password, signal)),
    async totp({ challenge, code }, signal) {
      try {
        await loginTotp(challenge, code, signal);
      } catch (error) {
        // The daemon spends the challenge on any code, right or wrong: one
        // password buys one guess. A refused code is therefore answered as a
        // spent challenge (no field), which takes the form back to the
        // password rather than inviting a retry that cannot succeed.
        const { field: _field, ...refused } = toApiError(error);
        throw refused.code === 'unauthenticated'
          ? new AuthError(refused)
          : signInFailure(t, tc, error);
      }
    },
    ...(passkeysHere
      ? {
          passkey: {
            begin: (signal: AbortSignal) => reword(beginPasskeySignIn(signal)),
            finish: (credential: AuthenticationResponseJSON, signal: AbortSignal) =>
              reword(finishPasskeySignIn(credential, signal)),
          },
        }
      : {}),
    copy: {
      title: t('login.title'),
      username: t('login.username'),
      password: t('login.password'),
      submit: t('login.submit'),
      required: t('auth.errors.empty'),
      invalid: t('login.errors.credentials'),
      forgotPassword: t('login.forgot'),
      passkey: t('login.passkey.button'),
      passkeyUnknown: t('login.passkey.unknown'),
      passkeyCancelled: t('login.passkey.cancelled'),
      passkeyNeedsHostName: t('auth.errors.passkeyNeedsHostName'),
      totpTitle: t('login.totp.title'),
      totpIntro: t('login.totp.intro'),
      totpCode: t('login.totp.code'),
      totpSubmit: t('login.totp.submit'),
      totpBack: t('login.totp.back'),
      totpInvalid: t('login.totp.invalid'),
      totpExpired: t('login.totp.expired'),
      rateLimited: rateLimitedCopy(t),
    },
    testIds: notice ? { ...signInTestIds, notice: noticeTestIds[notice] } : signInTestIds,
  };
}

/**
 * createRecoveryAdapter wires the recovery form; onRecovered runs once a new
 * password is saved, so the sign-in form can say so.
 */
function hostSteps(t: PagesT): FileRecoveryCopy['triggerStep'] {
  return {
    posix: t('auth.hostCommand.terminal'),
    'powershell-admin': t('auth.hostCommand.powershell'),
  };
}

export function createRecoveryAdapter(t: PagesT, onRecovered: () => void): FileRecoveryAdapter {
  return {
    status: (signal) => fetchRecoveryStatus(signal),
    async complete(request, signal) {
      await recover(request, signal);
      onRecovered();
    },
    copy: {
      title: t('recovery.title'),
      intro: t('recovery.intro'),
      triggerStep: hostSteps(t),
      tokenStep: hostSteps(t),
      copy: t('auth.hostCommand.copy'),
      copied: t('auth.hostCommand.copied'),
      expires: (at) =>
        t('recovery.expires', { time: at.toLocaleTimeString(localeFor(i18n.language)) }),
      token: t('recovery.token'),
      password: t('auth.newPassword'),
      passwordHint: t('auth.passwordHint'),
      submit: t('recovery.submit'),
      required: t('auth.errors.empty'),
      tokenInvalid: t('recovery.tokenInvalid'),
      done: t('recovery.done'),
      signIn: t('recovery.signIn'),
      cancel: t('recovery.cancel'),
      usePasskey: t('recovery.usePasskey'),
      statusFailed: t('recovery.statusFailed'),
      rateLimited: rateLimitedCopy(t),
    },
    testIds: recoveryTestIds,
  };
}

export const passkeyRecoveryTestIds: PasskeyRecoveryTestIds = {
  page: 'passkey-recovery',
  heading: 'passkey-recovery-heading',
  start: 'passkey-recovery-start',
  cancel: 'passkey-recovery-cancel',
  passwordInput: 'passkey-recovery-password',
  submit: 'passkey-recovery-submit',
  error: 'passkey-recovery-error',
  done: 'passkey-recovery-done',
  signIn: 'passkey-recovery-sign-in',
};

/**
 * createPasskeyRecoveryAdapter wires "Forgot password" for an operator with a
 * passkey: prove it, then choose a new password. onSignIn leaves for sign-in,
 * after Cancel or once the password is saved.
 */
export function createPasskeyRecoveryAdapter(
  t: PagesT,
  onSignIn: () => void,
): PasskeyRecoveryAdapter {
  return {
    begin: (signal) => beginPasskeyRecovery(signal),
    finish: (credential, signal) => finishPasskeyRecovery(credential, signal),
    complete: (request, signal) => completePasskeyRecovery(request, signal),
    onSignIn,
    copy: {
      title: t('passkeyRecovery.title'),
      intro: t('passkeyRecovery.intro'),
      start: t('passkeyRecovery.start'),
      cancel: t('recovery.cancel'),
      password: t('auth.newPassword'),
      passwordHint: t('auth.passwordHint'),
      submit: t('passkeyRecovery.submit'),
      required: t('auth.errors.empty'),
      done: t('passkeyRecovery.done'),
      signIn: t('recovery.signIn'),
      noPasskey: t('passkeyRecovery.noPasskey'),
      cancelled: t('passkeyRecovery.cancelled'),
      unsupported: t('passkeyRecovery.unsupported'),
      grantExpired: t('passkeyRecovery.grantExpired'),
      needsHostName: t('auth.errors.passkeyNeedsHostName'),
      rateLimited: rateLimitedCopy(t),
    },
    testIds: passkeyRecoveryTestIds,
  };
}
