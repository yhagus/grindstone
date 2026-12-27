import type { components } from "~/generated/api";

type SavedNode = components["schemas"]["v1NodeView"];

interface EntryChanges {
  /** That of the entry when the edit started. */
  updatedAt: string;
  name?: string;
  icon?: string;
}

interface TreeRequests {
  /** Adds a folder or list as the last thing in `container`. */
  createNode(kind: NodeKind, container: ReachedEntry, name: string): Promise<SavedNode>;
  /** Changes the name or icon of a project, folder or list. */
  changeEntry(entry: ReachedEntry, changes: EntryChanges): Promise<{ name: string }>;
  /** Puts `node` into `container`, directly before `beforeId` or else at the end. */
  moveNode(node: ReachedNode, container: ReachedEntry, beforeId?: string): Promise<SavedNode>;
  /**
   * Restricts `folder` to those with a role in it, or lets people inherit there again. `updatedAt` is that
   * of the folder when the edit started.
   */
  restrictFolder(folder: ReachedNode, updatedAt: string, restricted: boolean): Promise<SavedNode>;
}

/**
 * Changes what is in the tree of a workspace. When a request ends, also with a refusal,
 * `useWorkspaceTree()` has the saved state. `useTreeErrors()` explains the refusals.
 */
export function useTreeRequests(workspace: MaybeRefOrGetter<string>): TreeRequests {
  const { $api } = useNuxtApp();

  return {
    async createNode(kind, container, name) {
      const workspaceId = toValue(workspace);
      const params = { path: { workspaceId, projectId: container.projectId } };
      const options = { params, body: { name, parentId: toParentId(container) } };
      const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}";
      return kind === "folder"
        ? unwrap($api.POST(`${path}/folders`, options))
        : unwrap($api.POST(`${path}/lists`, options));
    },
    async changeEntry({ kind, id }, body) {
      const workspaceId = toValue(workspace);
      if (kind === "project") {
        const params = { path: { workspaceId, projectId: id } };
        const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}";
        return unwrap($api.PATCH(path, { params, body }));
      }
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
    async restrictFolder({ id }, updatedAt, restricted) {
      const params = { path: { workspaceId: toValue(workspace), folderId: id } };
      const path = "/api/v1/workspaces/{workspaceId}/folders/{folderId}/restriction";
      return unwrap($api.PUT(path, { params, body: { updatedAt, restricted } }));
    },
    async moveNode({ kind, id, updatedAt }, container, beforeId) {
      const workspaceId = toValue(workspace);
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
