import type { components } from "~/generated/api";

interface LoadedCycle {
  /** `undefined` until it is loaded. */
  cycle: ComputedRef<Cycle | undefined>;
  /** Nothing is there for this user. Whether the cycle exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The cycle stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the cycle as a change left it. */
  show(current: Cycle): Promise<void>;
  /** Asks the API without showing the answer. */
  load(): Promise<Cycle>;
  change(updatedAt: string, edits: Partial<CycleContent>): Promise<Cycle>;
  start(): Promise<Cycle>;
  remove(): Promise<void>;
  loadItems(page: number): Promise<components["schemas"]["v1ListCycleItemsResponse"]>;
}

/** One cycle of a project. Everyone who calls this for the same one shares the answer. */
export function useCycle(workspaceId: string, projectId: string, cycleId: string): LoadedCycle {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}";
  const params = { path: { workspaceId, projectId, cycleId } };

  function load(): Promise<Cycle> {
    return unwrap($api.GET(path, { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:cycle:${cycleId}`,
    load,
  );
  // The API refuses an address that no cycle can have as invalid.
  const isUnavailable = computed(
    () =>
      isRefusal(failure.value, "NOT_FOUND") ||
      isRefusal(failure.value, "VALIDATION_FAILED") ||
      isRefusal(failure.value, "BAD_REQUEST"),
  );

  return {
    cycle: answer,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : failure.value)),
    reload,
    show,
    load,
    change: (updatedAt, edits) =>
      unwrap($api.PATCH(path, { params, body: { ...edits, updatedAt } })),
    start: () =>
      unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/start", {
          params,
        }),
      ),
    async remove() {
      await unwrap($api.DELETE(path, { params }));
    },
    loadItems: (page) =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/items", {
          params: { ...params, query: { page } },
        }),
      ),
  };
}
