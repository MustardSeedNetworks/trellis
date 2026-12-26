import { Button, ButtonLink } from '@mustardseednetworks/ui-shared/Button';
import { ConfirmDialog } from '@mustardseednetworks/ui-shared/ConfirmDialog';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { ActionFailure } from '@/components/ActionFailure';
import { CombineWalksDialog } from '@/components/CombineWalksDialog';
import type { CombinedMap, CombinedMapParts } from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';
import { COMBINED_MAPS_KEY } from '@/lib/combinedMap';

interface CombinedMapActionsProps {
  map: CombinedMap;
  /** Whose readings the map on screen shows; undefined until it is drawn. */
  parts: CombinedMapParts | undefined;
  onSaved: (id: string) => void;
  onDeleted: () => void;
}

/**
 * CombinedMapActions is what can be done with the combined map in view.
 *
 * The buttons belong above the map: below it, the map and its findings push
 * them away as they load, and a press in that moment misses.
 */
export function CombinedMapActions({ map, parts, onSaved, onDeleted }: CombinedMapActionsProps) {
  const { t } = useTranslation(['common', 'pages']);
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

  return (
    <>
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
      <ActionFailure
        error={deleteMutation.error}
        className="basis-full"
        data-testid="combined-delete-error"
      />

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
    </>
  );
}
