import type { components } from "~/generated/api";

interface WorkspaceRoles extends AssignerList<WorkspaceRole> {
  /** Loads the roles again and takes those that were deleted out of `selectedIds`. */
  dropDeleted(selectedIds: Ref<string[]>): Promise<void>;
}

/**
 * Every role of the workspace by name, for those who may assign them. `ownPermissions` are those of the
 * user where they assign them. Without it, the ones in the whole workspace count.
 */
export function useWorkspaceRoles(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"]>,
  ownPermissions?: MaybeRefOrGetter<readonly WorkspacePermission[]>,
): WorkspaceRoles {
  const { $api } = useNuxtApp();
  const list = useAssignerList(
    workspace,
    "roles",
    (query) => {
      const params = { path: { workspaceId: toValue(workspace).id }, query };
      return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/roles", { params }));
    },
    ownPermissions,
  );

  async function dropDeleted(selectedIds: Ref<string[]>): Promise<void> {
    await list.reload();
    const existing = new Set(list.items.value?.map(({ id }) => id));
    selectedIds.value = selectedIds.value.filter((id) => existing.has(id));
    // Whoever watches the selection is done before the caller goes on.
    await nextTick();
  }

  return { ...list, dropDeleted };
}
