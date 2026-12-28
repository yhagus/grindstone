interface LoadedCycleReport {
  /** `undefined` until it is loaded. */
  report: ComputedRef<CycleReport | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The report stays when it gives no verdict. */
  reload(): Promise<void>;
}

/** The workload and the scope changes of a cycle, as far as the user may view its work items. */
export function useCycleReport(
  workspaceId: string,
  projectId: string,
  cycleId: string,
): LoadedCycleReport {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, projectId, cycleId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:cycle:${cycleId}:report`,
    () =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/report", {
          params,
        }),
      ),
  );
  return { report: answer, failure, reload };
}
