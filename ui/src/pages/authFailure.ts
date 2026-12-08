import type { ApiError } from '@mustardseednetworks/auth-ui/errors';
import { useTranslation } from 'react-i18next';
import { AuthError } from '@/lib/auth';

/** A failure the forms catch before asking the daemon. */
export type LocalFailure = 'empty' | 'mismatch';

/**
 * useLocalFailure words a failure caught before the daemon is asked in the
 * shape the daemon's own refusals arrive in, so a form shows both the same way.
 *
 * Each message comes from its own literal t() call: a template key is
 * invisible to extraction, which then reports the strings as unused.
 */
export function useLocalFailure(): (failure: LocalFailure) => ApiError {
  const { t } = useTranslation('pages');

  return (failure) => ({
    code: 'invalid_input',
    message: failure === 'empty' ? t('auth.errors.empty') : t('auth.errors.mismatch'),
  });
}

/**
 * useSignInFailure words the daemon's refusals of a sign-in in the operator's
 * language. The daemon's sentences are English; a refusal is told apart by its
 * code, never by its text, and the request ID and retry delay it carried stay.
 * Every other failure, and one the daemon did not answer, passes through.
 */
export function useSignInFailure(): (error: unknown) => unknown {
  const { t } = useTranslation('pages');

  return (error) => {
    if (!(error instanceof AuthError) || error.status === undefined) {
      return error;
    }
    const worded = (message: string, hint: string): ApiError => ({ ...error, message, hint });
    switch (error.code) {
      case 'unauthenticated':
        return worded(t('login.errors.credentials'), t('login.errors.credentialsHint'));
      case 'rate_limited':
        return worded(t('login.errors.rateLimited'), t('login.errors.rateLimitedHint'));
      case 'invalid_input':
        return worded(t('login.errors.badRequest'), t('login.errors.badRequestHint'));
      case 'internal':
        return worded(t('login.errors.fault'), t('login.errors.faultHint'));
      default:
        return error;
    }
  };
}
