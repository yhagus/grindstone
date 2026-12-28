import type { components } from "~/generated/api";

type HeldPermission = components["schemas"]["EffectivePermissionsViewPermission"];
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
  const { $api } = useNuxtApp();
  const { tree } = useWorkspaceTree();
  const profile = useLoadedProfile();
  const heldByPlace = shallowReactive(new Map<string, readonly HeldPermission[]>());
  /** A refusal loads the tree again, so to ask again whenever the tree changes would never end. */
  const refusedPlaceIds = new Set<string>();
  let lastLoad = 0;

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

  /** `undefined` when the API gives no verdict. */
  async function askPermissions(
    { id, kind }: TreeEntry,
    userId: string,
  ): Promise<readonly HeldPermission[] | undefined> {
    if (kind === "list") return [];
    const params = {
      path: { workspaceId, userId },
      query: { resourceKind: kind, resourceId: id },
    };
    try {
      const answer = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", {
          params,
        }),
      );
      return answer.permissions;
    } catch (failure) {
      if (!isVerdict(failure)) return undefined;
      refusedPlaceIds.add(id);
      return [];
    }
  }

  async function load(): Promise<void> {
    lastLoad += 1;
    const current = lastLoad;
    const userId = profile.value?.id;
    if (!userId) return;
    const places = conditionalPlaces.value.filter(({ id }) => !refusedPlaceIds.has(id));
    await Promise.all(
      places.map(async (place) => {
        const held = await askPermissions(place, userId);
        if (held && current === lastLoad) heldByPlace.set(place.id, held);
      }),
    );
  }

  watch(
    [
      () => conditionalPlaces.value.map(({ id }) => id).join(),
      // The roles of the user can have changed whenever the tree is loaded again.
      tree,
      () => profile.value?.id,
    ],
    () => void load(),
    { immediate: true },
  );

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
      const held = heldByPlace.get(list.containerId ?? "") ?? [];
      const conditions = held.find(({ name }) => name === permission)?.conditions ?? [];
      return conditions.some((condition) => isMet(condition, item));
    },
  };
}
