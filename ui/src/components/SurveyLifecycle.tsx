import { Button } from '@mustardseednetworks/ui-shared/Button';
import { ConfirmDialog } from '@mustardseednetworks/ui-shared/ConfirmDialog';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import type { SurveySummary } from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';
import { COMBINED_MAPS_KEY, mapsUsing, useCombinedMaps } from '@/lib/combinedMap';

interface SurveyLifecycleProps {
  survey: SurveySummary;
  /** The selection is stale once the survey is gone; the page clears it. */
  onDeleted: () => void;
}

/**
 * SurveyLifecycle moves a survey between the states the service defines.
 *
 * Only the transitions the current state allows are offered. The service
 * refuses the others with a precondition error, but a button that exists and
 * then fails reads as a defect; a button that is absent reads as the state.
 *
 * Delete is the filled destructive button and goes through a ConfirmDialog,
 * which takes focus on Cancel and closes on Escape, so it is as reachable from
 * the keyboard as the buttons beside it.
 *
 * A refused change is shown beside the buttons with the daemon's reason, its
 * next step and the request ID, and stays until another change is asked for or
 * another survey is selected. It used to be a toast that was gone before it
 * could be read.
 */
export function SurveyLifecycle({ survey, onDeleted }: SurveyLifecycleProps) {
  const { t } = useTranslation(['common', 'pages']);
  const queryClient = useQueryClient();
  const [confirmingDelete, setConfirmingDelete] = useState(false);
  const maps = mapsUsing(useCombinedMaps().data?.maps ?? [], survey.id);
  // The last refusal, and the survey it was about: a failure stays on screen
  // until another change is asked for, and never follows the operator to a
  // different survey.
  const [failure, setFailure] = useState<{
    surveyId: string;
    action: 'transition' | 'delete';
    error: unknown;
  } | null>(null);

  const refresh = () => queryClient.invalidateQueries({ queryKey: ['surveys'] });
  const cleared = () => setFailure(null);
  const transitionFailed = (error: unknown) =>
    setFailure({ surveyId: survey.id, action: 'transition', error });

  const startMutation = useMutation({
    mutationFn: () => surveyClient.startSurvey({ id: survey.id }),
    onMutate: cleared,
    onSuccess: refresh,
    onError: transitionFailed,
  });
  const pauseMutation = useMutation({
    mutationFn: () => surveyClient.pauseSurvey({ id: survey.id }),
    onMutate: cleared,
    onSuccess: refresh,
    onError: transitionFailed,
  });
  const completeMutation = useMutation({
    mutationFn: () => surveyClient.completeSurvey({ id: survey.id }),
    onMutate: cleared,
    onSuccess: refresh,
    onError: transitionFailed,
  });
  const deleteMutation = useMutation({
    mutationFn: () => surveyClient.deleteSurvey({ id: survey.id }),
    onMutate: cleared,
    onSuccess: async () => {
      await Promise.all([
        refresh(),
        queryClient.invalidateQueries({ queryKey: COMBINED_MAPS_KEY }),
      ]);
      onDeleted();
    },
    onError: (error) => {
      setConfirmingDelete(false);
      setFailure({ surveyId: survey.id, action: 'delete', error });
    },
  });
  const shown = failure?.surveyId === survey.id ? failure : null;

  const busy =
    startMutation.isPending ||
    pauseMutation.isPending ||
    completeMutation.isPending ||
    deleteMutation.isPending;

  const canStart = survey.status === 'created' || survey.status === 'paused';
  const canPause = survey.status === 'in_progress';
  const canComplete = survey.status === 'in_progress' || survey.status === 'paused';

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3">
        {canStart ? (
          <Button
            variant="primary"
            onClick={() => startMutation.mutate()}
            disabled={busy}
            data-testid="survey-start"
          >
            {survey.status === 'paused' ? t('pages:surveys.resume') : t('pages:surveys.start')}
          </Button>
        ) : null}
        {canPause ? (
          <Button onClick={() => pauseMutation.mutate()} disabled={busy} data-testid="survey-pause">
            {t('pages:surveys.pause')}
          </Button>
        ) : null}
        {canComplete ? (
          <Button
            onClick={() => completeMutation.mutate()}
            disabled={busy}
            data-testid="survey-complete"
          >
            {t('pages:surveys.complete')}
          </Button>
        ) : null}

        <Button
          variant="destructive"
          onClick={() => setConfirmingDelete(true)}
          disabled={busy}
          className="sm:ml-auto"
          data-testid="survey-delete"
        >
          {t('pages:surveys.delete')}
        </Button>

        <ConfirmDialog
          open={confirmingDelete}
          title={t('pages:surveys.delete')}
          message={
            maps.length > 0
              ? `${t('pages:surveys.deletePrompt')} ${t('pages:combined.usedBy', { maps: maps.join(', ') })}`
              : t('pages:surveys.deletePrompt')
          }
          confirmLabel={t('pages:surveys.confirmDelete', { name: survey.name })}
          cancelLabel={t('pages:surveys.keepIt')}
          closeLabel={t('common:accessibility.close')}
          onConfirm={() => deleteMutation.mutate()}
          onCancel={() => setConfirmingDelete(false)}
          confirming={deleteMutation.isPending}
        />
      </div>
      <ActionFailure
        error={shown?.error ?? null}
        phrase={(message) =>
          shown?.action === 'delete'
            ? t('pages:surveys.deleteFailed', { error: message })
            : t('pages:surveys.transitionFailed', { error: message })
        }
        data-testid="survey-lifecycle-error"
      />
    </div>
  );
}
