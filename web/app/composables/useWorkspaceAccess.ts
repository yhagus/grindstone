import type { Middleware } from "openapi-fetch";

import type { components } from "~/generated/api";

/**
 * Asks again for the open workspace whenever the user may have lost it, so that an open page does not
 * outlive the membership: when the user goes to another page of the workspace or comes back to the
 * tab, and when the API answers NOT_FOUND to any request about the workspace. Such an answer means either
 * that something in it is gone or that the user is no longer a member, and only `reload` tells which.
 * The permissions of the user can also change meanwhile. `reloadPermissions` asks for them on each return to
 * the tab and when somebody else becomes the owner, because roles change hands with that.
 * The page of the workspace calls this once, for every page below it.
 */
export function useWorkspaceAccess(
  workspace: Ref<components["schemas"]["v1WorkspaceView"] | undefined>,
  reload: () => Promise<void>,
  reloadPermissions: () => Promise<void>,
): void {
  const { $api } = useNuxtApp();
  const route = useRoute();

  function check(): void {
    if (workspace.value) void reload();
  }

  watch([() => route.params.workspace, () => route.path], ([address], [previousAddress]) => {
    // Another address loads its workspace anyway.
    if (address === previousAddress) check();
  });

  function checkOnReturn(): void {
    check();
    if (workspace.value) void reloadPermissions();
  }

  onScopeDispose(onTabReturn(checkOnReturn));

  watch(workspace, (current, previous) => {
    if (current?.id === previous?.id && current?.ownerId !== previous?.ownerId) {
      void reloadPermissions();
    }
  });

  const refusalCheck: Middleware = {
    async onResponse({ response, params }) {
      if (params.path?.workspaceId !== workspace.value?.id) return;
      if (isRefusal(await readRefusal(response), "NOT_FOUND")) check();
    },
  };
  $api.use(refusalCheck);
  onScopeDispose(() => $api.eject(refusalCheck));
}
