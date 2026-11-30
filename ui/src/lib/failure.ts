import { type ApiError, toApiError } from '@mustardseednetworks/auth-ui/errors';

/**
 * failureOf normalises whatever a failed action threw (a ConnectError carrying
 * the daemon's Msn-Error metadata, a fetch that never got a response, an
 * ApiError already in hand) into the fleet's ApiError; null when nothing
 * failed. It never stringifies the thrown value, which is how "[code]"
 * prefixes and "[object Object]" reached the screen.
 */
export function failureOf(error: unknown): ApiError | null {
  return error === null || error === undefined ? null : toApiError(error);
}

/**
 * failureMessage is the daemon's sentence for a failure read into a larger
 * message (a verdict, a refused layer). A failure with no response at all
 * takes the caller's localised wording for an unreachable daemon.
 */
export function failureMessage(error: unknown, unreachable: string): string {
  const failure = toApiError(error);
  return failure.code === 'network' ? unreachable : failure.message;
}
