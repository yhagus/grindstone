/** How many entries appear at once, and the most that the API puts into one answer. */
const ENTRIES_AT_ONCE = 20;
const MOST_ENTRIES = 100;

interface WorkItemHistory {
  /** The newest first. `undefined` until they are loaded. */
  entries: Readonly<ShallowRef<readonly WorkItemActivity[] | undefined>>;
  /** Why the last request failed, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  isLoading: Readonly<Ref<boolean>>;
  hasEarlier: ComputedRef<boolean>;
  loadEarlier(): Promise<void>;
  /** Starts again from the newest entry, with about as many as before. */
  reload(): Promise<void>;
}

/** The history of a work item. It is loaded again whenever the item is. */
export function useWorkItemHistory(workspaceId: string, readItem: () => WorkItem): WorkItemHistory {
  const { $api } = useNuxtApp();
  const entries = shallowRef<readonly WorkItemActivity[]>();
  const nextCursor = ref<string>();
  const failure = shallowRef<unknown>();
  const isLoading = ref(false);
  let lastRequest = 0;

  /** Shows a page of the history below `newer` entries. Only the last call counts. */
  async function load(
    query: { limit: number; cursor?: string },
    newer: readonly WorkItemActivity[],
  ): Promise<void> {
    lastRequest += 1;
    const request = lastRequest;
    isLoading.value = true;
    failure.value = undefined;
    try {
      const params = { path: { workspaceId, itemId: readItem().id }, query };
      const page = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/activities", { params }),
      );
      if (request !== lastRequest) return;
      entries.value = [...newer, ...page.items];
      nextCursor.value = page.nextCursor;
    } catch (error) {
      if (request === lastRequest) failure.value = error;
    } finally {
      if (request === lastRequest) isLoading.value = false;
    }
  }

  function reload(): Promise<void> {
    const shown = entries.value?.length ?? 0;
    return load({ limit: Math.min(MOST_ENTRIES, Math.max(ENTRIES_AT_ONCE, shown)) }, []);
  }

  // What the user may view can change without another revision, so each answer of the API counts.
  watch(readItem, () => void reload(), { immediate: true });
  async function readAgain(noteRequests: NoteRequests): Promise<boolean> {
    noteRequests(1);
    await reload();
    return failure.value === undefined;
  }
  // Comments and approvals are entries too, but no changes of the work item.
  useLiveComments(workspaceId, readItem, readAgain);
  useLiveApprovals(workspaceId, readItem, readAgain);

  return {
    entries,
    failure,
    isLoading,
    hasEarlier: computed(() => nextCursor.value !== undefined),
    async loadEarlier() {
      if (isLoading.value || !nextCursor.value) return;
      await load({ limit: ENTRIES_AT_ONCE, cursor: nextCursor.value }, entries.value ?? []);
    },
    reload,
  };
}
