interface StatusCategories {
  /** In their order. `undefined` until they are loaded. A change of them can be written to it. */
  categories: Ref<StatusCategory[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The categories stay when it gives no verdict. */
  reload(): Promise<void>;
}

/**
 * The status categories of a workspace, which every member may read. Everyone who calls this for the same
 * workspace shares one answer.
 */
export function useStatusCategories(workspaceId: string): StatusCategories {
  const { loadCategories } = useStatusCategoryRequests(workspaceId);
  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:status-categories`,
    (): Promise<StatusCategory[]> => keepWithoutVerdict(loadCategories(), () => data.value),
  );

  return {
    categories: data,
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
