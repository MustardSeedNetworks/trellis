import { Button } from '@mustardseednetworks/ui-shared/Button';
import { useLocale } from '@mustardseednetworks/ui-shared/useLocale';
import { useQuery } from '@tanstack/react-query';
import type { TFunction } from 'i18next';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { CaptureCapabilityNotice } from '@/components/CaptureCapabilityNotice';
import { NeighbourTable } from '@/components/NeighbourTable';
import { Verdict } from '@/components/Verdict';
import type { ScannedNetwork } from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';
import { failureMessage } from '@/lib/failure';
import { bandLabel, formatSignal } from '@/lib/format';
import { scanAge } from '@/lib/scanAge';
import type { VerdictState } from '@/lib/verdictState';

/**
 * Live — what this host's radio can hear right now.
 *
 * Trellis's other four pages read a survey: a walk that was taken, stored, and
 * is being looked at afterwards. This one reads the airspace with nothing
 * recorded, which is the shape Wi-Fi *analysis* has (2026-09-03 decision: Seed
 * does analysis, Trellis does analysis and survey, survey primary). It is
 * secondary to Surveys in the rail for that reason.
 *
 * It polls rather than streams. There is one radio, a scan blocks in its driver
 * for seconds, and the driver serves its cache to anything that asks again
 * inside that window — so a stream would repeat itself at whatever rate a
 * client chose. Polling also makes the cost visible: the same adapter is what a
 * walk captures with, and `pollMs` is how often this page takes it. Hence the
 * pause control, which is not a preference — leaving this page open during a
 * walk puts every survey point behind a live poll.
 */
const pollMs = 5000;

/** SNR below this reads as a connection worth looking at rather than a healthy one. */
const weakSnrDb = 20;

/**
 * Signal below this is weak when the adapter measured no noise floor and SNR
 * cannot decide: the survey's own RSSI dead-zone default, not a second rule.
 */
const weakSignalDbm = -75;

/** Channel utilisation at or above this is congestion, not traffic. */
const busyChannelPercent = 60;

export function LivePage() {
  const { t } = useTranslation(['common', 'pages']);
  const locale = useLocale();
  const [polling, setPolling] = useState(true);
  // A second hand, running only while the page is paused. Paused, nothing else
  // re-renders — which is exactly when the reading on screen is ageing and the
  // page would otherwise go on presenting it as the airspace right now.
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (polling) {
      return;
    }
    setNow(Date.now());
    const tick = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(tick);
  }, [polling]);

  const scanQuery = useQuery({
    queryKey: ['scan'],
    queryFn: () => surveyClient.scan({}),
    refetchInterval: polling ? pollMs : false,
    // A scan is a measurement, not a cache: showing the last one as current
    // while a fresh one is in flight would make a stale reading look live.
    staleTime: 0,
    retry: false,
  });

  const age = polling ? undefined : scanAge(scanQuery.data?.scannedAt, now, pollMs, locale);
  const networks = scanQuery.data?.networks ?? [];
  const connected = networks.find((network) => network.associated);
  const rollup = describeAirspace(
    {
      loading: scanQuery.isPending,
      error: scanQuery.error,
      networks,
      connected,
    },
    t,
  );

  return (
    <div className="flex flex-col gap-4">
      <Verdict
        wide
        state={rollup.state}
        headline={rollup.headline}
        {...(rollup.body === undefined ? {} : { body: rollup.body })}
        {...(rollup.figures === undefined ? {} : { figures: rollup.figures })}
        actions={
          <Button onClick={() => setPolling((on) => !on)} data-testid="toggle-polling">
            {polling ? t('pages:live.pause') : t('pages:live.resume')}
          </Button>
        }
      />

      {age ? (
        <p
          className={`text-sm ${age.stale ? 'text-status-warning-strong' : 'text-text-secondary'}`}
          data-testid="scan-age"
          data-stale={age.stale}
        >
          {t('pages:live.pausedAge', { time: age.takenAt, count: age.seconds })}
        </p>
      ) : null}

      <CaptureCapabilityNotice />

      <NeighbourTable networks={networks} />
    </div>
  );
}

interface AirspaceState {
  loading: boolean;
  error: unknown;
  networks: ScannedNetwork[];
  connected: ScannedNetwork | undefined;
}

interface AirspaceRollup {
  state: VerdictState;
  headline: string;
  body?: string;
  figures?: { label: string; value: string }[];
}

/**
 * describeAirspace turns a scan into the sentence the page leads with.
 *
 * The reading is about the connection where there is one, because that is what
 * an operator standing in a bad spot is asking about. With no association there
 * is no connection to judge, so the rollup reports the airspace and stays
 * `unknown` — StatusRollup withholds figures in that state, which is right: a
 * count of neighbours is not a verdict on anything.
 */
function describeAirspace(
  { loading, error, networks, connected }: AirspaceState,
  t: TFunction<['common', 'pages']>,
): AirspaceRollup {
  if (error) {
    return {
      state: 'crit',
      headline: t('pages:live.scanFailed'),
      body: failureMessage(error, t('common:actionError.network')),
    };
  }
  if (loading) {
    return { state: 'unknown', headline: t('pages:live.scanning') };
  }
  if (!connected) {
    return {
      state: 'unknown',
      headline: t('pages:live.notAssociated'),
      body: t('pages:live.notAssociatedBody', { count: networks.length }),
    };
  }

  const figures = [
    { label: t('pages:live.columns.signal'), value: formatSignal(connected.signalDbm, 'dBm') },
    {
      label: t('pages:live.columns.snr'),
      value:
        connected.snrDb === undefined
          ? t('pages:live.notReported')
          : formatSignal(connected.snrDb, 'dB'),
    },
    {
      label: t('pages:live.columns.channel'),
      value: t('pages:live.channelCell', {
        channel: connected.channel,
        band: bandLabel(connected.frequencyMhz),
        width: connected.channelWidthMhz,
      }),
    },
    {
      label: t('pages:live.columns.utilization'),
      value:
        connected.channelUtilizationPercent === undefined
          ? t('pages:live.notReported')
          : `${connected.channelUtilizationPercent}%`,
    },
  ];
  const ssid = connected.ssid || t('common:labels.hiddenNetwork');

  // SNR is what decides this, not signal: a strong signal on a noisy channel
  // performs worse than a weaker one in quiet air, and the derived margin is
  // the number that says which of those an operator is standing in. Where the
  // adapter measured no noise floor there is no margin to judge, so signal
  // decides and the verdict says the margin is unknown (#600).
  const snr = connected.snrDb;
  if (snr === undefined && connected.signalDbm < weakSignalDbm) {
    return {
      state: 'warn',
      headline: t('pages:live.weakSignal', { ssid, signal: connected.signalDbm }),
      body: t('pages:live.weakSignalBody'),
      figures,
    };
  }
  if (snr !== undefined && snr < weakSnrDb) {
    return {
      state: 'warn',
      headline: t('pages:live.weakLink', { ssid, snr }),
      body: t('pages:live.weakLinkBody'),
      figures,
    };
  }
  if (
    connected.channelUtilizationPercent !== undefined &&
    connected.channelUtilizationPercent >= busyChannelPercent
  ) {
    return {
      state: 'warn',
      headline: t('pages:live.busyChannel', {
        ssid,
        percent: connected.channelUtilizationPercent,
      }),
      body: t('pages:live.busyChannelBody'),
      figures,
    };
  }
  if (snr === undefined) {
    return {
      state: 'ok',
      headline: t('pages:live.healthyUnmeasured', { ssid, signal: connected.signalDbm }),
      body: t('pages:live.healthyUnmeasuredBody', { count: networks.length }),
      figures,
    };
  }
  return {
    state: 'ok',
    headline: t('pages:live.healthy', { ssid, snr }),
    body: t('pages:live.healthyBody', { count: networks.length }),
    figures,
  };
}
