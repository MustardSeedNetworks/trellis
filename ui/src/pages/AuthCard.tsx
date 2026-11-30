import { type FormEvent, type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';
import { ProductMark } from '@/ui/ProductMark';

/**
 * The frame the setup, sign-in and recovery forms share.
 *
 * It is deliberately the whole viewport rather than a modal over the app: there
 * is nothing behind it to look at, and a survey tool that appeared to be
 * loading data it cannot read would be worse than one that says what it wants.
 */
export function AuthCard({
  testId,
  title,
  subtitle,
  onSubmit,
  children,
}: {
  testId: string;
  title: string;
  subtitle: ReactNode;
  onSubmit: (event: FormEvent) => void;
  children: ReactNode;
}) {
  const { t } = useTranslation('pages');
  const headingId = useId();

  return (
    <div className="flex min-h-screen items-center justify-center bg-surface-base px-4 py-6 text-text-primary">
      <form
        onSubmit={onSubmit}
        className="panel w-full max-w-sm p-6"
        data-testid={testId}
        aria-labelledby={headingId}
      >
        <div className="flex items-center gap-3">
          <ProductMark />
          <div className="min-w-0">
            {/* allow-hardcoded: product name, not copy. */}
            <h1 className="text-xl font-extrabold tracking-tight">Trellis</h1>
            <p className="text-sm text-text-secondary">{t('login.tagline')}</p>
          </div>
        </div>

        <h2 id={headingId} className="mt-6 text-lg font-semibold">
          {title}
        </h2>
        <div className="mt-1 text-sm text-text-secondary">{subtitle}</div>
        {children}
      </form>
    </div>
  );
}

/** A host path the operator must find, shown so it can be selected and copied. */
export function HostPath({ path, testId }: { path: string; testId: string }) {
  return (
    <code
      className="mt-2 block break-all rounded bg-surface-sunken px-2 py-1 font-mono text-xs text-text-primary select-all"
      data-testid={testId}
    >
      {path}
    </code>
  );
}
