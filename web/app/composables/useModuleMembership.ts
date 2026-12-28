interface ModuleMembership {
  /** Adds all of the work items or none. */
  add(moduleId: string, itemIds: readonly string[]): Promise<Module>;
  remove(moduleId: string, itemId: string): Promise<void>;
}

/** The requests that put work items into the modules of a project and take them out. */
export function useModuleMembership(workspaceId: string, projectId: string): ModuleMembership {
  const { $api } = useNuxtApp();

  return {
    add(moduleId, itemIds) {
      const params = { path: { workspaceId, projectId, moduleId } };
      return unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/items",
          {
            params,
            body: { itemIds: [...itemIds] },
          },
        ),
      );
    },
    async remove(moduleId, itemId) {
      const params = { path: { workspaceId, projectId, moduleId, itemId } };
      await unwrap(
        $api.DELETE(
          "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/items/{itemId}",
          { params },
        ),
      );
    },
  };
}
