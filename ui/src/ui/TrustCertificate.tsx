import { TrustCertificate as SharedTrustCertificate } from '@mustardseednetworks/ui-shared/TrustCertificate';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { fetchCertificate } from '@/lib/certificate';

/**
 * Trust this certificate: the fleet's TrustCertificate with trellisd's
 * certificate route and Trellis's copy. The file goes to the computer the
 * browser runs on, so it needs no sudo and works from a remote browser.
 */
export function TrustCertificate() {
  const { t } = useTranslation('common');
  return (
    <SharedTrustCertificate
      labels={{
        what: t('trustCertificate.what'),
        downloadMacos: t('trustCertificate.downloadMacos'),
        downloadCrt: t('trustCertificate.downloadCrt'),
        stepsMacos: t('trustCertificate.stepsMacos'),
        stepsWindows: t('trustCertificate.stepsWindows'),
        stepsLinux: t('trustCertificate.stepsLinux'),
      }}
      fetchCertificate={fetchCertificate}
      renderError={(error) => <ActionFailure error={error} data-testid="trust-certificate-error" />}
    />
  );
}
