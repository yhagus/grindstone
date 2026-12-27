interface StatusCategoryRequests {
  /** All categories of the workspace in their order. */
  loadCategories(): Promise<StatusCategory[]>;
  /** Adds a category as the last one. */
  createCategory(content: StatusCategoryContent): Promise<StatusCategory>;
  /** Changes what `edits` holds. `original` is the state that the edit started from. */
  changeCategory(
    original: StatusCategory,
    edits: Partial<StatusCategoryContent>,
  ): Promise<StatusCategory>;
  /** `expectedIds` is the order that the user started from. */
  arrangeCategories(ids: string[], expectedIds: string[]): Promise<StatusCategory[]>;
  deleteCategory(categoryId: string): Promise<void>;
}

/** Reads and changes the status categories of a workspace. */
export function useStatusCategoryRequests(workspaceId: string): StatusCategoryRequests {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  return {
    loadCategories() {
      return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/status-categories", { params }));
    },
    createCategory({ name, color, effect }) {
      const body = { name, color, ...toCategoryFlags(effect) };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/status-categories", { params, body }),
      );
    },
    changeCategory(original, { name, color, effect }) {
      const flags = effect && toCategoryFlags(effect);
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/status-categories/{categoryId}", {
          params: { path: { workspaceId, categoryId: original.id } },
          body: { updatedAt: original.updatedAt, name, color, ...flags },
        }),
      );
    },
    arrangeCategories(ids, expectedIds) {
      return unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/status-categories/order", {
          params,
          body: { ids, expectedIds },
        }),
      );
    },
    async deleteCategory(categoryId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/status-categories/{categoryId}", {
          params: { path: { workspaceId, categoryId } },
        }),
      );
    },
  };
}
