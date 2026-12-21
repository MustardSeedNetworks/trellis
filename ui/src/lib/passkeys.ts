import type { PasskeyEntry } from '@mustardseednetworks/auth-ui/account';
import {
  AuthError,
  currentPasskeyOrigin,
  getJSON,
  sendAnonymous,
  sendSigned,
  signInWith,
} from '@/lib/auth';
import { STEP_UP_HEADER, stepUp } from '@/lib/hostAction';

/**
 * The operator's passkeys. A passkey signs in on its own, instead of the
 * password; the authenticator app stays the only second factor. Adding or
 * removing one trades the password for a step-up token first, so a stolen
 * session cookie alone cannot change the ways in. Passkeys work on one origin,
 * the one the daemon names; a page opened at another (an IP address, another
 * name) offers none and says where they work.
 */
const PASSKEYS_URL = '/api/v1/auth/passkeys';
const LOGIN_PASSKEY_URL = '/api/v1/auth/login/passkey';

/** Where this page stands with passkeys. */
export type PasskeyAvailability =
  | { state: 'here' }
  | { state: 'off' }
  | { state: 'elsewhere'; origin: string };

/** passkeyAvailability compares the daemon's passkey origin with this page's. */
export function passkeyAvailability(
  pageOrigin: string = window.location.origin,
): PasskeyAvailability {
  const origin = currentPasskeyOrigin();
  if (origin === '') return { state: 'off' };
  let canonical: string;
  try {
    canonical = new URL(origin).origin;
  } catch {
    return { state: 'off' };
  }
  return canonical === pageOrigin ? { state: 'here' } : { state: 'elsewhere', origin: canonical };
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function isEntry(value: unknown): value is PasskeyEntry {
  return (
    isObject(value) &&
    typeof value.id === 'string' &&
    typeof value.name === 'string' &&
    typeof value.createdAt === 'string' &&
    (value.lastUsedAt === undefined || typeof value.lastUsedAt === 'string')
  );
}

function isEntryList(value: unknown): value is PasskeyEntry[] {
  return Array.isArray(value) && value.every(isEntry);
}

function hasChallenge(value: unknown): boolean {
  return isObject(value) && typeof value.challenge === 'string' && value.challenge !== '';
}

function malformed(what: string): AuthError {
  return new AuthError({
    code: 'internal',
    message: `The daemon answered the ${what} without a challenge.`,
  });
}

/** listPasskeys returns the account's passkeys. */
export function listPasskeys(signal?: AbortSignal): Promise<readonly PasskeyEntry[]> {
  return getJSON(PASSKEYS_URL, isEntryList, signal);
}

/** beginPasskey steps up with password and starts adding a passkey. */
export async function beginPasskey(
  password: string,
  signal?: AbortSignal,
): Promise<PublicKeyCredentialCreationOptionsJSON> {
  const token = await stepUp(password, signal);
  const response = await sendSigned(`${PASSKEYS_URL}/begin`, {}, signal, {
    [STEP_UP_HEADER]: token,
  });
  const body: unknown = await response.json();
  if (!hasChallenge(body)) throw malformed('passkey setup');
  return body as PublicKeyCredentialCreationOptionsJSON;
}

/** finishPasskey saves the credential the browser created, under name. */
export async function finishPasskey(
  credential: RegistrationResponseJSON,
  name: string,
  signal?: AbortSignal,
): Promise<void> {
  await sendSigned(`${PASSKEYS_URL}/finish`, { name, credential }, signal);
}

/** renamePasskey changes a passkey's name. */
export async function renamePasskey(id: string, name: string, signal?: AbortSignal): Promise<void> {
  await sendSigned(`${PASSKEYS_URL}/${encodeURIComponent(id)}`, { name }, signal, {}, 'PATCH');
}

/** removePasskey deletes a passkey, with the password. */
export async function removePasskey(
  id: string,
  password: string,
  signal?: AbortSignal,
): Promise<void> {
  const token = await stepUp(password, signal);
  await sendSigned(
    `${PASSKEYS_URL}/${encodeURIComponent(id)}`,
    {},
    signal,
    { [STEP_UP_HEADER]: token },
    'DELETE',
  );
}

/** beginPasskeySignIn starts a username-free sign-in. */
export async function beginPasskeySignIn(
  signal?: AbortSignal,
): Promise<PublicKeyCredentialRequestOptionsJSON> {
  const body = await sendAnonymous(`${LOGIN_PASSKEY_URL}/begin`, {}, signal);
  if (!hasChallenge(body)) throw malformed('passkey sign-in');
  return body as PublicKeyCredentialRequestOptionsJSON;
}

/** finishPasskeySignIn verifies the assertion and keeps the session it opens. */
export async function finishPasskeySignIn(
  credential: AuthenticationResponseJSON,
  signal?: AbortSignal,
): Promise<void> {
  await signInWith(`${LOGIN_PASSKEY_URL}/finish`, credential, signal);
}
