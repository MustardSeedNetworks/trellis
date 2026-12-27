import enRefusals from '@locales/en/refusals.json';
import { type ApiError, toApiError } from '@mustardseednetworks/auth-ui/errors';
import i18n from '@/i18n';

function isRefusal(code: string): code is keyof typeof enRefusals {
  return Object.hasOwn(enRefusals, code);
}

/** Whether values holds everything the text of code names. */
function fills(code: keyof typeof enRefusals, values: Record<string, unknown>): boolean {
  const { message, hint } = enRefusals[code];
  return [...`${message}${hint}`.matchAll(/\{\{(\w+)\}\}/g)].every(
    ([, name = '']) => values[name] !== undefined,
  );
}

/**
 * The daemon's failure in the page's language. One without a text code, with a
 * code this page does not know or without a value its text names keeps the
 * daemon's own words.
 */
export function inPageLanguage(failure: ApiError, language: string = i18n.language): ApiError {
  if (!failure.text || !isRefusal(failure.text.code)) {
    return failure;
  }
  const { code, values = {} } = failure.text;
  if (!fills(code, values)) {
    return failure;
  }
  const options = { ...values, lng: language };
  return {
    ...failure,
    message: i18n.t(`refusals:${code}.message`, options),
    hint: i18n.t(`refusals:${code}.hint`, options),
  };
}

/**
 * refusalMessage is the text of a code that the daemon sends on its own; null
 * for one this page does not know, or without a value the text names.
 */
export function refusalMessage(
  code: string,
  values: Record<string, unknown>,
  language: string,
): string | null {
  return isRefusal(code) && fills(code, values)
    ? i18n.t(`refusals:${code}.message`, { ...values, lng: language })
    : null;
}

/**
 * reasonText is why a walk stopped or waits, or a stored point failed: the code of a
 * refusal in the page's language. A point stored before 0.36.0 has a text in place of
 * the code, which stays as it is.
 */
export function reasonText(
  { code, values = {} }: { code: string; values?: Record<string, string> },
  language: string,
): Pick<ApiError, 'message' | 'hint'> {
  const { message, hint } = inPageLanguage(
    { code: 'unavailable', message: code, text: { code, values } },
    language,
  );
  return { message, hint };
}

/**
 * failureOf normalises whatever a failed action threw (a ConnectError carrying
 * the daemon's Msn-Error metadata, a fetch that never got a response, an
 * ApiError already in hand) into the fleet's ApiError; null when nothing
 * failed. It never stringifies the thrown value, which is how "[code]"
 * prefixes and "[object Object]" reached the screen.
 *
 * A component that shows the text passes the language it renders in, or the
 * React compiler reuses the words of the last one.
 */
export function failureOf(error: unknown, language: string = i18n.language): ApiError | null {
  return error === null || error === undefined ? null : inPageLanguage(toApiError(error), language);
}

/**
 * failureMessage is the daemon's sentence for a failure read into a larger
 * message (a verdict, a refused layer). A failure with no response at all
 * takes the caller's localised wording for an unreachable daemon, which also
 * makes the compiler ask again when the language changes.
 */
export function failureMessage(error: unknown, unreachable: string): string {
  const failure = inPageLanguage(toApiError(error), i18n.language);
  return failure.code === 'network' ? unreachable : failure.message;
}
