import type { AccountAdapter, AccountTestIds } from '@mustardseednetworks/auth-ui/account';
import { beginTotp, confirmTotp, removeTotp, totpEnabled } from '@/lib/account';
import { AuthError, changePassword, LogoutError, logout } from '@/lib/auth';
import type { PagesT } from './signInAdapter';

/**
 * Trellis's half of the shared account-security screen (auth-ui `account`):
 * the password change, the authenticator app and sign-out. There are no
 * passkeys yet, so that section is not offered.
 */

// Every test ID is account-<name>.
const id = (name: string): string => `account-${name}`;

export const accountTestIds: AccountTestIds = {
  page: id('security'),
  heading: id('heading'),
  error: id('error'),
  success: id('success'),
  currentPasswordInput: id('current-password'),
  confirm: id('confirm'),
  cancel: id('cancel'),
  passwordChange: id('password-change'),
  newPasswordInput: id('new-password'),
  passkeysList: id('passkeys'),
  passkeyRow: id('passkey'),
  passkeyNameInput: id('passkey-name'),
  passkeyAdd: id('passkey-add'),
  totpStatus: id('totp-status'),
  totpSetUp: id('totp-set-up'),
  totpRemove: id('totp-remove'),
  totpSecret: id('totp-secret'),
  totpCodeInput: id('totp-code'),
  signOut: id('sign-out'),
};

export interface AccountAdapterOptions {
  t: PagesT;
  /**
   * The session ended under the screen: the password changed but the daemon
   * could not open the new session, so the operator signs in again.
   */
  onSessionEnded: () => void;
}

export function createAccountAdapter({ t, onSessionEnded }: AccountAdapterOptions): AccountAdapter {
  return {
    async changePassword(input, signal) {
      if ((await changePassword(input, signal)) === 'signed-out') {
        onSessionEnded();
      }
    },
    async signOut() {
      try {
        await logout();
      } catch (error) {
        if (!(error instanceof LogoutError)) throw error;
        throw new AuthError({
          code: 'internal',
          message: t('signOutFailed.message'),
        });
      }
    },
    totp: {
      enabled: (signal) => totpEnabled(signal),
      begin: (password, signal) => beginTotp(password, signal),
      confirm: (code, signal) => confirmTotp(code, signal),
      remove: (input, signal) => removeTotp(input, signal),
    },
    copy: {
      title: t('account.title'),
      currentPassword: t('account.currentPassword'),
      required: t('auth.errors.empty'),
      cancel: t('account.cancel'),
      rateLimited: (seconds) =>
        seconds === undefined
          ? t('login.errors.rateLimited')
          : t('login.errors.rateLimitedFor', { count: seconds }),
      passwordWrong: t('account.passwordWrong'),
      password: {
        heading: t('account.password.heading'),
        newPassword: t('auth.newPassword'),
        hint: t('auth.passwordHint'),
        change: t('account.password.change'),
        save: t('account.password.save'),
        saved: t('account.password.saved'),
      },
      // Trellis offers no passkeys, so the screen never shows these.
      passkeys: {
        heading: '',
        intro: '',
        none: '',
        add: '',
        name: '',
        defaultName: '',
        save: '',
        created: () => '',
        lastUsed: () => '',
        rename: '',
        remove: '',
        removeConfirm: () => '',
        added: '',
        renamed: '',
        removed: '',
        cancelled: '',
        unsupported: '',
      },
      totp: {
        heading: t('account.totp.heading'),
        on: t('account.totp.on'),
        off: t('account.totp.off'),
        setUp: t('account.totp.setUp'),
        secret: t('account.totp.secret'),
        code: t('account.totp.code'),
        verify: t('account.totp.verify'),
        remove: t('account.totp.remove'),
        enabled: t('account.totp.enabled'),
        removed: t('account.totp.removed'),
        codeWrong: t('account.totp.codeWrong'),
      },
      signOut: {
        heading: t('account.signOut.heading'),
        button: t('login.signOut'),
      },
    },
    testIds: accountTestIds,
  };
}
