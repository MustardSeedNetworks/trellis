import { afterEach, describe, expect, it } from 'vitest';
import i18n from '@/i18n';
import type { Metric } from '@/lib/coverageLayers';
import { describeCoverage } from '@/lib/coverageVerdict';

afterEach(async () => {
  await i18n.changeLanguage('en');
});

function verdict(metric: Metric, unprovenCount = 0, deadZoneCount = 3) {
  return describeCoverage(
    {
      metric,
      metricLabel: metric,
      threshold: -75,
      unit: 'dBm',
      hasSurvey: true,
      unwalked: false,
      loading: false,
      error: null,
      coverage: {
        coverageScore: 60,
        deadZoneCount,
        unprovenCount,
        recommendations: [
          { finding: 'poor', zones: 0, upTo: 0 },
          { finding: 'severeZones', zones: 1, upTo: -85 },
          { finding: 'minorZones', zones: 2, above: -80, upTo: -75 },
        ],
      },
      sampleCount: 40,
    },
    i18n.getFixedT(null, ['common', 'pages']),
  );
}

const advice = (metric: Metric) => verdict(metric).recommendations;

describe('the coverage advice', () => {
  it('names the zones and their readings', () => {
    expect(advice('rssi')).toEqual([
      'Poor overall coverage. Add 2-3 additional access points in strategic locations.',
      'Found 1 severe dead zone with signal at or below -85 dBm, or none at all. Prioritize this area for immediate AP placement.',
      'Found 2 minor weak areas with signal between -80 and -75 dBm. Monitor these areas during peak usage times.',
    ]);
  });

  it('is written in the language of the page', async () => {
    await i18n.changeLanguage('es');
    expect(advice('rssi')).toEqual([
      'Cobertura general deficiente. Añada 2 o 3 puntos de acceso en lugares estratégicos.',
      'Se encontró 1 zona muerta grave con señal de -85 dBm o inferior, o sin señal alguna. Dé prioridad a esta zona para colocar un AP de inmediato.',
      'Se encontraron 2 zonas débiles leves con señal entre -80 y -75 dBm. Vigile estas zonas en las horas de mayor uso.',
    ]);
  });

  it('speaks of noise for the noise margin', () => {
    expect(advice('snr')[0]).toMatch(/^Poor signal-to-noise/);
  });

  it('says which points are not counted, and why', () => {
    expect(verdict('rssi', 2, 0).body).toMatch(/^At 2 points no network was heard/);
    expect(verdict('rssi', 1).body).toMatch(
      / At 1 point no network was heard, and it is not counted/,
    );
    expect(verdict('rssi').body).not.toMatch(/no network was heard/);
    expect(verdict('rssi', 0, 0).body).toBeUndefined();
  });
});
