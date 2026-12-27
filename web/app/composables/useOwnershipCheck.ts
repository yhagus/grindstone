import type { Middleware } from "openapi-fetch";

/**
 * Calls `onRefused` when the API answers AUTH_FORBIDDEN to a request about the workspace, which means
 * that the user no longer owns it: only the owner is offered what the API can refuse this way. The refused
 * request ends after `onRefused`, so that nobody reads its general explanation on an outdated page.
 */
export function useOwnershipCheck(workspaceId: string, onRefused: () => Promise<void>): void {
  const { $api } = useNuxtApp();

  const ownershipCheck: Middleware = {
    async onResponse({ response, params }) {
      if (params.path?.workspaceId !== workspaceId) return;
      if (isRefusal(await readRefusal(response), "AUTH_FORBIDDEN")) await onRefused();
    },
  };

  $api.use(ownershipCheck);
  onScopeDispose(() => $api.eject(ownershipCheck));
}
