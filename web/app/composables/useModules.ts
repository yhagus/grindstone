interface LoadedModules {
  /** By name. `undefined` until they are loaded. */
  modules: ComputedRef<readonly Module[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The modules stay when it gives no verdict. */
  reload(): Promise<void>;
  create(content: ModuleContent): Promise<Module>;
}

/**
 * The modules of a project that the user finds, either the archived ones or the others. Everyone who calls
 * this for the same ones shares one answer.
 */
export function useModules(
  workspaceId: string,
  projectId: string,
  isArchived = false,
): LoadedModules {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules";
  const params = { path: { workspaceId, projectId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:modules:${isArchived ? "archived" : "active"}`,
    () => unwrap($api.GET(path, { params: { ...params, query: { archived: isArchived } } })),
  );

  return {
    modules: answer,
    failure,
    reload,
    create: ({ name, ...others }) =>
      unwrap($api.POST(path, { params, body: { name, ...toModuleBody(others) } })),
  };
}
