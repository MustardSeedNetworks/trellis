import { AccountSecurity } from '@mustardseednetworks/auth-ui/account';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { createAccountAdapter } from '@/pages/accountAdapter';
import { useAuth } from '@/ui/AuthGate';

/**
 * The operator's account in Settings: change the password, add or remove the
 * authenticator app, sign out. A sign-out, or a password change that ended
 * this session, sends the gate back to sign-in.
 */
export function AccountSettings() {
  const { t } = useTranslation('pages');
  const { recheck } = useAuth();
  const adapter = useMemo(() => createAccountAdapter({ t, onSessionEnded: recheck }), [t, recheck]);
  return <AccountSecurity adapter={adapter} onSignedOut={recheck} />;
}
