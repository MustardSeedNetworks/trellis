import { ActionError } from '@mustardseednetworks/ui-shared/ActionError';
import { useTranslation } from 'react-i18next';
import { failureOf } from '@/lib/failure';

interface ActionFailureProps {
  /** What the action threw, or null while it has not failed. */
  error: unknown;
  /**
   * Words the daemon's message as this action's failure ("The report was not
   * generated: …"). The daemon's sentence says why; this says what.
   */
  phrase?: (message: string) => string;
  onRetry?: () => void;
  className?: string;
  'data-testid'?: string;
}

/**
 * ActionFailure is why an action failed, shown inline beside it: the
 * daemon's sentence, its next step and the request ID that finds the cause in
 * the daemon's log (roots ADR 0006). It stays until the action runs
 * again; it is never a toast.
 *
 * A failure with no response at all is worded here rather than by roots,
 * so it names the daemon in the operator's language. A refusal the daemon gives
 * a code for is worded by that code.
 */
export function ActionFailure({
  error,
  phrase,
  onRetry,
  className,
  'data-testid': testId,
}: ActionFailureProps) {
  const { t, i18n } = useTranslation('common');
  const failure = failureOf(error, i18n.language);
  if (failure === null) {
    return null;
  }
  const shown =
    failure.code === 'network'
      ? { ...failure, message: t('actionError.network'), hint: t('actionError.networkHint') }
      : failure;
  const value = phrase ? { ...shown, message: phrase(shown.message) } : shown;
  const retry = onRetry ? { onRetry, retryLabel: t('actionError.retry') } : {};

  return (
    <ActionError
      error={value}
      hintLabel={t('actionError.nextStep')}
      requestIdLabel={t('actionError.requestId')}
      copyLabel={t('actionError.copy')}
      copiedLabel={t('actionError.copied')}
      copyFailedLabel={t('actionError.copyFailed')}
      className={className}
      data-testid={testId}
      {...retry}
    />
  );
}
