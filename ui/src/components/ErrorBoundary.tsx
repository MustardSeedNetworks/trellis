import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import {
  type ErrorFallbackProps,
  ErrorBoundary as SharedErrorBoundary,
} from '@mustardseednetworks/ui-shared/ErrorBoundary';
import { PageLoadError } from '@mustardseednetworks/ui-shared/lazyPage';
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
 * A page whose code will not load is a tab from before an update, not a page
 * bug: retrying in place cannot help, reloading does.
 */
function UpdatedNotice({ reload }: { reload: () => void }) {
  const { t } = useTranslation('common');
  return (
    <Alert
      tone="error"
      title={t('errorBoundary.updatedTitle')}
      data-testid="page-load-error"
      action={
        <Button size="sm" onClick={reload} data-testid="page-load-reload">
          {t('errorBoundary.reload')}
        </Button>
      }
    >
      {t('errorBoundary.updatedDescription')}
    </Alert>
  );
}

function updatedFallback({ error, reload }: ErrorFallbackProps): ReactNode {
  return error instanceof PageLoadError ? <UpdatedNotice reload={reload} /> : null;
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
      fallback={updatedFallback}
    >
      {children}
    </SharedErrorBoundary>
  );
}
