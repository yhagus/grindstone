import type { components } from "~/generated/api";

/** Every role of the workspace by name, for those who may assign them. */
export function useWorkspaceRoles(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"]>,
) {
  const { $api } = useNuxtApp();
  return useAssignerList(workspace, "roles", (query) => {
    const params = { path: { workspaceId: toValue(workspace).id }, query };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/roles", { params }));
  });
}
