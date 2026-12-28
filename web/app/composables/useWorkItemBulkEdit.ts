interface BulkEditSource extends Omit<WorkItemSource<EditOutcome>, "send" | "refresh"> {
  /** Loads these work items again. Throws when that is not possible. */
  refresh(itemIds: readonly string[]): Promise<void>;
}

interface WorkItemBulkEdit {
  isRunning: Readonly<Ref<boolean>>;
  /** The work items that stopped the last run, in which nothing changed. */
  refusals: Readonly<ShallowRef<readonly EditRefusal[]>>;
  /** Why the last run did not happen, when that is about none of the work items. */
  error: Readonly<ShallowRef<unknown>>;
  /** Those that `loadPresent()` loaded, until the next run. */
  refreshedIds: Readonly<ShallowRef<readonly string[]>>;
  forgetRefusals(): void;
  /** Returns whether the changes are made. Never throws. */
  run(changes: readonly BulkChange[], isConfirmed?: boolean): Promise<boolean>;
  /**
   * Loads the present state of the refused work items that somebody else changed. Without an answer, `error` says
   * why and the refusals stay. Never throws.
   */
  loadPresent(): Promise<void>;
}

/** Makes the same changes to several work items, all or none. */
export function useWorkItemBulkEdit(workspaceId: string, source: BulkEditSource): WorkItemBulkEdit {
  const { $api } = useNuxtApp();
  const isRunning = ref(false);
  const refusals = shallowRef<readonly EditRefusal[]>([]);
  const error = shallowRef<unknown>();
  const refreshedIds = shallowRef<readonly string[]>([]);

  function forgetRefusals(): void {
    refusals.value = [];
    error.value = undefined;
    refreshedIds.value = [];
  }

  async function send(changes: readonly BulkChange[], isConfirmed: boolean): Promise<boolean> {
    const items = source.readItems();
    try {
      const answer = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-item-edits", {
          params: { path: { workspaceId } },
          body: toEditsBody(items, changes, isConfirmed),
        }),
      );
      source.finish(answer);
      return true;
    } catch (refusal) {
      refusals.value = readEditRefusals(refusal, items);
      if (refusals.value.length === 0) error.value = refusal;
      return false;
    }
  }

  return {
    isRunning: readonly(isRunning),
    refusals: shallowReadonly(refusals),
    error: shallowReadonly(error),
    refreshedIds: shallowReadonly(refreshedIds),
    forgetRefusals,
    async run(changes, isConfirmed = false) {
      if (isRunning.value) return false;
      isRunning.value = true;
      forgetRefusals();
      try {
        await source.finishSaving();
        // What was saved gives its work item another state.
        await nextTick();
        if (source.hasUnsavedInput() || source.readItems().length === 0) return false;
        return await send(changes, isConfirmed);
      } finally {
        isRunning.value = false;
      }
    },
    async loadPresent() {
      if (isRunning.value) return;
      isRunning.value = true;
      error.value = undefined;
      const staleIds = refusals.value.filter(isStaleRefusal).map(({ item }) => item.id);
      try {
        await source.refresh(staleIds);
        forgetRefusals();
        refreshedIds.value = staleIds;
      } catch (failure) {
        error.value = failure;
      } finally {
        isRunning.value = false;
      }
    },
  };
}
