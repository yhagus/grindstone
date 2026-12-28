interface LoadedCycleSettings {
  /** `undefined` until they are loaded. */
  settings: ComputedRef<CycleSettings | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The settings stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the settings as a change left them. */
  show(current: CycleSettings): Promise<void>;
  /** Asks the API without showing the answer. */
  load(): Promise<CycleSettings>;
  allowParallelCycles(updatedAt: string, isAllowed: boolean): Promise<CycleSettings>;
}

/** How a project plans its cycles. Their `updatedAt` is that of the project. */
export function useCycleSettings(workspaceId: string, projectId: string): LoadedCycleSettings {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycle-settings";
  const params = { path: { workspaceId, projectId } };

  function load(): Promise<CycleSettings> {
    return unwrap($api.GET(path, { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:cycle-settings`,
    load,
  );

  return {
    settings: answer,
    failure,
    reload,
    show,
    load,
    allowParallelCycles: (updatedAt, isAllowed) =>
      unwrap($api.PUT(path, { params, body: { updatedAt, allowsParallelCycles: isAllowed } })),
  };
}
