import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button, ButtonLink } from '@mustardseednetworks/ui-shared/Button';
import { Card } from '@mustardseednetworks/ui-shared/Card';
import { ConfirmDialog } from '@mustardseednetworks/ui-shared/ConfirmDialog';
import { useLocale } from '@mustardseednetworks/ui-shared/useLocale';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import type { TFunction } from 'i18next';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { ActionFailure } from '@/components/ActionFailure';
import { CombineWalksDialog } from '@/components/CombineWalksDialog';
import type {
  AdapterVersion,
  CombinedMap,
  CombinedMapAdapter,
  CombinedMapParts,
} from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';
import { COMBINED_MAPS_KEY, hatching, numberedAdapter, walkDate } from '@/lib/combinedMap';

type Translate = TFunction<['common', 'pages']>;

interface CombinedMapPanelProps {
  map: CombinedMap;
  /** Whose readings the map on screen shows; undefined until it is drawn. */
  parts: CombinedMapParts | undefined;
  onSaved: (id: string) => void;
  onDeleted: () => void;
}

/**
 * CombinedMapPanel says whose readings a combined map shows, and is where its
 * walks are changed.
 *
 * It is also the key to the hatching. Two adapters do not read a signal alike,
 * and Trellis does not correct for it, so the difference is given in words for
 * the operator to judge.
 */
export function CombinedMapPanel({ map, parts, onSaved, onDeleted }: CombinedMapPanelProps) {
  const { t } = useTranslation(['common', 'pages']);
  const locale = useLocale();
  const queryClient = useQueryClient();
  const [changing, setChanging] = useState(false);
  const [confirmingDelete, setConfirmingDelete] = useState(false);
  const deleteMutation = useMutation({
    mutationFn: () => surveyClient.deleteCombinedMap({ id: map.id }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: COMBINED_MAPS_KEY });
      onDeleted();
    },
    onSettled: () => setConfirmingDelete(false),
  });
  /* The walks to choose from are those on the plan of a walk that is on the map.
     The main walk may not be, once its plan was replaced. */
  const shownFloorId = parts?.adapters[0]?.floorIds[0] ?? map.mainFloorId;
  const reference = map.walks.find((walk) => walk.floorId === shownFloorId) ?? map.walks[0];
  const surveyOf = (floorId: string) =>
    map.walks.find((walk) => walk.floorId === floorId)?.surveyName ?? '';

  return (
    <Card className="flex flex-col gap-5" data-testid="combined-map">
      <h2 className="heading-3">{map.name}</h2>

      {parts?.leftOut.map(({ walk, mismatch }) => (
        <Alert key={walk?.floorId} tone="warning">
          {mismatch === 'scale'
            ? t('pages:combined.leftOutScale', { survey: walk?.surveyName ?? '' })
            : t('pages:combined.leftOutPlan', { survey: walk?.surveyName ?? '' })}
        </Alert>
      ))}

      {parts ? (
        <div className="flex flex-col gap-3">
          <h3 className="kicker">{t('pages:combined.adapters')}</h3>
          <ol className="flex flex-col gap-4">
            {parts.adapters.map((part, index) => (
              <li key={`${part.floorIds.join()} ${numberedAdapter(part, index, t)}`}>
                <AdapterPart
                  part={part}
                  index={index}
                  surveys={part.floorIds.map(surveyOf).join(', ')}
                />
              </li>
            ))}
          </ol>
        </div>
      ) : null}

      <div className="flex flex-col gap-2">
        <h3 className="kicker">{t('pages:combined.walks')}</h3>
        <ul className="flex flex-col gap-2 text-sm">
          {map.walks.map((walk) => (
            <li key={walk.floorId} data-testid="combined-walk">
              <span className="block break-words text-text-primary">{walk.surveyName}</span>
              <span className="text-xs text-text-secondary">
                {t('pages:combined.walkOnMap', {
                  count: walk.readings,
                  date: walkDate(walk.walkedAt, locale),
                })}
              </span>
            </li>
          ))}
        </ul>
      </div>

      <div className="flex flex-wrap gap-3">
        <ButtonLink
          renderLink={(link) => (
            <Link
              to={{ pathname: '/reports', search: `?map=${encodeURIComponent(map.id)}` }}
              data-testid="combined-report"
              {...link}
            />
          )}
        >
          {t('pages:combined.report')}
        </ButtonLink>
        {reference ? (
          <Button onClick={() => setChanging(true)} data-testid="combined-change">
            {t('pages:combined.change')}
          </Button>
        ) : null}
        <Button
          variant="destructive"
          onClick={() => setConfirmingDelete(true)}
          data-testid="combined-delete"
        >
          {t('pages:combined.delete')}
        </Button>
      </div>
      <ActionFailure error={deleteMutation.error} data-testid="combined-delete-error" />

      {changing && reference ? (
        <CombineWalksDialog
          floor={{ surveyId: reference.surveyId, floorId: reference.floorId }}
          map={map}
          onClose={() => setChanging(false)}
          onSaved={(id) => {
            setChanging(false);
            onSaved(id);
          }}
        />
      ) : null}
      <ConfirmDialog
        open={confirmingDelete}
        title={t('pages:combined.delete')}
        message={t('pages:combined.deletePrompt')}
        confirmLabel={t('pages:combined.confirmDelete', { name: map.name })}
        cancelLabel={t('pages:combined.keep')}
        closeLabel={t('common:accessibility.close')}
        onConfirm={() => deleteMutation.mutate()}
        onCancel={() => setConfirmingDelete(false)}
        confirming={deleteMutation.isPending}
      />
    </Card>
  );
}

function AdapterPart({
  part,
  index,
  surveys,
}: {
  part: CombinedMapAdapter;
  index: number;
  surveys: string;
}) {
  const { t } = useTranslation(['common', 'pages']);
  const notes = [
    index === 0 ? t('pages:combined.mainPart') : t('pages:combined.otherPart'),
    ...(index === 0 ? [] : [differenceNote(part, t)]),
    ...(part.adapter && !part.unitKnown ? [t('pages:combined.unitUnknown')] : []),
    ...(part.versions.length > 1
      ? [
          t('pages:combined.versionsDiffer', {
            versions: part.versions.map(versionName).join('; '),
          }),
        ]
      : []),
  ];
  return (
    <div className="flex gap-3" data-testid="combined-adapter">
      <span
        aria-hidden="true"
        className="mt-0.5 h-6 w-6 shrink-0 rounded border border-hairline bg-surface-sunken bg-clip-padding"
        style={hatching(index)}
        data-testid="combined-hatching"
      />
      <div className="flex min-w-0 flex-col gap-1">
        <span className="break-words text-sm font-medium text-text-primary">
          {numberedAdapter(part, index, t)}
        </span>
        <span className="break-words text-xs text-text-secondary">
          {t('pages:combined.readingsFrom', { count: part.readings, surveys })}
        </span>
        {notes.map((note) => (
          <span key={note} className="text-xs text-text-secondary">
            {note}
          </span>
        ))}
      </div>
    </div>
  );
}

/** How the adapter read against the main one where both measured. */
function differenceNote(part: CombinedMapAdapter, t: Translate): string {
  if (part.medianDifferenceDb === undefined) {
    return t('pages:combined.tooFewPlaces');
  }
  const db = Math.round(part.medianDifferenceDb);
  const figures = { count: part.commonPlaces, db: Math.abs(db) };
  if (db === 0) {
    return t('pages:combined.readSame', figures);
  }
  return db < 0 ? t('pages:combined.readLower', figures) : t('pages:combined.readHigher', figures);
}

function versionName({ driver, driverVersion, firmware }: AdapterVersion): string {
  return [driver, driverVersion, firmware].filter((part) => part !== '').join(' ') || '—';
}
