import { type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';
import { ProductMark } from '@/ui/ProductMark';

/**
 * The frame the setup, sign-in and recovery screens share.
 *
 * It is deliberately the whole viewport rather than a modal over the app: there
 * is nothing behind it to look at, and a survey tool that appeared to be
 * loading data it cannot read would be worse than one that says what it wants.
 *
 * With a title it is a panel around the content. Without one the content is a
 * shared screen that brings its own card and heading (sign-in, recovery), and
 * the frame adds only the product's name above it.
 */
export function AuthFrame({
  testId,
  title,
  className = 'max-w-sm',
  children,
}: {
  testId?: string;
  title?: string;
  /** The panel's width. */
  className?: string;
  children: ReactNode;
}) {
  const { t } = useTranslation('pages');
  const headingId = useId();

  const brand = (
    <div className="flex items-center gap-3">
      <ProductMark />
      <div className="min-w-0">
        {/* allow-hardcoded: product name, not copy. */}
        <h1 className="text-xl font-extrabold tracking-tight">Trellis</h1>
        <p className="text-sm text-text-secondary">{t('login.tagline')}</p>
      </div>
    </div>
  );

  return (
    <div className="flex min-h-screen items-center justify-center bg-surface-base px-4 py-6 text-text-primary">
      {title === undefined ? (
        <div className={`flex w-full flex-col gap-6 ${className}`} data-testid={testId}>
          {brand}
          {children}
        </div>
      ) : (
        <section
          className={`panel w-full p-6 ${className}`}
          data-testid={testId}
          aria-labelledby={headingId}
        >
          {brand}
          <h2 id={headingId} className="mt-6 text-lg font-semibold">
            {title}
          </h2>
          {children}
        </section>
      )}
    </div>
  );
}
