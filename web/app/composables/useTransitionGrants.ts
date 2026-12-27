interface OpenTransitionGrants {
  /** `undefined` until they are loaded. */
  grants: Ref<TransitionGrants | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The grants stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Makes all `changes` or none, and shows the result. */
  change(changes: TransitionGrantChange[]): Promise<void>;
}

/**
 * Which roles have the transitions of a workflow. The designer and the matrix read it here, and the editor of
 * a role changes the same grants. Nothing is loaded while `mayRead` is false. The grants are loaded again
 * when the user comes back to the tab.
 */
export function useTransitionGrants(
  workspaceId: string,
  workflowId: string,
  mayRead: MaybeRefOrGetter<boolean>,
): OpenTransitionGrants {
  const { loadTransitionGrants, changeTransitionGrants } = useWorkflowRequests(workspaceId);
  const { data, error, status, refresh } = useAsyncData(
    `workspace:${workspaceId}:workflow:${workflowId}:grants`,
    (): Promise<TransitionGrants> =>
      keepWithoutVerdict(loadTransitionGrants(workflowId), () => data.value),
    { deep: false, enabled: () => toValue(mayRead), watch: [() => toValue(mayRead)] },
  );
  onScopeDispose(onTabReturn(() => void refresh()));

  return {
    grants: data,
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
    async change(changes) {
      data.value = await changeTransitionGrants(workflowId, changes);
      // An answer that is on its way may be from before the change.
      if (status.value === "pending") await refresh();
    },
  };
}
