import type { Middleware } from "openapi-fetch";

/** What `useWorkspaceTree()` itself loads. To load it again after a refusal of this would never end. */
const TREE_PATH = "/api/v1/workspaces/{workspaceId}/tree";

/**
 * A change below these paths can change what is in the tree or what the user may do there. In a workflow,
 * only what gives transitions to roles or takes them away does.
 */
const TREE_CHANGE_PATHS =
  /^\/api\/v1\/workspaces\/\{workspaceId\}\/((projects|folders|lists|pages|trash|scopes|roles)(\/|$)|workflows\/\{workflowId\}\/(grants|retirement|transitions\/\{transitionId\})$)/;

/**
 * Loads the tree of the open workspace again whenever it may have changed: when the user goes to another
 * page of the workspace or comes back to the tab, after each change of it, and when the API refuses
 * something in the workspace as hidden or forbidden. The request of a change ends only after that, so
 * whoever sent it finds the saved state in the tree, also after a refusal. When the tree could not be loaded
 * after a change, `<TreeNotice>` says so until it is. The page of the workspace calls this once, for every
 * page below it.
 */
export function useTreeUpdates(): void {
  const { $api } = useNuxtApp();
  const route = useRoute();
  const workspace = useOpenWorkspace();
  const { reload, isOutdated } = useWorkspaceTree();
  const { problem, reportProblem, clearNotice } = useTreeNotice();

  async function check(): Promise<void> {
    if (workspace.value) await reload();
  }

  watch([() => route.params.workspace, () => route.path], ([address], [previousAddress]) => {
    // Another workspace loads its tree anyway.
    if (address === previousAddress) void check();
  });

  useReadOnReturn(check);

  watch(isOutdated, (isStillOutdated) => {
    if (!isStillOutdated && problem.value?.kind === "not-refreshed") clearNotice();
  });

  const changeCheck: Middleware = {
    async onResponse({ request, response, params, schemaPath }) {
      const workspaceId = params.path?.workspaceId;
      if (!workspace.value || workspaceId !== workspace.value.id) return;
      if (request.method !== "GET" && TREE_CHANGE_PATHS.test(schemaPath)) {
        await reload();
        // The user may have gone to another workspace meanwhile.
        const isStillOpen = workspaceId === workspace.value?.id;
        if (isStillOpen && isOutdated.value) reportProblem({ kind: "not-refreshed" });
        return;
      }
      if (schemaPath === TREE_PATH) return;
      const refusal = await readRefusal(response);
      if (isRefusal(refusal, "NOT_FOUND") || isRefusal(refusal, "AUTH_FORBIDDEN")) void check();
    },
  };
  $api.use(changeCheck);
  onScopeDispose(() => $api.eject(changeCheck));
}
