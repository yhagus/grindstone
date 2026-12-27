import type { Middleware } from "openapi-fetch";

const PERMISSIONS_PATH = "/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions";

/**
 * Calls `onRefused` when the API answers AUTH_FORBIDDEN to a request about the workspace, which means
 * that the user lost a permission or the ownership: nobody is offered what the API refuses this way. The
 * refused request ends after `onRefused`, so that nobody reads its general explanation on an outdated
 * page. `onRefused` asks for the permissions of `userId`, the signed-in user, so a refusal of that does
 * not call it again.
 */
export function useRefusedAccess(
  workspaceId: string,
  userId: Ref<string | undefined>,
  onRefused: () => Promise<void>,
): void {
  const { $api } = useNuxtApp();

  const refusalCheck: Middleware = {
    async onResponse({ request, response, params, schemaPath }) {
      if (params.path?.workspaceId !== workspaceId) return;
      const isAboutOwnPermissions =
        request.method === "GET" &&
        schemaPath === PERMISSIONS_PATH &&
        params.path.userId === userId.value;
      if (isAboutOwnPermissions) return;
      if (isRefusal(await readRefusal(response), "AUTH_FORBIDDEN")) await onRefused();
    },
  };

  $api.use(refusalCheck);
  onScopeDispose(() => $api.eject(refusalCheck));
}
