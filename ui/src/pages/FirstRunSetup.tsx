import { SetupWizard } from '@mustardseednetworks/auth-ui/setup';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { AuthFrame } from './AuthCard';
import { createSetupAdapter } from './setupAdapter';

/**
 * First run: the fleet's shared setup wizard in Trellis's frame. An unclaimed
 * daemon wrote a one-time setup code to a private file on its host, and the
 * installer printed or opened a link carrying it; reading it is the proof that
 * whoever claims the daemon controls its host.
 */
export function FirstRunSetup({
  code,
  onAlreadySetUp,
  onSignedIn,
}: {
  /** The code from the first-run link, read once when the page loaded. */
  code: string | undefined;
  onAlreadySetUp: () => void;
  onSignedIn: (username: string) => void;
}) {
  const { t } = useTranslation('pages');
  const adapter = useMemo(
    () => createSetupAdapter({ t, onAlreadySetUp, onSignedIn }),
    [t, onAlreadySetUp, onSignedIn],
  );
  return (
    <AuthFrame testId="setup-frame" title={t('setup.title')} className="max-w-md">
      <div className="mt-4">
        <SetupWizard adapter={adapter} code={code} />
      </div>
    </AuthFrame>
  );
}
