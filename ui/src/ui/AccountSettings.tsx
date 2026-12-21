import { AccountSecurity } from '@mustardseednetworks/auth-ui/account';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { passkeyAvailability } from '@/lib/passkeys';
import { createAccountAdapter } from '@/pages/accountAdapter';
import { useAuth } from '@/ui/AuthGate';

/**
 * The operator's account in Settings: change the password, add or remove
 * passkeys and the authenticator app, sign out. A sign-out, or a password
 * change that ended this session, sends the gate back to sign-in. A page
 * opened away from the passkey origin says where passkeys work instead.
 */
export function AccountSettings() {
  const { t } = useTranslation('pages');
  const { recheck } = useAuth();
  const passkeys = passkeyAvailability();
  const passkeysHere = passkeys.state === 'here';
  const adapter = useMemo(
    () => createAccountAdapter({ t, onSessionEnded: recheck, passkeysHere }),
    [t, recheck, passkeysHere],
  );
  return (
    <div className="flex flex-col gap-3">
      {passkeys.state === 'elsewhere' ? (
        <p className="text-sm text-text-muted" data-testid="account-passkey-elsewhere">
          {t('account.passkeys.elsewhere', { origin: passkeys.origin })}
        </p>
      ) : null}
      <AccountSecurity adapter={adapter} onSignedOut={recheck} />
    </div>
  );
}
