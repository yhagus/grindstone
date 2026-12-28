import { workItemPickerMessages } from "~/messages/workItemPicker";

/** What to know of a work item that something refers to. */
export type ReferredWorkItem = Pick<WorkItem, "id" | "key" | "title">;

interface WorkItemReferences {
  /** `undefined` while it is loaded, and for one that the user cannot open. */
  findReference(id: string): ReferredWorkItem | undefined;
  /** Its key and title, or why they are not there. */
  nameReference(id: string): string;
  /** Adds a work item that is known already, so that nobody asks the API for it. */
  remember(item: ReferredWorkItem): void;
  /** Drops the name of a work item that the user may no longer view. */
  forget(id: string): void;
}

/**
 * The keys and titles of the work items with the IDs that `readIds` gives, for values that hold only IDs.
 * Everyone who shows work items of the workspace at the same time shares what is known of them.
 */
export function useWorkItemReferences(
  workspaceId: string,
  readIds: () => readonly string[],
): WorkItemReferences {
  const { $api } = useNuxtApp();
  const messages = useMessages(workItemPickerMessages);
  const { items, failedIds, requestedIds } = useSharedState(
    `workspace:${workspaceId}:work-item-references`,
    () => ({
      items: shallowReactive(new Map<string, ReferredWorkItem>()),
      failedIds: shallowReactive(new Set<string>()),
      requestedIds: new Set<string>(),
    }),
  );

  function remember({ id, key, title }: ReferredWorkItem): void {
    items.set(id, { id, key, title });
    failedIds.delete(id);
  }

  async function load(id: string): Promise<void> {
    requestedIds.add(id);
    failedIds.delete(id);
    try {
      const params = { path: { workspaceId, itemId: id } };
      remember(
        await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params })),
      );
    } catch {
      // The value can stay without its name. The next change of the IDs asks again.
      failedIds.add(id);
    } finally {
      requestedIds.delete(id);
    }
  }

  watch(
    readIds,
    (ids) => {
      for (const id of ids) {
        if (!items.has(id) && !requestedIds.has(id)) void load(id);
      }
    },
    { immediate: true },
  );

  return {
    findReference: (id) => items.get(id),
    nameReference(id) {
      const item = items.get(id);
      if (item) return nameWorkItem(item);
      return failedIds.has(id) ? messages.value.unnamed : messages.value.loading;
    },
    remember,
    forget(id) {
      // A value that still names it says that it cannot be shown.
      if (items.delete(id)) failedIds.add(id);
    },
  };
}
