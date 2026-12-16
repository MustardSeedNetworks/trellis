import { responseToApiError } from '@mustardseednetworks/auth-ui/errors';
import { AuthError, DaemonUnreachableError } from '@/lib/auth';

/** The two forms the daemon's certificate downloads in. */
export type CertificateFormat = 'macos' | 'crt';

const CERTIFICATE_URL = '/certificate';

/**
 * downloadCertificate fetches the certificate trellisd serves, as a macOS
 * configuration profile or a .crt, and saves it in the browser under the name
 * the daemon gives it. The route is public: the warning it clears comes before
 * sign-in. A refusal (a certificate trellisd did not generate) rejects in the
 * fleet's error shape, so the page can show why.
 */
export async function downloadCertificate(format: CertificateFormat): Promise<void> {
  let response: Response;
  try {
    response = await fetch(`${CERTIFICATE_URL}?format=${format}`, { credentials: 'same-origin' });
  } catch {
    throw new DaemonUnreachableError();
  }
  if (!response.ok) {
    throw new AuthError(await responseToApiError(response));
  }
  const name = /filename="([^"]+)"/.exec(response.headers.get('Content-Disposition') ?? '')?.[1];
  const url = URL.createObjectURL(await response.blob());
  const link = document.createElement('a');
  link.href = url;
  link.download = name ?? `trellis.${format === 'macos' ? 'mobileconfig' : 'crt'}`;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
