import type { Middleware } from "openapi-fetch";

import type { components } from "~/generated/api";

/**
 * Asks again for the open workspace when the API answers 404 to any request about it. That means
 * either that something in it is gone or that the user is no longer a member, and only `reload` tells
 * which. The page of the workspace calls this once, for every page below it.
 */
export function useWorkspaceAccess(
  workspace: Ref<components["schemas"]["v1WorkspaceView"] | undefined>,
  reload: () => Promise<void>,
): void {
  const { $api } = useNuxtApp();

  const accessCheck: Middleware = {
    onResponse({ response, params }) {
      if (response.status !== 404 || !workspace.value) return;
      if (params.path?.workspaceId === workspace.value.id) void reload();
    },
  };

  $api.use(accessCheck);
  onScopeDispose(() => $api.eject(accessCheck));
}
