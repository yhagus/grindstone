import type { components } from "~/generated/api";

type GrantCondition =
  components["schemas"]["EffectivePermissionsViewPermission"]["conditions"][number];

const EDIT_SUB_ITEMS = "work_item.edit_sub_items";

interface SubItemRights {
  /** Whether to offer changes of the parent and the sub-items of `item`. The API checks each change itself. */
  canEditSubItems(item: WorkItem): boolean;
}

/**
 * What the user may do with the hierarchy of the work items that `readItems` gives. The tree knows only what
 * they may do with every work item of a list. For the others, this asks whether their roles count for work
 * items that they created or that are assigned to them.
 */
export function useSubItemRights(
  workspaceId: string,
  readItems: () => readonly WorkItem[],
): SubItemRights {
  const { $api } = useNuxtApp();
  const { tree } = useWorkspaceTree();
  const profile = useLoadedProfile();
  const conditionsByPlace = shallowReactive(new Map<string, readonly GrantCondition[]>());
  /** A refusal loads the tree again, so to ask again whenever the tree changes would never end. */
  const refusedPlaceIds = new Set<string>();
  let lastLoad = 0;

  /** The projects and folders that hold lists in which the user may not edit the sub-items of everything. */
  const conditionalPlaces = computed(() => {
    const places = new Map<string, TreeEntry>();
    for (const { listId } of readItems()) {
      const list = tree.value?.find(listId);
      if (!list?.containerId || list.permissions.includes(EDIT_SUB_ITEMS)) continue;
      const place = tree.value?.find(list.containerId);
      if (place) places.set(place.id, place);
    }
    return [...places.values()];
  });

  /** `undefined` when the API gives no verdict. */
  async function askConditions(
    { id, kind }: TreeEntry,
    userId: string,
  ): Promise<readonly GrantCondition[] | undefined> {
    if (kind === "list") return [];
    const params = {
      path: { workspaceId, userId },
      query: { resourceKind: kind, resourceId: id },
    };
    try {
      const { permissions } = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", {
          params,
        }),
      );
      return permissions.find(({ name }) => name === EDIT_SUB_ITEMS)?.conditions ?? [];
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
        const conditions = await askConditions(place, userId);
        if (conditions && current === lastLoad) conditionsByPlace.set(place.id, conditions);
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
    canEditSubItems(item) {
      const list = tree.value?.find(item.listId);
      if (!tree.value || !list || findArchivedProject(tree.value, list)) return false;
      if (list.permissions.includes(EDIT_SUB_ITEMS)) return true;
      const conditions = conditionsByPlace.get(list.containerId ?? "") ?? [];
      return conditions.some((condition) => isMet(condition, item));
    },
  };
}
