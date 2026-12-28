type GrantCondition = HeldPermission["conditions"][number];

/** The permissions about whole work items that no answer about a work item mentions. */
export type WorkItemPermission = Extract<
  WorkspacePermission,
  "work_item.edit_sub_items" | "work_item.archive" | "work_item.delete"
>;

export interface WorkItemRights {
  /**
   * Whether to offer what needs `permission` for `item`, which can also be archived. The API checks each
   * change itself.
   */
  can(permission: WorkItemPermission, item: WorkItem): boolean;
}

/**
 * What the user may do with the work items that `readItems` gives, as far as `permissions` decide it. The
 * tree knows only what they may do with every work item of a list. For the others, this asks whether their
 * roles count for work items that they created or that are assigned to them.
 */
export function useWorkItemRights(
  workspaceId: string,
  permissions: readonly WorkItemPermission[],
  readItems: () => readonly WorkItem[],
): WorkItemRights {
  const { tree } = useWorkspaceTree();
  const profile = useLoadedProfile();

  /** The projects and folders that hold lists in which the user may not do all of it with everything. */
  const conditionalPlaces = computed(() => {
    const places = new Map<string, TreeEntry>();
    for (const { listId } of readItems()) {
      const list = tree.value?.find(listId);
      if (!list?.containerId) continue;
      if (permissions.every((permission) => list.permissions.includes(permission))) continue;
      const place = tree.value?.find(list.containerId);
      if (place) places.set(place.id, place);
    }
    return [...places.values()];
  });

  const readHeldPermissions = usePlacePermissions(workspaceId, () => conditionalPlaces.value);

  function isMet(condition: GrantCondition, { createdBy, assignees }: WorkItem): boolean {
    const userId = profile.value?.id;
    switch (condition) {
      case "ALL":
        return true;
      case "CREATED_BY_ME":
        return userId !== undefined && createdBy?.id === userId;
      case "ASSIGNED_TO_ME":
        return Boolean(assignees?.some(({ id }) => id === userId));
    }
  }

  return {
    can(permission, item) {
      const list = tree.value?.find(item.listId);
      if (!tree.value || !list) return false;
      // Only a deletion is possible in an archived project.
      if (permission !== "work_item.delete" && findArchivedProject(tree.value, list)) return false;
      if (permission === "work_item.edit_sub_items" && item.archivedAt) return false;
      if (list.permissions.includes(permission)) return true;
      const held = readHeldPermissions(list.containerId ?? "") ?? [];
      const conditions = held.find(({ name }) => name === permission)?.conditions ?? [];
      return conditions.some((condition) => isMet(condition, item));
    },
  };
}
