interface WorkflowList {
  /** By name. `undefined` until they are loaded. */
  workflows: Ref<Workflow[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * Every workflow of the workspace, to choose one for a project or list. Nothing is loaded while
 * `mayRead` is false. Whoever may make such a choice may read them.
 */
export function useWorkflowList(
  workspaceId: string,
  mayRead: MaybeRefOrGetter<boolean> = true,
): WorkflowList {
  const { loadWorkflows } = useWorkflowRequests(workspaceId);
  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:every-workflow`,
    (): Promise<Workflow[]> => keepWithoutVerdict(loadEveryPage(loadWorkflows), () => data.value),
    { deep: false, enabled: () => toValue(mayRead), watch: [() => toValue(mayRead)] },
  );

  return {
    workflows: data,
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
