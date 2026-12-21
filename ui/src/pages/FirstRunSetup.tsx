import { SetupWizard } from '@mustardseednetworks/auth-ui/setup';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { passkeyAvailability } from '@/lib/passkeys';
import { AuthFrame } from './AuthFrame';
import { createSetupAdapter } from './setupAdapter';

/**
 * First run: the fleet's shared setup wizard in Trellis's frame. An unclaimed
 * daemon wrote a one-time setup code to a private file on its host, and the
 * installer printed or opened a link carrying it; reading it is the proof that
 * whoever claims the daemon controls its host. A page opened away from the
 * passkey origin offers no passkey and says where passkeys work instead.
 */
export function FirstRunSetup({
  code,
  onAlreadySetUp,
  onSignedIn,
}: {
  /** The code from the first-run link, read once when the page loaded. */
  code: string | undefined;
  onAlreadySetUp: () => void;
  onSignedIn: () => void;
}) {
  const { t } = useTranslation('pages');
  const passkeys = passkeyAvailability();
  const adapter = useMemo(
    () => createSetupAdapter({ t, onAlreadySetUp, onSignedIn }),
    [t, onAlreadySetUp, onSignedIn],
  );
  return (
    <AuthFrame testId="setup-frame" title={t('setup.title')} className="max-w-md">
      <div className="mt-4 flex flex-col gap-3">
        <SetupWizard adapter={adapter} code={code} />
        {passkeys.state === 'elsewhere' ? (
          <p className="text-xs text-text-muted" data-testid="setup-passkey-elsewhere">
            {t('setup.secure.passkeyElsewhere', { origin: passkeys.origin })}
          </p>
        ) : null}
      </div>
    </AuthFrame>
  );
}
