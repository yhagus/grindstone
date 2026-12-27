import type { Middleware } from "openapi-fetch";

/** What `useWorkspaceTree()` itself loads. To load the tree again after a refusal of these would never end. */
const TREE_SOURCES: readonly string[] = [
  "/api/v1/workspaces/{workspaceId}/tree",
  "/api/v1/workspaces/{workspaceId}/projects",
];

/** A change below these paths can change what is in the tree or what the user may do there. */
const TREE_CHANGE_PATHS =
  /^\/api\/v1\/workspaces\/\{workspaceId\}\/(projects|folders|lists|scopes|roles)(\/|$)/;

/**
 * Loads the tree of the open workspace again whenever it may have changed: when the user goes to another
 * page of the workspace or comes back to the tab, after each change of it, and when the API refuses
 * something in the workspace as hidden or forbidden. The request of a change ends only after that, so
 * whoever sent it finds the saved state in the tree, also after a refusal. The page of the workspace calls
 * this once, for every page below it.
 */
export function useTreeUpdates(): void {
  const { $api } = useNuxtApp();
  const route = useRoute();
  const workspace = useOpenWorkspace();
  const { reload } = useWorkspaceTree();

  function check(): void {
    if (workspace.value) void reload();
  }

  watch([() => route.params.workspace, () => route.path], ([address], [previousAddress]) => {
    // Another workspace loads its tree anyway.
    if (address === previousAddress) check();
  });

  onScopeDispose(onTabReturn(check));

  const changeCheck: Middleware = {
    async onResponse({ request, response, params, schemaPath }) {
      if (!workspace.value || params.path?.workspaceId !== workspace.value.id) return;
      if (request.method !== "GET" && TREE_CHANGE_PATHS.test(schemaPath)) {
        await reload();
        return;
      }
      if (TREE_SOURCES.includes(schemaPath)) return;
      const refusal = await readRefusal(response);
      if (isRefusal(refusal, "NOT_FOUND") || isRefusal(refusal, "AUTH_FORBIDDEN")) check();
    },
  };
  $api.use(changeCheck);
  onScopeDispose(() => $api.eject(changeCheck));
}
