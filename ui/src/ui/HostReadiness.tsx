import type { ReadinessCapability } from '@mustardseednetworks/auth-ui/readiness-panel';
import { ReadinessPanel } from '@mustardseednetworks/auth-ui/readiness-panel';
import { useQueryClient } from '@tanstack/react-query';
import { useId, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { createReadiness } from '@/lib/readiness';
import { setupCopy } from '@/pages/setupAdapter';

const id = (name: string) => `settings-readiness-${name}`;

const ids = {
  item: id('item'),
  approve: id('approve'),
  password: id('password'),
  approveSubmit: id('approve-submit'),
  recheck: id('recheck'),
  error: id('error'),
  retry: id('retry'),
};

/**
 * The host readiness report the setup wizard showed, kept in Settings so open
 * items can be finished later. Approving the stored capture adapter here
 * changes what the adapter list and the daemon facts show, so both reload.
 */
export function HostReadiness() {
  const { t } = useTranslation('pages');
  const { t: tc } = useTranslation('common');
  const titleId = useId();
  const queryClient = useQueryClient();
  const readiness = useMemo<ReadinessCapability>(() => {
    const report = createReadiness();
    return {
      load: report.load,
      async approve(target, password, signal) {
        await report.approve(target, password, signal);
        await Promise.all(
          [['capture-adapters'], ['daemon-config'], ['capture-capability']].map((queryKey) =>
            queryClient.invalidateQueries({ queryKey }),
          ),
        );
      },
    };
  }, [queryClient]);
  const copy = setupCopy(t);

  return (
    <section className="flex flex-col gap-2" aria-labelledby={titleId} data-testid="host-readiness">
      <h3 id={titleId} className="text-sm font-semibold">
        {copy.readiness.title}
      </h3>
      <ReadinessPanel
        readiness={readiness}
        copy={{
          ...copy.readiness,
          pending: tc('settings.readinessPending'),
          loading: copy.loading,
          retry: copy.retry,
          rateLimited: copy.rateLimited,
        }}
        ids={ids}
      />
    </section>
  );
}
