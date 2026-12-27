import type { Middleware } from "openapi-fetch";

/** Asking for the own permissions is what `onRefused` does, so a refusal of that must not repeat it. */
const OWN_PERMISSIONS_PATH =
  "/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions";

/**
 * Calls `onRefused` when the API answers AUTH_FORBIDDEN to a request about the workspace, which means
 * that the user lost a permission or the ownership: nobody is offered what the API refuses this way. The
 * refused request ends after `onRefused`, so that nobody reads its general explanation on an outdated
 * page.
 */
export function useRefusedAccess(workspaceId: string, onRefused: () => Promise<void>): void {
  const { $api } = useNuxtApp();

  const refusalCheck: Middleware = {
    async onResponse({ response, params, schemaPath }) {
      if (params.path?.workspaceId !== workspaceId || schemaPath === OWN_PERMISSIONS_PATH) return;
      if (isRefusal(await readRefusal(response), "AUTH_FORBIDDEN")) await onRefused();
    },
  };

  $api.use(refusalCheck);
  onScopeDispose(() => $api.eject(refusalCheck));
}
