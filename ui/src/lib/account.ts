import type { TotpEnrolment } from '@mustardseednetworks/auth-ui/setup';
import { AuthError, getSigned, sendSigned } from '@/lib/auth';
import { STEP_UP_HEADER, stepUp } from '@/lib/hostAction';

/**
 * The operator's authenticator app. Adding or removing it trades the password
 * for a step-up token first, so a stolen session cookie alone cannot change
 * the account's second factor; the confirmation carries no password because
 * the daemon binds it to the begin this session made. The password goes only
 * into the step-up request body and is kept nowhere.
 */
const TOTP_URL = '/api/v1/auth/totp';

function isTotpStatus(value: unknown): value is { enabled: boolean } {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof (value as { enabled?: unknown }).enabled === 'boolean'
  );
}

function isTotpEnrolment(value: unknown): value is TotpEnrolment {
  if (typeof value !== 'object' || value === null) return false;
  const { secret, uri } = value as { secret?: unknown; uri?: unknown };
  return typeof secret === 'string' && secret !== '' && typeof uri === 'string';
}

/** totpEnabled reports whether an authenticator app is enrolled. */
export async function totpEnabled(signal?: AbortSignal): Promise<boolean> {
  return (await getSigned(TOTP_URL, isTotpStatus, signal)).enabled;
}

/** beginTotp steps up with password and stages a new secret for this session. */
export async function beginTotp(password: string, signal?: AbortSignal): Promise<TotpEnrolment> {
  const token = await stepUp(password, signal);
  const response = await sendSigned(`${TOTP_URL}/begin`, {}, signal, {
    [STEP_UP_HEADER]: token,
  });
  const body: unknown = await response.json();
  if (!isTotpEnrolment(body)) {
    throw new AuthError({
      code: 'internal',
      message: 'The daemon answered the authenticator setup without a key.',
    });
  }
  return body;
}

/** confirmTotp saves the staged secret once code verifies against it. */
export async function confirmTotp(code: string, signal?: AbortSignal): Promise<void> {
  await sendSigned(`${TOTP_URL}/confirm`, { code }, signal);
}

/** removeTotp drops the authenticator app, with the password and a current code. */
export async function removeTotp(
  input: { password: string; code: string },
  signal?: AbortSignal,
): Promise<void> {
  const token = await stepUp(input.password, signal);
  await sendSigned(`${TOTP_URL}/remove`, { code: input.code }, signal, {
    [STEP_UP_HEADER]: token,
  });
}
