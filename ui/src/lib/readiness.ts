import {
  type ApproveTarget,
  isReadinessReport,
  type ReadinessReport,
} from '@mustardseednetworks/auth-ui/readiness';
import type { ReadinessCapability } from '@mustardseednetworks/auth-ui/readiness-panel';
import { DaemonService, type PendingAdapterApproval } from '@/gen/trellis/daemon/v1/daemon_pb';
import { AuthError, getJSON, refreshSession } from '@/lib/auth';
import { daemonClient } from '@/lib/client';
import { approveCaptureAdapter, stepUp } from '@/lib/hostAction';

const READINESS_URL = '/api/v1/readiness';

/** The one approve item trellisd reports: a stored adapter choice waiting on approval. */
export const APPROVE_ADAPTER_PROCEDURE = `/${DaemonService.typeName}/${DaemonService.method.approveCaptureAdapter.name}`;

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

function refused(message: string, hint?: string): AuthError {
  return new AuthError({ code: 'precondition', message, hint });
}

/**
 * createReadiness is the readiness report and its one approval for the setup
 * wizard and Settings. The adapter waiting on approval is read with the report,
 * because the item the operator confirms names it; approving reads it again and
 * refuses if it changed, so the password approves exactly what was shown. The
 * approval itself is the one Settings makes: a step-up for the password, then
 * ApproveCaptureAdapter with that adapter and mode.
 */
export function createReadiness(): ReadinessCapability {
  let shown: PendingAdapterApproval | undefined;

  async function pending(signal: AbortSignal): Promise<PendingAdapterApproval | undefined> {
    return (await daemonClient.listCaptureAdapters({}, { signal })).pendingApproval;
  }

  return {
    async load(signal) {
      const report = await fetchReadiness(signal);
      const approves = report.items.some(
        (item) => item.state === 'approve' && item.action?.procedure === APPROVE_ADAPTER_PROCEDURE,
      );
      shown = approves ? await pending(signal) : undefined;
      return report;
    },
    async approve(target: ApproveTarget, password, signal) {
      if (target.procedure !== APPROVE_ADAPTER_PROCEDURE) {
        throw new AuthError({
          code: 'internal',
          message: `Trellis approves nothing through ${target.route ?? target.procedure}.`,
        });
      }
      const now = await pending(signal);
      if (shown === undefined || now?.name !== shown.name || now.mode !== shown.mode) {
        throw refused(
          'The adapter waiting for approval changed since this page loaded.',
          'Check again, then approve the adapter it shows.',
        );
      }
      await approveCaptureAdapter(await stepUp(password), now.name, now.mode);
    },
  };
}
