import type { components } from "~/generated/api";

interface TrashRequests {
  loadPage(page: number): Promise<components["schemas"]["v1ListTrashResponse"]>;
  /** Brings `item` back to where it was, or as the last thing into `container`. */
  restoreItem(item: TrashedItem, container?: ReachedEntry): Promise<void>;
  /** Deletes `item` for good, with everything that is still in it. */
  purgeItem(item: TrashedItem): Promise<void>;
  /** Changes how long the workspace keeps everything in the Trash. */
  changeRetention(retentionDays: number): Promise<components["schemas"]["v1TrashSettings"]>;
}

/**
 * Reads and changes the Trash of a workspace. When a restoration ends, also with a refusal,
 * `useWorkspaceTree()` has the saved state.
 */
export function useTrashRequests(workspaceId: string): TrashRequests {
  const { $api } = useNuxtApp();
  const trashPath = "/api/v1/workspaces/{workspaceId}/trash";

  return {
    async loadPage(page) {
      return unwrap($api.GET(trashPath, { params: { path: { workspaceId }, query: { page } } }));
    },
    async restoreItem({ id }, container) {
      const params = { path: { workspaceId, deletionId: id } };
      const body = { parentId: container && toParentId(container) };
      await unwrap($api.POST(`${trashPath}/{deletionId}/restore`, { params, body }));
    },
    async purgeItem({ id }) {
      const params = { path: { workspaceId, deletionId: id } };
      await unwrap($api.DELETE(`${trashPath}/{deletionId}`, { params }));
    },
    async changeRetention(retentionDays) {
      const params = { path: { workspaceId } };
      const body = { retentionDays };
      return unwrap($api.PATCH(`${trashPath}-settings`, { params, body }));
    },
  };
}
