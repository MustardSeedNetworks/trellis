import { useTranslation } from 'react-i18next';
import { AuthError, type AuthFailure } from '@/lib/auth';

/** A refusal the forms show: the daemon's reasons plus the two caught locally. */
export type FormFailure = AuthFailure | 'empty' | 'mismatch';

/**
 * Each failure's message comes from its own literal t() call.
 *
 * A template key (t(`auth.errors.${failure}`)) reads better and is invisible
 * to extraction, which then reports the strings as unused and deletes them. A
 * lookup table of key strings is invisible the same way: the gate scans for
 * t() calls, not for constants that happen to hold key names.
 */
export function useFailureMessage(): (failure: FormFailure) => string {
  const { t } = useTranslation('pages');

  return (failure) => {
    switch (failure) {
      case 'invalid':
        return t('auth.errors.invalid');
      case 'rateLimited':
        return t('auth.errors.rateLimited');
      case 'unavailable':
        return t('auth.errors.unavailable');
      case 'empty':
        return t('auth.errors.empty');
      case 'mismatch':
        return t('auth.errors.mismatch');
      case 'setupCode':
        return t('auth.errors.setupCode');
      case 'setupCodeExpired':
        return t('auth.errors.setupCodeExpired');
      case 'claimed':
        return t('auth.errors.claimed');
      case 'username':
        return t('auth.errors.username');
      case 'tooShort':
        return t('auth.errors.tooShort');
      case 'tooLong':
        return t('auth.errors.tooLong');
      case 'tooWeak':
        return t('auth.errors.tooWeak');
      case 'recoveryToken':
        return t('auth.errors.recoveryToken');
    }
  };
}

/** asFailure reads an AuthError's reason; anything else is an unreachable daemon. */
export function asFailure(error: unknown): FormFailure {
  return error instanceof AuthError ? error.reason : 'unavailable';
}
