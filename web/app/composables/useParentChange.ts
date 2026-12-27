import { subItemMessages } from "~/messages/subItems";

interface ParentChange {
  /**
   * Nests a work item, as the user last saw it, below the one with `parentId`, or below none when that is
   * empty. Send it with `changeBeside()` of the open work item, because each one involved gets another
   * `updatedAt`.
   */
  changeParent(item: Pick<WorkItem, "id" | "updatedAt">, parentId: string): Promise<void>;
  /** Why the API refused that, unless the reason has nothing to do with the hierarchy. */
  explainRefusal(error: unknown): string | undefined;
}

export function useParentChange(workspaceId: string): ParentChange {
  const { $api } = useNuxtApp();
  const messages = useMessages(subItemMessages);

  return {
    async changeParent({ id, updatedAt }, parentId) {
      await unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/parent", {
          params: { path: { workspaceId, itemId: id } },
          body: { updatedAt, parentId },
        }),
      );
    },
    explainRefusal(error) {
      const { cycle, changed, forbidden, parentRefused } = messages.value.refused;
      if (isRefusal(error, "WORK_ITEM_CYCLE")) return cycle;
      if (isRefusal(error, "WORK_ITEM_CHANGED")) return changed;
      if (isRefusal(error, "AUTH_FORBIDDEN")) return forbidden;
      return rejectedFields(error).includes("parentId") ? parentRefused : undefined;
    },
  };
}
