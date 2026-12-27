/**
 * The work item types of a workspace, which every member may read. Everyone who calls this for the same
 * workspace shares one answer.
 */
export function useWorkItemTypes(workspaceId: string): Catalog<WorkItemType, WorkItemTypeContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load(): Promise<WorkItemType[]> {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-item-types", { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:work-item-types`,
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
        $api.POST("/api/v1/workspaces/{workspaceId}/work-item-types", { params, body: content }),
      );
    },
    change(original, edits) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/work-item-types/{typeId}", {
          params: { path: { workspaceId, typeId: original.id } },
          body: { ...edits, updatedAt: original.updatedAt },
        }),
      );
    },
    async remove(typeId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/work-item-types/{typeId}", {
          params: { path: { workspaceId, typeId } },
        }),
      );
    },
    arrange(ids, expectedIds) {
      return unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/work-item-types/order", {
          params,
          body: { ids, expectedIds },
        }),
      );
    },
    blank: { name: "", icon: "", color: FIRST_COLOR, description: "" },
    readContent: ({ name, icon, color, description }) => ({ name, icon, color, description }),
    most: MOST_WORK_ITEM_TYPES,
    iconKind: "work_item_type",
    refusals: {
      changed: "WORK_ITEM_TYPE_CHANGED",
      nameTaken: "WORK_ITEM_TYPE_NAME_TAKEN",
      inUse: "WORK_ITEM_TYPE_IN_USE",
    },
  };
}
