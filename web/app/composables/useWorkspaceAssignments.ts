import type { components } from "~/generated/api";

/**
 * Who holds which roles at `scope` itself, for those who may assign them there. Members without a role
 * there are missing.
 */
export function useWorkspaceAssignments(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"]>,
  scope: MaybeRefOrGetter<AssignmentScope>,
) {
  const { $api } = useNuxtApp();
  return useAssignerList(
    workspace,
    `assignments:${toValue(scope).id}`,
    (query) => {
      const path = { workspaceId: toValue(workspace).id, scopeId: toValue(scope).id };
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/scopes/{scopeId}/assignments", {
          params: { path, query },
        }),
      );
    },
    () => toValue(scope).ownPermissions,
  );
}
