/**
 * Trellis navigation, grouped as the rail renders it.
 *
 * The route list comes from the product's own scope — survey capture, the
 * analyses run over a survey, and what leaves the tool — rather than from a
 * copy of another product's groups. Sibling products keep their own file for
 * the same reason; the shell is shared, the map of a product is not.
 *
 * Every item here routes to a page that exists, and the registry test enforces
 * it in both directions. The rail was once used to agree the shape of the
 * product, listing Floors, Interference and Capacity ahead of any page behind
 * them — but a rail entry is a claim about what the product does, and a
 * pre-alpha that advertises three analyses it cannot run reads as broken
 * rather than as early. The roadmap says what is coming; docs/06-ROADMAP.md is
 * where it says it.
 *
 * Import is not a destination: it is one way to make a survey, so it is an
 * action on Surveys rather than a rail entry of its own.
 *
 * Exports was removed for a related reason: exporting a survey is not
 * something the product does, and listing it promised a page that was never
 * coming.
 *
 * Reports came back. It was taken off the rail on the reasoning that a report
 * belongs to the survey it describes — true of *generating* one, which is
 * still a button in the survey's detail. What that reasoning missed is that
 * the engine reads five options the API hardcoded, including the company name
 * printed on the cover. Those choices need somewhere to live, and one button
 * has no room for them.
 */

import type { AppNavGroup } from '@mustardseednetworks/ui-shared/AppNav';
import { productIcons } from '@mustardseednetworks/ui-shared/productIcons';
import { Radar, Signal, Waypoints } from 'lucide-react';
import { useTranslation } from 'react-i18next';

/**
 * A hook rather than a constant because the labels are translated; resolving
 * them at module load would freeze the language chosen on first render. Keys
 * are literal so the key checker can see them. A group's label is also the
 * kicker over each of its pages; this one has none.
 */
export function useNavGroups(): AppNavGroup[] {
  const { t } = useTranslation('common');

  return [
    {
      id: 'surveys',
      label: '',
      items: [
        { label: t('nav.surveys'), path: '/', icon: Waypoints },
        { label: t('nav.coverage'), path: '/coverage', icon: Signal },
        { label: t('nav.live'), path: '/live', icon: Radar },
        { label: t('nav.reports'), path: '/reports', icon: productIcons.reports },
      ],
    },
  ];
}
