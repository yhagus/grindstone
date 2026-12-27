import type { components } from "~/generated/api";

type SavedNode = components["schemas"]["v1NodeView"];

interface TreeRequests {
  /** Adds a folder or list as the last thing in `container`. */
  createNode(kind: NodeKind, container: ReachedEntry, name: string): Promise<SavedNode>;
  /** `updatedAt` is that of the node when the edit started. */
  renameNode(node: ReachedNode, updatedAt: string, name: string): Promise<SavedNode>;
  /** Puts `node` into `container`, directly before `beforeId` or else at the end. */
  moveNode(node: ReachedNode, container: ReachedEntry, beforeId?: string): Promise<SavedNode>;
}

/**
 * Changes the folders and lists of a workspace. When a request ends, also with a refusal,
 * `useWorkspaceTree()` has the saved state. `useTreeErrors()` explains the refusals.
 */
export function useTreeRequests(workspaceId: string): TreeRequests {
  const { $api } = useNuxtApp();

  return {
    async createNode(kind, container, name) {
      const params = { path: { workspaceId, projectId: container.projectId } };
      const options = { params, body: { name, parentId: toParentId(container) } };
      const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}";
      return kind === "folder"
        ? unwrap($api.POST(`${path}/folders`, options))
        : unwrap($api.POST(`${path}/lists`, options));
    },
    async renameNode({ kind, id }, updatedAt, name) {
      const body = { updatedAt, name };
      if (kind === "folder") {
        const params = { path: { workspaceId, folderId: id } };
        const path = "/api/v1/workspaces/{workspaceId}/folders/{folderId}";
        return unwrap($api.PATCH(path, { params, body }));
      }
      const params = { path: { workspaceId, listId: id } };
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/lists/{listId}", { params, body }),
      );
    },
    async moveNode({ kind, id, updatedAt }, container, beforeId) {
      const body = { updatedAt, parentId: toParentId(container), beforeId };
      if (kind === "folder") {
        const params = { path: { workspaceId, folderId: id } };
        const path = "/api/v1/workspaces/{workspaceId}/folders/{folderId}/move";
        return unwrap($api.POST(path, { params, body }));
      }
      const params = { path: { workspaceId, listId: id } };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/lists/{listId}/move", { params, body }),
      );
    },
  };
}

/** The API names the root of a project with an empty ID. */
function toParentId(container: ReachedEntry): string {
  return container.kind === "project" ? "" : container.id;
}
