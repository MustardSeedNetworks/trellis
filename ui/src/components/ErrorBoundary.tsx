import { ErrorBoundary as SharedErrorBoundary } from '@mustardseednetworks/ui-shared/ErrorBoundary';
import type { ErrorInfo, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';

// The console is the one place an operator reporting a defect can copy the
// error and its component stack from.
function logRenderError(error: Error, info: ErrorInfo): void {
  console.error('render error', error, info.componentStack);
}

/**
 * The whole app. It sits outside the router and the providers, so a render
 * error anywhere below lands here instead of on a white screen.
 */
export function ErrorBoundary({ children }: { children: ReactNode }) {
  const { t } = useTranslation('common');
  return (
    <SharedErrorBoundary
      labels={{
        title: t('errorBoundary.title'),
        description: t('errorBoundary.description'),
        reload: t('errorBoundary.reload'),
        home: t('errorBoundary.home'),
      }}
      homeHref="/"
      onError={logRenderError}
    >
      {children}
    </SharedErrorBoundary>
  );
}

/**
 * One page. The rail and header stay up; the caller keys it by path so the
 * error does not follow the operator to the next page.
 */
export function PageErrorBoundary({ children }: { children: ReactNode }) {
  const { t } = useTranslation('common');
  return (
    <SharedErrorBoundary
      variant="page"
      labels={{
        title: t('errorBoundary.pageTitle'),
        description: t('errorBoundary.pageDescription'),
        reload: t('errorBoundary.reload'),
        retry: t('errorBoundary.retry'),
      }}
      onError={logRenderError}
    >
      {children}
    </SharedErrorBoundary>
  );
}
