interface LoadedProgress {
  /** `undefined` until it is loaded. */
  progress: ComputedRef<ItemProgress | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The progress stays when it gives no verdict. */
  reload(): Promise<void>;
}

/** How far the work items of a project are, as far as the user may view them. */
export function useProjectProgress(workspaceId: string, projectId: string): LoadedProgress {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, projectId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:progress`,
    () =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/progress", { params }),
      ),
  );
  return { progress: answer, failure, reload };
}
