/** The work items to move, and what the page around them has to do for that. */
interface MoveSource {
  readItems: () => readonly WorkItem[];
  /** Whether the user sees the preview. It is loaded only then. */
  isShown: () => boolean;
  /** Saves what somebody is still editing, so that the preview starts from the state after it. */
  finishSaving: () => Promise<void>;
  /** Sends the move in turn with other changes. */
  send: <Result>(request: () => Promise<Result>) => Promise<Result>;
  /** Loads the work items again, because the ones here are outdated. */
  refresh: () => Promise<void>;
  /** Hears of a move that happened, also when the caller is gone by then. */
  finish: (outcome: MoveOutcome) => void;
}

export interface WorkItemMove {
  destinations: ComputedRef<readonly ReachedNode[]>;
  /** The chosen list, and empty without one or when the user can no longer move there. */
  destinationId: WritableComputedRef<string>;
  isDestinationLost: ComputedRef<boolean>;
  /** `undefined` until the API answered for the chosen list. It stays while it is loaded again. */
  preview: Readonly<ShallowRef<MovePreview | undefined>>;
  isLoading: Readonly<Ref<boolean>>;
  /** Why there is no preview. */
  failure: Readonly<ShallowRef<unknown>>;
  reload(): Promise<void>;
  /** They stay when the dialog closes and when another list is chosen. */
  decisions: Ref<MoveDecisions>;
  hasDecisions: ComputedRef<boolean>;
  discardDecisions(): void;
  /** Whether the user tried to move, so that whatever is missing says so. */
  wasTried: Readonly<Ref<boolean>>;
  isSubmitting: Readonly<Ref<boolean>>;
  /** Why the last move did not happen. */
  error: Readonly<ShallowRef<unknown>>;
  /** Whether the API refused the present value of the custom field with this key. */
  isValueRefused(key: string): boolean;
  /** Forgets why the last move did not happen, once the user has seen it. */
  forgetRefusal(): void;
  /** Moves the work items when nothing is missing, and leads to what is missing otherwise. */
  submit(event: Event): Promise<void>;
}

/**
 * A move of work items to another list: the destination, what the API says about it, and what the user
 * decides. After a refusal, the preview is loaded again and asks for a new confirmation, and the decisions
 * stay where they are still possible.
 */
export function useWorkItemMove(workspaceId: string, source: MoveSource): WorkItemMove {
  const { $api } = useNuxtApp();
  const { tree, reload: reloadTree } = useWorkspaceTree();
  const { loadListWorkflow } = useWorkflowRequests(workspaceId);
  const params = { path: { workspaceId } };

  const chosenListId = ref("");
  const decisions = shallowRef<MoveDecisions>(NO_DECISIONS);
  const wasTried = ref(false);
  const sentValues = shallowRef<MoveDecisions["values"]>({});

  const destinations = computed(() =>
    tree.value ? listMoveDestinations(tree.value, source.readItems()) : [],
  );
  const isOffered = computed(() => destinations.value.some(({ id }) => id === chosenListId.value));
  const destinationId = computed({
    get: () => (isOffered.value ? chosenListId.value : ""),
    set: (listId) => {
      chosenListId.value = listId;
      wasTried.value = false;
      error.value = undefined;
    },
  });

  async function ask(): Promise<MovePreview> {
    const listId = destinationId.value;
    await source.finishSaving();
    // The caller hands on the state after that only now.
    await nextTick();
    const items = source.readItems();
    const body = { listId, itemIds: items.map(({ id }) => id) };
    try {
      const impact = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-item-moves/preview", { params, body }),
      );
      return { listId, items, impact, ...(await nameImpact(listId, impact)) };
    } catch (refusal) {
      if (isOutdated(refusal)) await refreshPlaces();
      throw refusal;
    }
  }

  /** Finds the names of what the destination offers, of which the impact has only the IDs. */
  async function nameImpact(
    listId: string,
    impact: WorkItemMoveImpact,
  ): Promise<Pick<MovePreview, "statuses" | "types" | "fields">> {
    const [workflow, types, customFields] = await Promise.all([
      impact.statuses.length > 0 ? loadListWorkflow(listId) : undefined,
      impact.types.length > 0
        ? unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-item-types", { params }))
        : [],
      impact.fields.length > 0
        ? unwrap($api.GET("/api/v1/workspaces/{workspaceId}/custom-fields", { params }))
        : [],
    ]);
    const offeredTypeIds = new Set(impact.types.flatMap(({ replacementIds }) => replacementIds));
    const offeredTypes = types.filter(({ id }) => offeredTypeIds.has(id));
    return {
      statuses: impact.statuses.map((share) =>
        toMoveMapping(share, workflow?.workflow?.statuses ?? []),
      ),
      types: impact.types.map((share) => toMoveMapping(share, offeredTypes)),
      fields: impact.fields.flatMap(({ key, items }) => {
        const field = customFields.find((customField) => customField.key === key);
        return field ? [{ field, items }] : [];
      }),
    };
  }

  const { preview, failure, isLoading, load, clear } = useImpactPreview(ask);

  async function refreshPlaces(): Promise<void> {
    await Promise.all([source.refresh(), reloadTree()]);
    await nextTick();
  }

  async function reload(): Promise<void> {
    if (!source.isShown() || !destinationId.value || source.readItems().length === 0) clear();
    else await load();
  }

  const {
    isSubmitting,
    error,
    submit: sendForm,
  } = useFormSubmission(async () => {
    const confirmed = preview.value;
    if (!confirmed) return;
    const body = toMoveRequest(confirmed, decisions.value);
    sentValues.value = decisions.value.values;
    try {
      const moved = await source.send(() =>
        unwrap($api.POST("/api/v1/workspaces/{workspaceId}/work-item-moves", { params, body })),
      );
      discardDecisions();
      chosenListId.value = "";
      source.finish(toMoveOutcome(confirmed, moved));
    } catch (refusal) {
      if (isOutdated(refusal)) await refreshPlaces();
      if (isVerdict(refusal)) await reload();
      throw refusal;
    }
  });

  // Somebody can change the work items while the user decides.
  const itemStates = computed(() =>
    source
      .readItems()
      .map(({ id, updatedAt }) => `${id} ${updatedAt}`)
      .join(),
  );
  watch([source.isShown, destinationId, itemStates], ([, listId], [, formerListId]) => {
    if (listId !== formerListId) clear();
    // A move loads the preview itself after a refusal.
    if (!isSubmitting.value) void reload();
  });

  function discardDecisions(): void {
    decisions.value = NO_DECISIONS;
    wasTried.value = false;
    error.value = undefined;
  }

  return {
    destinations,
    destinationId,
    isDestinationLost: computed(
      () => chosenListId.value !== "" && !isOffered.value && !isSubmitting.value,
    ),
    preview,
    isLoading,
    failure,
    reload,
    decisions,
    hasDecisions: computed(() => {
      const { statuses, types, values } = decisions.value;
      return (
        Object.values({ ...statuses, ...types }).some((replacementId) => replacementId !== "") ||
        Object.values(values).some((value) => value !== null)
      );
    }),
    discardDecisions,
    wasTried,
    isSubmitting,
    error,
    isValueRefused(key) {
      const isRefused = listRefusedFieldKeys(rejectedFields(error.value)).includes(key);
      return isRefused && isSame(decisions.value.values[key], sentValues.value[key]);
    },
    forgetRefusal() {
      if (!isSubmitting.value) error.value = undefined;
    },
    async submit(event) {
      if (isSubmitting.value || isLoading.value) return;
      wasTried.value = true;
      if (preview.value && isMoveDecided(preview.value, decisions.value)) return sendForm(event);
      const form = event.currentTarget;
      await nextTick();
      if (form instanceof HTMLFormElement) focusFirstInvalidField(form);
    },
  };
}

/** Whether the refusal means that the user sees work items or lists that are no longer like that. */
function isOutdated(refusal: unknown): boolean {
  return (
    isRefusal(refusal, "WORK_ITEM_CHANGED") ||
    isRefusal(refusal, "AUTH_FORBIDDEN") ||
    isRefusal(refusal, "NOT_FOUND") ||
    isRefusal(refusal, "PROJECT_ARCHIVED") ||
    isRefusal(refusal, "WORK_ITEM_ARCHIVED") ||
    rejectedFields(refusal).includes("listId")
  );
}
