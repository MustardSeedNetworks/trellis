import { type Timestamp, timestampDate } from '@bufbuild/protobuf/wkt';
import { useQuery } from '@tanstack/react-query';
import type { TFunction } from 'i18next';
import type { CSSProperties } from 'react';
import type {
  CombinedMap,
  CombinedMapAdapter,
  SurveyAdapter,
} from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';

type Translate = TFunction<['common', 'pages']>;

/** Marks a combined map among the surveys of a selector. */
export const MAP_OPTION = 'map:';

export const COMBINED_MAPS_KEY = ['combinedMaps'];

/** Every combined map, by name. */
export function useCombinedMaps() {
  return useQuery({
    queryKey: COMBINED_MAPS_KEY,
    queryFn: () => surveyClient.listCombinedMaps({}),
  });
}

/** The names of the maps that use a survey, or one floor of it. */
export function mapsUsing(maps: CombinedMap[], surveyId: string, floorId?: string): string[] {
  return maps
    .filter((map) =>
      map.walks.some(
        (walk) => walk.surveyId === surveyId && (floorId === undefined || walk.floorId === floorId),
      ),
    )
    .map((map) => map.name);
}

/** What an operator recognises an adapter by; undefined means not recorded. */
export function adapterName(adapter: SurveyAdapter | undefined, t: Translate): string {
  if (adapter === undefined) {
    return t('pages:combined.adapterUnrecorded');
  }
  const name = adapter.model || adapter.name;
  return adapter.mode === 'monitor' ? t('pages:combined.adapterMonitor', { name }) : name;
}

/** Numbered, because two units of one model have the same name. */
export function numberedAdapter(part: CombinedMapAdapter, index: number, t: Translate): string {
  return t('pages:combined.adapterNumbered', {
    number: index + 1,
    name: adapterName(part.adapter, t),
  });
}

/** The day a walk's last reading was taken. */
export function walkDate(at: Timestamp | undefined, locale: string): string {
  return at === undefined ? '—' : timestampDate(at).toLocaleDateString(locale);
}

const LINES = 'var(--color-hatch-line) 0 2px, var(--color-hatch-edge) 2px 4px, transparent 4px 9px';
const RISING = `repeating-linear-gradient(135deg, ${LINES})`;
const FALLING = `repeating-linear-gradient(45deg, ${LINES})`;

/**
 * The hatching the service draws over the places of the adapter at index
 * (core/survey `hatchOtherAdapters`): none for the main one, rising for the
 * second, falling for the third, both for any further one.
 */
export function hatching(index: number): CSSProperties {
  if (index === 0) {
    return {};
  }
  if (index === 1) {
    return { backgroundImage: RISING };
  }
  return { backgroundImage: index === 2 ? FALLING : `${RISING}, ${FALLING}` };
}
