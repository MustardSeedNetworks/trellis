import { responseToApiError } from '@mustardseednetworks/auth-ui/errors';
import { SIBLINGS_PATH } from '@mustardseednetworks/ui-shared/AppSwitcher';
import { AuthError, DaemonUnreachableError } from '@/lib/auth';

/**
 * loadSiblings asks the daemon which other Mustard Seed apps run on this host,
 * for the rail's app switcher. It is a read behind the session cookie, so it
 * carries no CSRF token.
 */
export async function loadSiblings(): Promise<unknown> {
  let response: Response;
  try {
    response = await fetch(SIBLINGS_PATH, { credentials: 'same-origin' });
  } catch {
    throw new DaemonUnreachableError();
  }
  if (!response.ok) {
    throw new AuthError(await responseToApiError(response));
  }
  return response.json();
}
