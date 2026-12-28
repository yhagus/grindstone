interface CycleMembership {
  /** Adds all of the work items or none. */
  add(cycleId: string, itemIds: readonly string[]): Promise<Cycle>;
  remove(cycleId: string, itemId: string): Promise<void>;
}

/** The requests that put work items into the cycles of a project and take them out. */
export function useCycleMembership(workspaceId: string, projectId: string): CycleMembership {
  const { $api } = useNuxtApp();

  return {
    add(cycleId, itemIds) {
      const params = { path: { workspaceId, projectId, cycleId } };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/items", {
          params,
          body: { itemIds: [...itemIds] },
        }),
      );
    },
    async remove(cycleId, itemId) {
      const params = { path: { workspaceId, projectId, cycleId, itemId } };
      await unwrap(
        $api.DELETE(
          "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/items/{itemId}",
          { params },
        ),
      );
    },
  };
}
