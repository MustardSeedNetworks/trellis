import type {
  SetupAdapter,
  SetupClaimOutcome,
  SetupCopy,
  SetupTestIds,
} from '@mustardseednetworks/auth-ui/setup';
import { localeFor } from '@mustardseednetworks/ui-shared/useLocale';
import type { TFunction } from 'i18next';
import i18n from '@/i18n';
import { beginTotp, confirmTotp } from '@/lib/account';
import { fetchSetupStatus, setup } from '@/lib/auth';
import { beginPasskey, finishPasskey, passkeyAvailability } from '@/lib/passkeys';
import { createReadiness } from '@/lib/readiness';

/**
 * Trellis's half of the shared first-run wizard (auth-ui `setup`): the setup
 * routes, the host readiness report and every string, translated. The wizard
 * owns the steps and their order: Account, Updates, Secure your account (an
 * authenticator app, or a passkey where passkeys work), then Host readiness.
 *
 * The secure step's begin receives the password the operator typed to claim
 * the daemon, and trades it for a step-up token; nothing here keeps it. No QR
 * code is drawn, so the app is set up by typing in the key.
 */

// Every test ID is setup-<name>, as in the other products' wizards.
const id = (name: string): string => `setup-${name}`;

export const setupTestIds: SetupTestIds = {
  wizard: id('wizard'),
  progress: id('progress'),
  loading: id('loading'),
  statusError: id('status-error'),
  retry: id('retry'),
  stepHeading: id('step-heading'),
  codeInput: id('code'),
  codeStep: id('code-step'),
  codeStepCopy: id('code-step-copy'),
  usernameInput: id('username'),
  passwordInput: id('password'),
  accountContinue: id('account-continue'),
  updatesOn: id('updates-on'),
  updatesOff: id('updates-off'),
  updatesBack: id('updates-back'),
  updatesSubmit: id('submit'),
  stepError: id('error'),
  totpStart: id('totp-start'),
  passkeyStart: id('passkey-start'),
  secureSkip: id('secure-skip'),
  totpSecret: id('totp-secret'),
  totpCodeInput: id('totp-code'),
  totpConfirm: id('totp-confirm'),
  secureContinue: id('secure-continue'),
  readinessItem: id('readiness-item'),
  readinessApprove: id('readiness-approve'),
  readinessPassword: id('readiness-password'),
  readinessApproveSubmit: id('readiness-approve-submit'),
  readinessRecheck: id('readiness-recheck'),
  readinessContinue: id('readiness-continue'),
  productStep: id('product-step'),
};

export type SetupT = TFunction<'pages'>;

export function setupCopy(t: SetupT): SetupCopy {
  return {
    progress: t('setup.progress'),
    stepOf: (step, total) => t('setup.stepOf', { step, total }),
    loading: t('setup.loading'),
    continue: t('setup.continue'),
    back: t('setup.back'),
    retry: t('setup.retry'),
    statusErrorTitle: t('setup.statusErrorTitle'),
    rateLimited: (seconds) =>
      seconds === undefined
        ? t('setup.rateLimitedNoWait')
        : t('setup.rateLimited', { count: seconds }),
    account: {
      title: t('setup.account.title'),
      intro: t('setup.account.intro'),
      code: t('setup.account.code'),
      codeStep: {
        posix: t('auth.hostCommand.terminal'),
        'powershell-admin': t('auth.hostCommand.powershell'),
      },
      copy: t('setup.account.copy'),
      copied: t('setup.account.copied'),
      codeFromLink: t('setup.account.codeFromLink'),
      expires: (at) =>
        t('setup.account.expires', { time: at.toLocaleTimeString(localeFor(i18n.language)) }),
      username: t('login.username'),
      password: t('login.password'),
      passwordHint: t('auth.passwordHint'),
      required: t('setup.account.required'),
    },
    updates: {
      title: t('setup.updates.title'),
      label: t('setup.updates.label'),
      on: t('setup.updates.on'),
      onDescription: t('setup.updates.onDescription'),
      off: t('setup.updates.off'),
      offDescription: t('setup.updates.offDescription'),
      submit: t('setup.updates.submit'),
    },
    secure: {
      title: t('setup.secure.title'),
      intro: t('setup.secure.intro'),
      totp: t('setup.secure.totp'),
      passkey: t('setup.secure.passkey'),
      skip: t('setup.secure.skip'),
      totpSecret: t('setup.secure.totpSecret'),
      totpCode: t('setup.secure.totpCode'),
      totpConfirm: t('setup.secure.totpConfirm'),
      totpDone: t('setup.secure.totpDone'),
      passkeyDone: t('setup.secure.passkeyDone'),
      passkeyRecovers: t('setup.secure.passkeyRecovers'),
      passkeyUnsupported: t('setup.secure.passkeyUnsupported'),
      passkeyCancelled: t('setup.secure.passkeyCancelled'),
      passkeyNeedsHostName: t('auth.errors.passkeyNeedsHostName'),
    },
    readiness: {
      title: t('setup.readiness.title'),
      intro: t('setup.readiness.intro'),
      allReady: t('setup.readiness.allReady'),
      pending: t('setup.readiness.pending'),
      state: {
        ready: t('setup.readiness.state.ready'),
        missing: t('setup.readiness.state.missing'),
        approve: t('setup.readiness.state.approve'),
        consent: t('setup.readiness.state.consent'),
      },
      installer: t('setup.readiness.installer'),
      approve: t('setup.readiness.approve'),
      approvePassword: t('setup.readiness.approvePassword'),
      approveSubmit: t('setup.readiness.approveSubmit'),
      consentOn: (os) => t('setup.readiness.consentOn', { os }),
      openSettings: t('setup.readiness.openSettings'),
      recheck: t('setup.readiness.recheck'),
    },
  };
}

export interface SetupAdapterOptions {
  t: SetupT;
  onAlreadySetUp: () => void;
  /** The claim signed the browser in, and the wizard finished. */
  onSignedIn: () => void;
}

/**
 * createSetupAdapter wires the wizard to the daemon. The claim signs the
 * browser in (setup/complete issues the session), but the gate is told only
 * when the wizard finishes: steps after the claim need the wizard mounted.
 */
export function createSetupAdapter({
  t,
  onAlreadySetUp,
  onSignedIn,
}: SetupAdapterOptions): SetupAdapter {
  return {
    status: (signal) => fetchSetupStatus(signal),
    async complete(request, signal): Promise<SetupClaimOutcome> {
      await setup(request, signal);
      return 'signed-in';
    },
    onAlreadySetUp,
    onComplete: (outcome) => (outcome === 'signed-in' ? onSignedIn() : onAlreadySetUp()),
    totp: { begin: beginTotp, confirm: confirmTotp },
    ...(passkeyAvailability().state === 'here'
      ? {
          passkey: {
            begin: beginPasskey,
            finish: (credential: RegistrationResponseJSON, signal: AbortSignal) =>
              finishPasskey(credential, t('account.passkeys.defaultName'), signal),
          },
        }
      : {}),
    readiness: createReadiness(),
    copy: setupCopy(t),
    testIds: setupTestIds,
  };
}
