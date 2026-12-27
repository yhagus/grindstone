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
  readList: () => ReachedNode,
): EffectiveWorkflow {
  const { $api } = useNuxtApp();
  const listId = readList().id;
  const params = { path: { workspaceId, listId } };

  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:list-workflow:${listId}`,
    (): Promise<ListWorkflow> =>
      keepWithoutVerdict(
        unwrap($api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/workflow", { params })),
        () => data.value,
      ),
    { watch: [() => readList().updatedAt] },
  );
  onScopeDispose(onTabReturn(() => void refresh()));

  return {
    effective: data,
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
