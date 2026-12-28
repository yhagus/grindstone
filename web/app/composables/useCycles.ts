interface LoadedCycles {
  /** By their dates. `undefined` until they are loaded. */
  cycles: ComputedRef<readonly Cycle[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The cycles stay when it gives no verdict. */
  reload(): Promise<void>;
  create(content: CycleContent): Promise<Cycle>;
}

/** The cycles of a project that the user finds. Everyone who calls this for the same project shares one answer. */
export function useCycles(workspaceId: string, projectId: string): LoadedCycles {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, projectId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:cycles`,
    () =>
      unwrap($api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles", { params })),
  );

  return {
    cycles: answer,
    failure,
    reload,
    create: (body) =>
      unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles", { params, body }),
      ),
  };
}
