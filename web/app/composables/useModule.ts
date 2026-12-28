import type { components } from "~/generated/api";

interface LoadedModule {
  /** `undefined` until it is loaded. */
  module: ComputedRef<Module | undefined>;
  /** Nothing is there for this user. Whether the module exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The module stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the module as a change left it. */
  show(current: Module): Promise<void>;
  /** Asks the API without showing the answer. */
  load(): Promise<Module>;
  change(updatedAt: string, edits: Partial<ModuleContent>): Promise<Module>;
  archive(updatedAt: string): Promise<Module>;
  unarchive(updatedAt: string): Promise<Module>;
  remove(): Promise<void>;
  loadItems(page: number): Promise<components["schemas"]["v1ListModuleItemsResponse"]>;
}

/** One module of a project. Everyone who calls this for the same one shares the answer. */
export function useModule(workspaceId: string, projectId: string, moduleId: string): LoadedModule {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}";
  const params = { path: { workspaceId, projectId, moduleId } };

  function load(): Promise<Module> {
    return unwrap($api.GET(path, { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:module:${moduleId}`,
    load,
  );
  // The API refuses an address that no module can have as invalid.
  const isUnavailable = computed(
    () =>
      isRefusal(failure.value, "NOT_FOUND") ||
      isRefusal(failure.value, "VALIDATION_FAILED") ||
      isRefusal(failure.value, "BAD_REQUEST"),
  );

  return {
    module: answer,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : failure.value)),
    reload,
    show,
    load,
    change: (updatedAt, edits) =>
      unwrap($api.PATCH(path, { params, body: { ...toModuleBody(edits), updatedAt } })),
    archive: (updatedAt) => unwrap($api.POST(`${path}/archive`, { params, body: { updatedAt } })),
    unarchive: (updatedAt) =>
      unwrap($api.POST(`${path}/unarchive`, { params, body: { updatedAt } })),
    async remove() {
      await unwrap($api.DELETE(path, { params }));
    },
    loadItems: (page) =>
      unwrap($api.GET(`${path}/items`, { params: { ...params, query: { page } } })),
  };
}
