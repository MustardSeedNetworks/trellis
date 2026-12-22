import { type ComponentType, lazy } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavGroups } from '@/navGroups';

// Lazy-loaded so each page's code ships in its own chunk instead of one
// entry bundle carrying them all — see App.tsx for the Suspense boundary
// that shows while a chunk is fetched.
const SurveysPage = lazy(() =>
  import('@/pages/SurveysPage').then((m) => ({ default: m.SurveysPage })),
);
const CoveragePage = lazy(() =>
  import('@/pages/CoveragePage').then((m) => ({ default: m.CoveragePage })),
);
const ReportsPage = lazy(() =>
  import('@/pages/ReportsPage').then((m) => ({ default: m.ReportsPage })),
);
const LivePage = lazy(() => import('@/pages/LivePage').then((m) => ({ default: m.LivePage })));
const HealthPage = lazy(() =>
  import('@/pages/HealthPage').then((m) => ({ default: m.HealthPage })),
);

/**
 * Page registry — declarative route table for Trellis.
 *
 * The header a page wears is rendered centrally by App from this table,
 * not by the page itself, matching seed / stem / niac. Page bodies
 * therefore cannot drift from the label the rail shows for the same route.
 *
 * The table is a hook rather than a constant because the labels are
 * translated: resolving them at module load would freeze whichever language
 * happened to be active first. Every key is written out literally rather than
 * built from the entry (`t(page.titleKey)`), so the key checker can see them.
 * The siblings build theirs dynamically and pay for it with broad
 * `dynamic-prefixes.txt` entries that switch the unused-key check off for
 * whole namespaces; at five pages there is no reason to do that here.
 */
export interface PageConfig {
  path: string;
  /** The rail group's label, for a page in a group that has one. */
  kicker?: string;
  title: string;
  /** Subtitle under the title. Required: Surveys was the one page without one
   *  and wore a shorter header than the rest of the product (trellis#476), and
   *  a type that permits the gap is what let it happen. */
  description: string;
  help: string;
  component: ComponentType;
}

export function usePages(): PageConfig[] {
  const { t } = useTranslation('pages');
  const navGroups = useNavGroups();
  const kickerFor = (path: string) =>
    navGroups.find((group) => group.items.some((item) => item.path === path))?.label;

  return [
    {
      path: '/',
      kicker: kickerFor('/'),
      title: t('surveys.title'),
      description: t('surveys.description'),
      help: t('help.surveys'),
      component: SurveysPage,
    },
    {
      path: '/coverage',
      kicker: kickerFor('/coverage'),
      title: t('coverage.title'),
      description: t('coverage.description'),
      help: t('help.coverage'),
      component: CoveragePage,
    },
    {
      path: '/live',
      kicker: kickerFor('/live'),
      title: t('live.title'),
      description: t('live.description'),
      help: t('help.live'),
      component: LivePage,
    },
    {
      path: '/reports',
      kicker: kickerFor('/reports'),
      title: t('reports.title'),
      description: t('reports.description'),
      help: t('help.reports'),
      component: ReportsPage,
    },
    {
      path: '/health',
      kicker: kickerFor('/health'),
      title: t('health.title'),
      description: t('health.description'),
      help: t('help.health'),
      component: HealthPage,
    },
  ];
}
