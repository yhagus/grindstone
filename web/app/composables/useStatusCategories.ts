/**
 * The status categories of a workspace, which every member may read. Everyone who calls this for the same
 * workspace shares one answer.
 */
export function useStatusCategories(
  workspaceId: string,
): Catalog<StatusCategory, StatusCategoryContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load(): Promise<StatusCategory[]> {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/status-categories", { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:status-categories`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    show,
    load,
    create({ name, color, effect }) {
      const body = { name, color, ...toCategoryFlags(effect) };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/status-categories", { params, body }),
      );
    },
    change(original, { name, color, effect }) {
      const flags = effect && toCategoryFlags(effect);
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/status-categories/{categoryId}", {
          params: { path: { workspaceId, categoryId: original.id } },
          body: { updatedAt: original.updatedAt, name, color, ...flags },
        }),
      );
    },
    async remove(categoryId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/status-categories/{categoryId}", {
          params: { path: { workspaceId, categoryId } },
        }),
      );
    },
    arrange(ids, expectedIds) {
      return unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/status-categories/order", {
          params,
          body: { ids, expectedIds },
        }),
      );
    },
    blank: { name: "", color: FIRST_COLOR, effect: "not_started" },
    readContent: ({ name, color, effect }) => ({ name, color, effect }),
    most: MOST_STATUS_CATEGORIES,
    refusals: {
      changed: "STATUS_CATEGORY_CHANGED",
      nameTaken: "STATUS_CATEGORY_NAME_TAKEN",
      inUse: "STATUS_CATEGORY_IN_USE",
    },
  };
}
