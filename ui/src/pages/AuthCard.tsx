import type { HostStep } from '@mustardseednetworks/auth-ui/hoststep';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { type FormEvent, type ReactNode, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ProductMark } from '@/ui/ProductMark';

/**
 * The frame the setup, sign-in and recovery screens share.
 *
 * It is deliberately the whole viewport rather than a modal over the app: there
 * is nothing behind it to look at, and a survey tool that appeared to be
 * loading data it cannot read would be worse than one that says what it wants.
 */
export function AuthFrame({
  testId,
  title,
  className = 'max-w-sm',
  children,
}: {
  testId?: string;
  title: string;
  /** The panel's width. */
  className?: string;
  children: ReactNode;
}) {
  const { t } = useTranslation('pages');
  const headingId = useId();

  return (
    <div className="flex min-h-screen items-center justify-center bg-surface-base px-4 py-6 text-text-primary">
      <section
        className={`panel w-full p-6 ${className}`}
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
        {children}
      </section>
    </div>
  );
}

/** AuthCard is the frame around one form: sign-in or recovery. */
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
  return (
    <AuthFrame title={title}>
      <form onSubmit={onSubmit} data-testid={testId} aria-label={title}>
        <div className="mt-1 text-sm text-text-secondary">{subtitle}</div>
        {children}
      </form>
    </AuthFrame>
  );
}

/**
 * A step only an administrator on the daemon's host can take: where to run
 * the command, then the exact command for that host, selectable and with a
 * Copy button. Where the clipboard is missing or refuses, the text can still be
 * selected by hand. A daemon that named no step leaves nothing to show.
 */
export function HostCommand({ step, testId }: { step: HostStep | null; testId: string }) {
  const { t } = useTranslation('pages');
  const [copied, setCopied] = useState(false);
  if (!step) return null;
  const copy = () => {
    navigator.clipboard?.writeText(step.command).then(
      () => setCopied(true),
      () => undefined,
    );
  };
  return (
    <div className="mt-2">
      <p data-testid={`${testId}-shell`}>
        {step.shell === 'powershell-admin'
          ? t('auth.hostCommand.powershell')
          : t('auth.hostCommand.terminal')}
      </p>
      <div className="mt-1 flex min-w-0 items-center gap-2 rounded bg-surface-sunken px-2 py-1">
        <code
          className="min-w-0 flex-1 break-all font-mono text-xs text-text-primary select-all"
          data-testid={testId}
        >
          {step.command}
        </code>
        <Button
          type="button"
          size="sm"
          variant="ghost"
          onClick={copy}
          data-testid={`${testId}-copy`}
        >
          {copied ? t('auth.hostCommand.copied') : t('auth.hostCommand.copy')}
        </Button>
      </div>
    </div>
  );
}
