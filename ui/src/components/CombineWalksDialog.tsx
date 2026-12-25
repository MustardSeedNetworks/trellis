import { Alert } from '@mustardseednetworks/ui-shared/Alert';
import { Button } from '@mustardseednetworks/ui-shared/Button';
import { Checkbox } from '@mustardseednetworks/ui-shared/Checkbox';
import { FormField } from '@mustardseednetworks/ui-shared/FormField';
import { Input } from '@mustardseednetworks/ui-shared/Input';
import { Modal } from '@mustardseednetworks/ui-shared/Modal';
import { Select } from '@mustardseednetworks/ui-shared/Select';
import { Skeleton } from '@mustardseednetworks/ui-shared/Skeleton';
import { useLocale } from '@mustardseednetworks/ui-shared/useLocale';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionFailure } from '@/components/ActionFailure';
import type {
  CombinedMap,
  ListCombinedMapsResponse,
  SurveyWalk,
  WalkOnPlan,
} from '@/gen/trellis/survey/v1/survey_pb';
import { surveyClient } from '@/lib/client';
import { adapterName, COMBINED_MAPS_KEY, walkDate } from '@/lib/combinedMap';

/** Two walks are the fewest that make a combined map. */
const MIN_WALKS = 2;

interface CombineWalksDialogProps {
  /** The floor whose plan the walks must share. An empty floorId is the active floor. */
  floor: { surveyId: string; floorId: string };
  /** The map to change; absent to make a new one. */
  map?: CombinedMap;
  onClose: () => void;
  onSaved: (id: string) => void;
}

/**
 * CombineWalksDialog picks the walks of one floor that go on a map together.
 *
 * The service lists the walks on the same plan image. One whose floor has
 * another scale is shown but cannot be ticked, so an operator looking for it
 * learns why it is missing from the map.
 */
export function CombineWalksDialog({ floor, map, onClose, onSaved }: CombineWalksDialogProps) {
  const { t } = useTranslation(['common', 'pages']);
  const walksQuery = useQuery({
    queryKey: ['walksOnPlan', floor.surveyId, floor.floorId],
    queryFn: () => surveyClient.listWalksOnPlan(floor),
    /* The form keeps what is ticked, so the list must not change under it. */
    refetchOnWindowFocus: false,
    gcTime: 0,
    /* The floor asked about can itself be deleted, and another walk of the map
       takes its place. What was typed must outlast that. */
    placeholderData: (previous) => previous,
  });

  return (
    <Modal
      open
      onClose={onClose}
      closeLabel={t('common:accessibility.close')}
      title={map ? t('pages:combined.change') : t('pages:combined.combine')}
      closeOnBackdrop={false}
      size="lg"
      data-testid="combine-walks"
    >
      {walksQuery.data ? (
        <CombineForm
          walks={walksQuery.data.walks}
          floor={floor}
          {...(map ? { map } : {})}
          onClose={onClose}
          onSaved={onSaved}
        />
      ) : walksQuery.isError ? (
        <ActionFailure error={walksQuery.error} onRetry={() => walksQuery.refetch()} />
      ) : (
        <Skeleton className="h-40" />
      )}
    </Modal>
  );
}

function CombineForm({
  walks,
  floor,
  map,
  onClose,
  onSaved,
}: CombineWalksDialogProps & { walks: WalkOnPlan[] }) {
  const { t } = useTranslation(['common', 'pages']);
  const queryClient = useQueryClient();
  const errorId = useId();
  const usable = walks.flatMap(({ walk, sameScale }) => (walk && sameScale ? [walk] : []));
  const [name, setName] = useState(map?.name ?? '');
  /* The walk on screen is the one being added to, so it starts ticked. */
  const [chosen, setChosen] = useState<string[]>(() =>
    map
      ? map.walks.map((walk) => walk.floorId)
      : usable.slice(0, 1).flatMap((w) => (w.surveyId === floor.surveyId ? [w.floorId] : [])),
  );
  /* The names outlast the walks, to say which one is gone. */
  const [names] = useState(
    () =>
      new Map(
        [...usable, ...(map?.walks ?? [])].map(
          (walk) =>
            [
              walk.floorId,
              t('pages:combined.walkOf', { survey: walk.surveyName, floor: walk.floorName }),
            ] as const,
        ),
      ),
  );
  const [main, setMain] = useState(map?.mainFloorId ?? '');
  /* What this form changes. It moves on only when a deleted walk is the whole
     difference; any other change was somebody's, and is refused as such. */
  const [base, setBase] = useState(map);
  const ticked = usable.filter((walk) => chosen.includes(walk.floorId));
  const gone = chosen.filter((id) => !ticked.some((walk) => walk.floorId === id));
  const mainFloorId = ticked.some((walk) => walk.floorId === main) ? main : '';

  const saveMutation = useMutation({
    mutationFn: async () => {
      const fields = {
        name: name.trim(),
        walks: ticked.map(({ surveyId, floorId }) => ({ surveyId, floorId })),
        mainFloorId,
      };
      const reply = base
        ? await surveyClient.updateCombinedMap({ id: base.id, revision: base.revision, ...fields })
        : await surveyClient.createCombinedMap(fields);
      return reply.map?.id ?? '';
    },
    onSuccess: async (id) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: COMBINED_MAPS_KEY }),
        queryClient.invalidateQueries({ queryKey: ['heatmap', id] }),
        queryClient.invalidateQueries({ queryKey: ['coverage', id] }),
      ]);
      onSaved(id);
    },
    /* A walk deleted in the meantime is one reason for a refusal. */
    onError: async () => {
      await queryClient.invalidateQueries({ queryKey: COMBINED_MAPS_KEY });
      await queryClient.invalidateQueries({ queryKey: ['walksOnPlan'] });
      const stored = queryClient
        .getQueryData<ListCombinedMapsResponse>(COMBINED_MAPS_KEY)
        ?.maps.find((candidate) => candidate.id === base?.id);
      if (base && stored && onlyLostWalks(base, stored)) {
        setBase(stored);
      }
    },
  });

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    if (name.trim() !== '' && ticked.length >= MIN_WALKS && !saveMutation.isPending) {
      saveMutation.mutate();
    }
  }

  if (usable.length < MIN_WALKS && !map) {
    return (
      <p className="text-sm text-text-secondary" data-testid="combine-nothing">
        {walks.length >= MIN_WALKS
          ? t('pages:combined.onlyOtherScales')
          : t('pages:combined.onlyOneWalk')}
      </p>
    );
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4">
      <p className="text-sm text-text-secondary">{t('pages:combined.explain')}</p>
      {gone.length > 0 ? (
        <Alert tone="warning" data-testid="combine-gone">
          {t('pages:combined.gone', {
            count: gone.length,
            surveys: gone.map((id) => names.get(id) ?? id).join(', '),
          })}
        </Alert>
      ) : null}
      <FormField label={t('pages:combined.name')}>
        {(control) => (
          <Input
            {...control}
            value={name}
            onChange={(event) => setName(event.target.value)}
            data-testid="combine-name"
          />
        )}
      </FormField>

      <fieldset className="flex flex-col gap-3">
        <legend className="kicker mb-2">{t('pages:combined.walks')}</legend>
        {walks.map(({ walk, sameScale }) =>
          walk ? (
            <WalkCheckbox
              key={walk.floorId}
              walk={walk}
              sameScale={sameScale}
              checked={chosen.includes(walk.floorId)}
              onChange={(on) =>
                setChosen((current) =>
                  on
                    ? [...current, walk.floorId]
                    : current.filter((floorId) => floorId !== walk.floorId),
                )
              }
            />
          ) : null,
        )}
      </fieldset>

      <FormField label={t('pages:combined.main')} hint={t('pages:combined.mainHint')}>
        {(control) => (
          <Select
            {...control}
            value={mainFloorId}
            onValueChange={setMain}
            options={[
              { value: '', label: t('pages:combined.mainAuto') },
              ...ticked.map((walk) => ({
                value: walk.floorId,
                label: t('pages:combined.walkOf', {
                  survey: walk.surveyName,
                  floor: walk.floorName,
                }),
              })),
            ]}
            data-testid="combine-main"
          />
        )}
      </FormField>

      {saveMutation.isError ? (
        <div id={errorId} data-testid="combine-error">
          <ActionFailure error={saveMutation.error} />
        </div>
      ) : null}
      <div className="flex flex-wrap justify-end gap-3">
        <Button onClick={onClose} data-testid="combine-cancel">
          {t('pages:combined.cancel')}
        </Button>
        <Button
          type="submit"
          variant="primary"
          loading={saveMutation.isPending}
          disabled={name.trim() === '' || ticked.length < MIN_WALKS}
          aria-describedby={saveMutation.isError ? errorId : undefined}
          data-testid="combine-save"
        >
          {t('pages:combined.save')}
        </Button>
      </div>
    </form>
  );
}

/** Whether stored is base after nothing but the deletion of some of its walks. */
function onlyLostWalks(base: CombinedMap, stored: CombinedMap): boolean {
  const left = stored.walks.map((walk) => walk.floorId);
  const before = base.walks.map((walk) => walk.floorId);
  const mainKept = stored.mainFloorId === (left.includes(base.mainFloorId) ? base.mainFloorId : '');
  return (
    stored.name === base.name &&
    mainKept &&
    left.length < before.length &&
    left.every((id) => before.includes(id))
  );
}

function WalkCheckbox({
  walk,
  sameScale,
  checked,
  onChange,
}: {
  walk: SurveyWalk;
  sameScale: boolean;
  checked: boolean;
  onChange: (on: boolean) => void;
}) {
  const { t } = useTranslation(['common', 'pages']);
  const locale = useLocale();
  const adapters =
    walk.adapters.length > 0
      ? walk.adapters.map((adapter) => adapterName(adapter, t)).join(', ')
      : adapterName(undefined, t);
  return (
    <Checkbox
      checked={checked}
      onChange={onChange}
      disabled={!sameScale}
      label={t('pages:combined.walkOf', { survey: walk.surveyName, floor: walk.floorName })}
      description={
        sameScale
          ? t('pages:combined.walkFacts', {
              count: walk.readings,
              date: walkDate(walk.walkedAt, locale),
              adapter: adapters,
            })
          : t('pages:combined.otherScale')
      }
      data-testid="combine-walk"
    />
  );
}
