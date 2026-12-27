import type { components } from "~/generated/api";

/**
 * Who holds which roles in the whole workspace, for those who may assign them. Members without a role are
 * missing.
 */
export function useWorkspaceAssignments(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"]>,
) {
  const { $api } = useNuxtApp();
  return useAssignerList(workspace, "assignments", (query) => {
    const { id } = toValue(workspace);
    // The scope of the whole workspace has the ID of the workspace.
    const params = { path: { workspaceId: id, scopeId: id }, query };
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/scopes/{scopeId}/assignments", { params }),
    );
  });
}
