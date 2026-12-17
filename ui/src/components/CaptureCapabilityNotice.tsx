import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { surveyClient } from '@/lib/client';

/**
 * CaptureCapabilityNotice — what this host can measure, said before an operator
 * sets out rather than after a walk fails.
 *
 * The daemon has always known: it logs "no Wi-Fi capture backend on this host"
 * at startup and carries on serving a UI that offers to walk a floor. On a
 * packaged install nobody reads that log, so the first sign was a capture that
 * returned an error — after the operator had already picked a spot and stood in
 * it. This reads the capability once and says it in the pages where a walk
 * starts.
 *
 * It is a warning, not an error. A host with no radio browses surveys,
 * imports other tools' captures, analyses them and produces reports; saying
 * "unavailable" without saying that would read as "this machine cannot use
 * Trellis", which is false.
 */
export function useCaptureCapability() {
  return useQuery({
    queryKey: ['capture-capability'],
    queryFn: () => surveyClient.getCaptureCapability({}),
    // The daemon revises this once after each readiness scan: at start, and
    // when the adapter is changed in Settings, which also invalidates it. The
    // verdict that scan reaches seconds later is picked up on the next mount,
    // without polling for a fact that otherwise does not move.
    staleTime: 60_000,
  });
}

export function CaptureCapabilityNotice() {
  const { t } = useTranslation(['pages']);
  const { data } = useCaptureCapability();

  if (!data || data.available) {
    return null;
  }

  return (
    <div data-testid="capture-unavailable">
      <Alert tone="warning" title={t('pages:capture.unavailable')}>
        <p>{data.reason}</p>
        {data.remedy ? <p className="mt-1">{data.remedy}</p> : null}
        <p className="mt-1">{t('pages:capture.stillUsable')}</p>
      </Alert>
    </div>
  );
}
