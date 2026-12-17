import { Button } from '@mustardseednetworks/ui-shared/Button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import { type CertificateFormat, downloadCertificate } from '@/lib/certificate';

/**
 * Trust this certificate: downloads trellisd's certificate for the computer
 * the browser runs on, whose operating system then installs it with the person
 * approving. Nothing runs on the daemon's host, so it needs no sudo and works
 * from a remote browser.
 */
export function TrustCertificate() {
  const { t } = useTranslation('common');
  const [busy, setBusy] = useState<CertificateFormat | null>(null);
  const [failure, setFailure] = useState<unknown>(null);
  // The certificate goes on the computer the browser runs on; lead with its form.
  const onMac = /Macintosh|Mac OS X/.test(navigator.userAgent);

  async function download(format: CertificateFormat) {
    setBusy(format);
    setFailure(null);
    try {
      await downloadCertificate(format);
    } catch (error) {
      setFailure(error);
    } finally {
      setBusy(null);
    }
  }

  return (
    <div className="flex flex-col gap-2" data-testid="trust-certificate">
      <p className="text-sm text-text-muted">{t('trustCertificate.what')}</p>
      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          size="sm"
          variant={onMac ? 'primary' : 'secondary'}
          loading={busy === 'macos'}
          disabled={busy !== null}
          onClick={() => void download('macos')}
          data-testid="trust-certificate-macos"
        >
          {t('trustCertificate.downloadMacos')}
        </Button>
        <Button
          type="button"
          size="sm"
          variant={onMac ? 'secondary' : 'primary'}
          loading={busy === 'crt'}
          disabled={busy !== null}
          onClick={() => void download('crt')}
          data-testid="trust-certificate-crt"
        >
          {t('trustCertificate.downloadCrt')}
        </Button>
      </div>
      <ul className="list-disc space-y-0.5 pl-5 text-xs text-text-muted">
        <li>{t('trustCertificate.stepsMacos')}</li>
        <li>{t('trustCertificate.stepsWindows')}</li>
        <li>{t('trustCertificate.stepsLinux')}</li>
      </ul>
      <ActionFailure error={failure} data-testid="trust-certificate-error" />
    </div>
  );
}
