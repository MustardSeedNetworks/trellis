import { ConnectError } from '@connectrpc/connect';
import { startedAtFrom, waitForRestart } from '@mustardseednetworks/auth-ui/restart';
import { isStepUpGrant } from '@mustardseednetworks/auth-ui/stepup';
import { AuthError, DaemonUnreachableError, sendSigned } from '@/lib/auth';
import { daemonClient } from '@/lib/client';

/**
 * Actions that change the computer trellisd runs on rather than survey data
 * (msn-owner-decisions §29). Each needs the operator's password again: it is
 * traded at /api/v1/auth/step-up for one token, good for one action within five
 * minutes, which the action carries in this header. Neither request is
 * retried once it reached its handler: a retried password check counts as
 * another failure toward the sign-in lock, and a retried action presents a
 * token already spent. A request refused for want of a live session never got
 * there, so it is sent again on the renewed one.
 */
export const STEP_UP_HEADER = 'X-Trellis-Step-Up';

const STEP_UP_URL = '/api/v1/auth/step-up';
const VERSION_URL = '/__version';

/** stepUp trades the password for a token for one host action. */
export async function stepUp(password: string, signal?: AbortSignal): Promise<string> {
  const response = await sendSigned(STEP_UP_URL, { password }, signal);
  const body: unknown = await response.json();
  if (!isStepUpGrant(body)) {
    throw new AuthError({
      code: 'internal',
      message: 'The daemon answered the confirmation without a token.',
    });
  }
  return body.token;
}

/**
 * restartTrellis asks the daemon to restart, confirmed by token, and resolves
 * once the restarted daemon answers /__version. Every session ends with the
 * old run, so the caller then sends the operator to sign in.
 *
 * The run it waits out is read from /__version first rather than from the
 * restart's answer: the restart closes the connection that answer rides on,
 * and a browser can lose it (WebKit reports "Load failed"). A call that got no
 * response is therefore the restart under way; only an answer is a refusal.
 */
export async function restartTrellis(token: string, signal: AbortSignal): Promise<void> {
  const probe = (probeSignal: AbortSignal) =>
    fetch(VERSION_URL, { cache: 'no-store', signal: probeSignal });
  let current: Response;
  try {
    current = await probe(signal);
  } catch {
    throw new DaemonUnreachableError();
  }
  const before = await startedAtFrom(current);
  if (before === null) {
    throw new AuthError({
      code: 'internal',
      message: 'The daemon did not report when its current run started.',
    });
  }
  try {
    await daemonClient.restartDaemon({}, { headers: { [STEP_UP_HEADER]: token }, signal });
  } catch (error) {
    if (!(error instanceof ConnectError && error.cause instanceof TypeError)) throw error;
  }
  await waitForRestart({ since: before, probe, signal });
}

/**
 * approveCaptureAdapter approves an adapter in a mode, confirmed by token, and
 * surveys with it. The daemon answers with the adapter list as it now stands.
 */
export function approveCaptureAdapter(token: string, name: string, mode: string) {
  return daemonClient.approveCaptureAdapter(
    { name, mode },
    { headers: { [STEP_UP_HEADER]: token } },
  );
}

/**
 * withdrawCaptureAdapterApproval withdraws an adapter's approval, confirmed by
 * token. The daemon answers with the adapter list as it now stands, back on the
 * auto-detected adapter if the withdrawn one was in use.
 */
export function withdrawCaptureAdapterApproval(token: string, name: string) {
  return daemonClient.withdrawCaptureAdapterApproval(
    { name },
    { headers: { [STEP_UP_HEADER]: token } },
  );
}

/** setUpdateMode saves the update mode, confirmed by token. */
export function setUpdateMode(token: string, mode: string) {
  return daemonClient.setUpdateMode({ mode }, { headers: { [STEP_UP_HEADER]: token } });
}

/**
 * requestUpdateInstall asks the update trigger to install the newest release,
 * confirmed by token. It waits for a walk in progress to end.
 */
export function requestUpdateInstall(token: string) {
  return daemonClient.requestUpdateInstall({}, { headers: { [STEP_UP_HEADER]: token } });
}

/** requestUpdateRollback asks the update trigger to go back to `version`, the one shown. */
export function requestUpdateRollback(token: string, version: string) {
  return daemonClient.requestUpdateRollback({ version }, { headers: { [STEP_UP_HEADER]: token } });
}
