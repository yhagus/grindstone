interface ListAnswer {
  listId: string;
  effective: ListWorkflow;
}

interface EffectiveWorkflow {
  /** `undefined` until the API says so. */
  effective: ComputedRef<ListWorkflow | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * The workflow that counts in `list`, which everybody who reaches the list may read. It is loaded again
 * after a change of the list and when the user comes back to the tab, because the default of the project
 * can change too. Another list, such as after a move, has an answer of its own.
 */
export function useListWorkflow(
  workspaceId: string,
  readList: () => Pick<ReachedNode, "id" | "updatedAt">,
): EffectiveWorkflow {
  const { loadListWorkflow } = useWorkflowRequests(workspaceId);
  // Nuxt keeps the answer for the previous list until the next one arrives.
  const loaded = computed(() => (data.value?.listId === readList().id ? data.value : undefined));

  const { data, error, refresh } = useAsyncData(
    () => `workspace:${workspaceId}:list-workflow:${readList().id}`,
    (): Promise<ListAnswer> => {
      const listId = readList().id;
      return keepWithoutVerdict(
        loadListWorkflow(listId).then((effective) => ({ listId, effective })),
        () => loaded.value,
      );
    },
    { watch: [() => readList().updatedAt] },
  );
  useLiveReload(workspaceId, refresh, { isReadOnReturn: true });

  return {
    effective: computed(() => loaded.value?.effective),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
