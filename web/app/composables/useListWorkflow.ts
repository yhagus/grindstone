interface EffectiveWorkflow {
  /** `undefined` until the API says so. */
  effective: Ref<ListWorkflow | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * The workflow that counts in `list`, which everybody who reaches the list may read. It is loaded again
 * after a change of the list and when the user comes back to the tab, because the default of the project
 * can change too.
 */
export function useListWorkflow(
  workspaceId: string,
  readList: () => Pick<ReachedNode, "id" | "updatedAt">,
): EffectiveWorkflow {
  const { loadListWorkflow } = useWorkflowRequests(workspaceId);
  const listId = readList().id;

  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:list-workflow:${listId}`,
    (): Promise<ListWorkflow> => keepWithoutVerdict(loadListWorkflow(listId), () => data.value),
    { watch: [() => readList().updatedAt] },
  );
  onScopeDispose(onTabReturn(() => void refresh()));
  useLiveReload(workspaceId, refresh);

  return {
    effective: data,
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
