import { responseToApiError } from '@mustardseednetworks/auth-ui/errors';
import type {
  CertificateFile,
  CertificateFormat,
} from '@mustardseednetworks/ui-shared/TrustCertificate';
import { AuthError, DaemonUnreachableError } from '@/lib/auth';

const CERTIFICATE_URL = '/certificate';

/**
 * fetchCertificate fetches the certificate trellisd serves, as a macOS
 * configuration profile or a .crt, under the name the daemon gives it. The
 * route is public: the warning it clears comes before sign-in. A refusal (a
 * certificate trellisd did not generate) rejects in the fleet's error shape,
 * so the page can show why.
 */
export async function fetchCertificate(format: CertificateFormat): Promise<CertificateFile> {
  let response: Response;
  try {
    response = await fetch(`${CERTIFICATE_URL}?format=${format}`, { credentials: 'same-origin' });
  } catch {
    throw new DaemonUnreachableError();
  }
  if (!response.ok) {
    throw new AuthError(await responseToApiError(response));
  }
  const filename =
    /filename="([^"]+)"/.exec(response.headers.get('Content-Disposition') ?? '')?.[1] ??
    `trellis.${format === 'macos' ? 'mobileconfig' : 'crt'}`;
  return { blob: await response.blob(), filename };
}
