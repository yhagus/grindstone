/**
 * The priorities of a workspace, the most urgent first, which every member may read. Everyone who calls
 * this for the same workspace shares one answer.
 */
export function useWorkItemPriorities(
  workspaceId: string,
): Catalog<WorkItemPriority, WorkItemPriorityContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load(): Promise<WorkItemPriority[]> {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-item-priorities", { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:work-item-priorities`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    show,
    load,
    create(content) {
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-item-priorities", {
          params,
          body: content,
        }),
      );
    },
    change(original, edits) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/work-item-priorities/{priorityId}", {
          params: { path: { workspaceId, priorityId: original.id } },
          body: { ...edits, updatedAt: original.updatedAt },
        }),
      );
    },
    async remove(priorityId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/work-item-priorities/{priorityId}", {
          params: { path: { workspaceId, priorityId } },
        }),
      );
    },
    arrange(ids, expectedIds) {
      return unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/work-item-priorities/order", {
          params,
          body: { ids, expectedIds },
        }),
      );
    },
    blank: { name: "", icon: "", color: FIRST_COLOR },
    readContent: ({ name, icon, color }) => ({ name, icon, color }),
    most: MOST_WORK_ITEM_PRIORITIES,
    iconKind: "work_item_priority",
    refusals: {
      changed: "WORK_ITEM_PRIORITY_CHANGED",
      nameTaken: "WORK_ITEM_PRIORITY_NAME_TAKEN",
      inUse: "WORK_ITEM_PRIORITY_IN_USE",
    },
  };
}
