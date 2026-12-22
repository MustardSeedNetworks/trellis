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
 *
 * Health sits in a group of its own below the survey work: it is about the
 * daemon, not about a survey, and the support-bundle command it names is
 * where a support case starts.
 */

import type { LucideIcon } from 'lucide-react';
import { Activity, FileText, Radar, Signal, Waypoints } from 'lucide-react';
import { useTranslation } from 'react-i18next';

export interface TrellisNavItem {
  label: string;
  path: string;
  icon: LucideIcon;
}

export interface TrellisNavGroup {
  /**
   * Rendered with .kicker, and worn as the kicker over each member page's
   * title. Only a group of two or more items has one: a header over a single
   * link names nothing the link does not already say.
   */
  label?: string;
  items: TrellisNavItem[];
}

/**
 * A hook rather than a constant because the labels are translated; resolving
 * them at module load would freeze the language chosen on first render. Keys
 * are literal so the key checker can see them.
 */
export function useNavGroups(): TrellisNavGroup[] {
  const { t } = useTranslation('common');

  return [
    {
      items: [
        { label: t('nav.surveys'), path: '/', icon: Waypoints },
        { label: t('nav.coverage'), path: '/coverage', icon: Signal },
        { label: t('nav.live'), path: '/live', icon: Radar },
        { label: t('nav.reports'), path: '/reports', icon: FileText },
      ],
    },
    {
      items: [{ label: t('nav.health'), path: '/health', icon: Activity }],
    },
  ];
}
