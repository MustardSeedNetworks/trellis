import { isReadinessReport, type ReadinessReport } from '@mustardseednetworks/auth-ui/readiness';
import { AuthError, getJSON, refreshSession } from '@/lib/auth';

const READINESS_URL = '/api/v1/readiness';

/**
 * fetchReadiness reads what this host still needs before it can survey. The
 * route takes the session cookie, so a read that outlived the fifteen-minute
 * access token renews the session once and reads again, as RPCs do.
 */
export async function fetchReadiness(signal?: AbortSignal): Promise<ReadinessReport> {
  try {
    return await getJSON(READINESS_URL, isReadinessReport, signal);
  } catch (error) {
    if (!(error instanceof AuthError && error.status === 401) || !(await refreshSession())) {
      throw error;
    }
    return getJSON(READINESS_URL, isReadinessReport, signal);
  }
}
