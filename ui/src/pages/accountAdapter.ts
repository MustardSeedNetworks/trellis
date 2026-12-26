import type { AccountAdapter, AccountTestIds } from '@mustardseednetworks/auth-ui/account';
import { localeFor } from '@mustardseednetworks/ui-shared/useLocale';
import i18n from '@/i18n';
import { beginTotp, confirmTotp, removeTotp, totpEnabled } from '@/lib/account';
import { AuthError, changePassword, LogoutError, logout, withNextStep } from '@/lib/auth';
import {
  beginPasskey,
  finishPasskey,
  listPasskeys,
  removePasskey,
  renamePasskey,
} from '@/lib/passkeys';
import { type PagesT, rateLimitedCopy } from './signInAdapter';

/**
 * Trellis's half of the shared account-security screen (auth-ui `account`):
 * the password change, passkeys, the authenticator app and sign-out. Passkeys
 * are offered only on the origin they work on.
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
  /** This page is on the origin the daemon's passkeys work on. */
  passkeysHere: boolean;
}

export function createAccountAdapter({
  t,
  onSessionEnded,
  passkeysHere,
}: AccountAdapterOptions): AccountAdapter {
  return {
    async changePassword(input, signal) {
      if ((await withNextStep(changePassword(input, signal))) === 'signed-out') {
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
    ...(passkeysHere
      ? {
          passkeys: {
            list: (...args) => withNextStep(listPasskeys(...args)),
            begin: (...args) => withNextStep(beginPasskey(...args)),
            finish: (...args) => withNextStep(finishPasskey(...args)),
            rename: (...args) => withNextStep(renamePasskey(...args)),
            remove: (...args) => withNextStep(removePasskey(...args)),
          },
        }
      : {}),
    totp: {
      enabled: (...args) => withNextStep(totpEnabled(...args)),
      begin: (...args) => withNextStep(beginTotp(...args)),
      confirm: (...args) => withNextStep(confirmTotp(...args)),
      remove: (...args) => withNextStep(removeTotp(...args)),
    },
    copy: {
      title: t('account.title'),
      currentPassword: t('account.currentPassword'),
      required: t('auth.errors.empty'),
      cancel: t('account.cancel'),
      rateLimited: rateLimitedCopy(t),
      passwordWrong: t('account.passwordWrong'),
      password: {
        heading: t('account.password.heading'),
        newPassword: t('auth.newPassword'),
        hint: t('auth.passwordHint'),
        change: t('account.password.change'),
        save: t('account.password.save'),
        saved: t('account.password.saved'),
      },
      passkeys: {
        heading: t('account.passkeys.heading'),
        intro: t('account.passkeys.intro'),
        none: t('account.passkeys.none'),
        add: t('account.passkeys.add'),
        name: t('account.passkeys.name'),
        defaultName: t('account.passkeys.defaultName'),
        save: t('account.passkeys.save'),
        created: (at) =>
          t('account.passkeys.created', { date: at.toLocaleDateString(localeFor(i18n.language)) }),
        lastUsed: (at) =>
          t('account.passkeys.lastUsed', { date: at.toLocaleDateString(localeFor(i18n.language)) }),
        rename: t('account.passkeys.rename'),
        remove: t('account.passkeys.remove'),
        removeConfirm: (name) => t('account.passkeys.removeConfirm', { name }),
        added: t('account.passkeys.added'),
        renamed: t('account.passkeys.renamed'),
        removed: t('account.passkeys.removed'),
        cancelled: t('account.passkeys.cancelled'),
        unsupported: t('account.passkeys.unsupported'),
        needsHostName: t('auth.errors.passkeyNeedsHostName'),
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
