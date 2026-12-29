import type { components } from "~/generated/api";

type SavedNode = components["schemas"]["v1NodeView"];
type SavedPage = components["schemas"]["v1PageView"];

export interface NewPage {
  title: string;
  /** `private` is for the user alone. */
  visibility: "inherited" | "private";
  /** What the page starts with. Without it, the page is empty. */
  templateId?: string;
}

interface EntryChanges {
  /** That of the entry when the edit started. */
  updatedAt: string;
  name?: string;
  icon?: string;
}

interface TreeRequests {
  /** Adds a folder or list as the last thing in `container`. */
  createNode(
    kind: Exclude<NodeKind, "page">,
    container: ReachedEntry,
    name: string,
  ): Promise<SavedNode>;
  /** Adds a page of the user as the last one in `container`. */
  createPage(container: TreeEntry, page: NewPage): Promise<SavedPage>;
  /** Changes the name or icon of a project, folder, list or page. */
  changeEntry(entry: ReachedEntry, changes: EntryChanges): Promise<{ name: string }>;
  /**
   * Gives `list` a workflow of its own, or with an empty `workflowId` lets it follow its project again.
   * `updatedAt` is that of the list when the edit started, and `fields` come from `useWorkflowSwitch()`.
   */
  chooseWorkflow(
    list: ReachedNode,
    updatedAt: string,
    workflowId: string,
    fields: WorkflowSwitchFields,
  ): Promise<SavedNode>;
  /** Puts `node` into `container`, directly before `beforeId` or else at the end. */
  moveNode(node: ReachedNode, container: TreeEntry, beforeId?: string): Promise<void>;
  /**
   * Restricts `folder` to those with a role in it, or lets people inherit there again. `updatedAt` is that
   * of the folder when the edit started.
   */
  restrictFolder(folder: ReachedNode, updatedAt: string, restricted: boolean): Promise<SavedNode>;
  /** Sets `project` aside or ends that. `updatedAt` is that of the project when the edit started. */
  setArchived(project: ReachedEntry, updatedAt: string, isArchived: boolean): Promise<void>;
  /** Moves an entry to the Trash with everything in it. */
  trashEntry(entry: ReachedEntry): Promise<void>;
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
    async createPage(container, page) {
      const params = { path: { workspaceId: toValue(workspace) } };
      const body = { ...page, ...toPagePlace(container) };
      return unwrap($api.POST("/api/v1/workspaces/{workspaceId}/pages", { params, body }));
    },
    async changeEntry({ kind, id }, body) {
      const workspaceId = toValue(workspace);
      if (kind === "page") {
        const { name, ...changes } = body;
        const params = { path: { workspaceId, pageId: id } };
        const path = "/api/v1/workspaces/{workspaceId}/pages/{pageId}";
        const { title } = await unwrap(
          $api.PATCH(path, { params, body: { ...changes, title: name } }),
        );
        return { name: title };
      }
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
    async chooseWorkflow({ id }, updatedAt, workflowId, fields) {
      const params = { path: { workspaceId: toValue(workspace), listId: id } };
      const path = "/api/v1/workspaces/{workspaceId}/lists/{listId}";
      return unwrap($api.PATCH(path, { params, body: { ...fields, updatedAt, workflowId } }));
    },
    async restrictFolder({ id }, updatedAt, restricted) {
      const params = { path: { workspaceId: toValue(workspace), folderId: id } };
      const path = "/api/v1/workspaces/{workspaceId}/folders/{folderId}/restriction";
      return unwrap($api.PUT(path, { params, body: { updatedAt, restricted } }));
    },
    async setArchived({ id }, updatedAt, isArchived) {
      const params = { path: { workspaceId: toValue(workspace), projectId: id } };
      const options = { params, body: { updatedAt } };
      const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}";
      await (isArchived
        ? unwrap($api.POST(`${path}/archive`, options))
        : unwrap($api.POST(`${path}/unarchive`, options)));
    },
    async trashEntry({ kind, id }) {
      const workspaceId = toValue(workspace);
      const path = "/api/v1/workspaces/{workspaceId}";
      if (kind === "project") {
        const params = { path: { workspaceId, projectId: id } };
        await unwrap($api.DELETE(`${path}/projects/{projectId}`, { params }));
      } else if (kind === "folder") {
        const params = { path: { workspaceId, folderId: id } };
        await unwrap($api.DELETE(`${path}/folders/{folderId}`, { params }));
      } else if (kind === "page") {
        const params = { path: { workspaceId, pageId: id } };
        await unwrap($api.DELETE(`${path}/pages/{pageId}`, { params }));
      } else {
        const params = { path: { workspaceId, listId: id } };
        await unwrap($api.DELETE(`${path}/lists/{listId}`, { params }));
      }
    },
    async moveNode({ kind, id, updatedAt }, container, beforeId) {
      const workspaceId = toValue(workspace);
      if (kind === "page") {
        const params = { path: { workspaceId, pageId: id } };
        const body = { updatedAt, ...toPagePlace(container), beforeId };
        await unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/pages/{pageId}/move", { params, body }),
        );
        return;
      }
      const body = { updatedAt, parentId: toParentId(container), beforeId };
      if (kind === "folder") {
        const params = { path: { workspaceId, folderId: id } };
        const path = "/api/v1/workspaces/{workspaceId}/folders/{folderId}/move";
        await unwrap($api.POST(path, { params, body }));
        return;
      }
      const params = { path: { workspaceId, listId: id } };
      await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/lists/{listId}/move", { params, body }),
      );
    },
  };
}

/** The API names the root of a project with an empty ID. For pages, `toPagePlace()` says more. */
export function toParentId(container: TreeEntry): string {
  return container.kind === "project" ? "" : container.id;
}

/** How the API names the project, folder or page that holds a page. */
export function toPagePlace({ kind, id }: TreeEntry): Pick<SavedPage, "parentKind" | "parentId"> {
  if (kind === "list") throw new Error("A list holds no pages");
  return { parentKind: kind, parentId: id };
}
