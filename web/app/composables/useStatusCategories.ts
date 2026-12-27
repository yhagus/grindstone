interface StatusCategories {
  /** In their order. `undefined` until they are loaded. */
  categories: ComputedRef<StatusCategory[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The categories stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the categories as a change left them. */
  show(current: StatusCategory[]): Promise<void>;
}

/**
 * The status categories of a workspace, which every member may read. Everyone who calls this for the same
 * workspace shares one answer.
 */
export function useStatusCategories(workspaceId: string): StatusCategories {
  const { loadCategories } = useStatusCategoryRequests(workspaceId);
  const { data, error, status, refresh } = useAsyncData(
    `workspace:${workspaceId}:status-categories`,
    (): Promise<StatusCategory[]> => keepWithoutVerdict(loadCategories(), () => data.value),
  );

  return {
    categories: computed(() => data.value),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
    async show(current) {
      data.value = current;
      // An answer that is on its way may be from before the change.
      if (status.value === "pending") await refresh();
    },
  };
}
