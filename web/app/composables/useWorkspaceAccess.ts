import type { Middleware } from "openapi-fetch";

import type { components } from "~/generated/api";

/**
 * Asks again for the open workspace whenever the user may have lost it, so that an open page does not
 * outlive the membership: when the user goes to another page of the workspace or comes back to the
 * tab, and when the API answers NOT_FOUND to any request about the workspace. Such an answer means either
 * that something in it is gone or that the user is no longer a member, and only `reload` tells which.
 * The permissions of the user can also change meanwhile. `reloadPermissions` asks for them on each return to
 * the tab, when somebody else becomes the owner, because roles change hands with that, and when the API
 * refuses a favorite, because the user may then no longer open a screen.
 * The page of the workspace calls this once, for every page below it.
 */
export function useWorkspaceAccess(
  workspace: Ref<components["schemas"]["v1WorkspaceView"] | undefined>,
  reload: () => Promise<void>,
  reloadPermissions: () => Promise<void>,
): void {
  const { $api } = useNuxtApp();
  const route = useRoute();

  async function check(): Promise<void> {
    if (workspace.value) await reload();
  }

  watch([() => route.params.workspace, () => route.path], ([address], [previousAddress]) => {
    // Another address loads its workspace anyway.
    if (address === previousAddress) void check();
  });

  async function checkWithPermissions(): Promise<void> {
    if (workspace.value) await Promise.all([reload(), reloadPermissions()]);
  }

  useReadOnReturn(checkWithPermissions, 2);

  watch(workspace, (current, previous) => {
    if (current?.id === previous?.id && current?.ownerId !== previous?.ownerId) {
      void reloadPermissions();
    }
  });

  const refusalCheck: Middleware = {
    async onResponse({ response, params }) {
      if (params.path?.workspaceId !== workspace.value?.id) return;
      const refusal = await readRefusal(response);
      if (isRefusal(refusal, "NOT_FOUND")) void check();
      if (rejectedFields(refusal).includes("favorites")) void checkWithPermissions();
    },
  };
  $api.use(refusalCheck);
  onScopeDispose(() => $api.eject(refusalCheck));
}
