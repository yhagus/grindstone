/** The work item that the API found at `address`. */
interface AddressAnswer {
  address: string;
  item: WorkItem;
}

export interface OpenWorkItem {
  /** The work item with the key, or `undefined` until the API names it. */
  item: ComputedRef<WorkItem | undefined>;
  /** Nothing is there for this user. Whether the work item exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The work item stays while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
  /** Whether to offer a change of the field. The API checks every change itself. */
  canEdit(field: keyof WorkItemValues): boolean;
  /**
   * Saves the fields in `edits`, one change after the other. Ends once `item` is the state after that, also
   * after a refusal. Fields call it through `useWorkItemEdit()`.
   */
  change(edits: WorkItemEdits): Promise<void>;
  /** What the last changes came to. */
  progress: ComputedRef<"idle" | "saving" | "saved">;
  /** `commit` saves what somebody is still editing. It counts until the calling component is gone. */
  registerEdit(commit: () => Promise<void>): void;
  /** Saves every edit that can be saved, and waits for that. Never throws. */
  finishSaving(): Promise<void>;
}

/**
 * The open work item, found by its current or a former key. This is the only place that holds it, for a
 * page as for a panel: `<WorkItemDetails>` shows it. One `updatedAt` covers all fields. When the API
 * answers `WORK_ITEM_CHANGED`, the current state is loaded, and each field puts its own unsaved edit on top.
 */
export function useOpenWorkItem(workspaceId: string, readKey: () => string): OpenWorkItem {
  const { $api, payload } = useNuxtApp();
  const { tree } = useWorkspaceTree();
  const address = computed(() => readKey().toUpperCase());

  function toDataKey(key: string): string {
    return `workspace:${workspaceId}:work-item-address:${key}`;
  }

  async function ask(key: string): Promise<AddressAnswer> {
    const params = { path: { workspaceId, key } };
    const found = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-item-addresses/{key}", { params }),
    );
    // A change can end while an older state is on its way.
    const shown = item.value;
    return { address: key, item: shown && isLater(shown, found) ? shown : found };
  }

  const { data, error, refresh } = useAsyncData(
    () => toDataKey(address.value),
    async (): Promise<AddressAnswer> => {
      const key = address.value;
      try {
        return await keepWithoutVerdict(ask(key), () =>
          isAnswerFor(key, data.value) ? data.value : undefined,
        );
      } catch (failure) {
        // Nuxt would keep the previous answer in its payload, also after the user lost access.
        delete payload.data[toDataKey(key)];
        throw failure;
      }
    },
  );

  // Nuxt keeps the answer for the previous address until the next one arrives. It still counts when only
  // a former key gave way to the current one.
  const item = computed((): WorkItem | undefined => {
    const found = data.value;
    return isAnswerFor(address.value, found) ? found.item : undefined;
  });

  // The API refuses a key that no work item can have as invalid.
  const isUnavailable = computed(
    () =>
      isRefusal(error.value?.cause, "NOT_FOUND") ||
      isRefusal(error.value?.cause, "VALIDATION_FAILED") ||
      isRefusal(error.value?.cause, "BAD_REQUEST"),
  );

  async function reload(): Promise<void> {
    // An answer that is on its way may be from before the user lost access.
    await refresh({ dedupe: "cancel" });
  }
  onScopeDispose(onTabReturn(() => void reload()));

  const isInArchivedProject = computed(() => {
    const project = item.value && tree.value?.find(item.value.projectId);
    return Boolean(project && tree.value && findArchivedProject(tree.value, project));
  });

  const pendingChanges = ref(0);
  const wasSaved = ref(false);

  /** `before` is the state that the user saw when they made the edit. */
  async function send(before: WorkItem | undefined, edits: WorkItemEdits): Promise<void> {
    const current = item.value;
    if (!before || !current) throw new Error("There is no open work item to change");
    // While the edit waited, somebody else's change of the same field can have arrived. With the state
    // that the user saw, the API refuses to replace that.
    const isOutdated = !isSame(readFields(before, edits), readFields(current, edits));
    const { updatedAt } = isOutdated ? before : current;
    try {
      const changed = await unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", {
          params: { path: { workspaceId, itemId: current.id } },
          body: { ...edits, updatedAt },
        }),
      );
      // The user may have opened another work item meanwhile.
      if (item.value?.id === changed.id) data.value = { address: address.value, item: changed };
      wasSaved.value = true;
    } catch (refusal) {
      if (isVerdict(refusal) && !isRefusal(refusal, "VALIDATION_FAILED")) await reload();
      throw refusal;
    }
  }

  /** Two changes at once would refuse each other, so each waits for the one before it. */
  let lastChange: Promise<unknown> = Promise.resolve();
  const commits = new Set<() => Promise<void>>();

  return {
    item,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : error.value?.cause)),
    reload,
    canEdit(field) {
      const editable: readonly WorkItemFieldKey[] = item.value?.editableFields ?? [];
      return !isInArchivedProject.value && editable.includes(WORK_ITEM_FIELD_KEYS[field]);
    },
    change(edits) {
      const before = item.value;
      pendingChanges.value += 1;
      wasSaved.value = false;
      const result = lastChange
        .then(() => send(before, edits))
        .finally(() => {
          pendingChanges.value -= 1;
        });
      lastChange = result.catch(() => undefined);
      return result;
    },
    progress: computed(() => {
      if (pendingChanges.value > 0) return "saving";
      return wasSaved.value ? "saved" : "idle";
    }),
    registerEdit(commit) {
      commits.add(commit);
      onScopeDispose(() => commits.delete(commit));
    },
    async finishSaving() {
      await Promise.all([...commits].map((commit) => commit()));
    },
  };
}

/** What `item` holds in the fields that `edits` names. */
function readFields(item: WorkItem, edits: WorkItemEdits): WorkItemEdits {
  return keepFields(readWorkItemValues(item), (field) => field in edits);
}

function isAnswerFor(key: string, answer: AddressAnswer | undefined): answer is AddressAnswer {
  return key === answer?.address || key === answer?.item.key;
}

function isLater(one: WorkItem, other: WorkItem): boolean {
  return one.id === other.id && Date.parse(one.updatedAt) > Date.parse(other.updatedAt);
}
