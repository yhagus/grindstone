/**
 * The kinds of relationships of a workspace, the oldest first, which every member may read. Everyone who
 * calls this for the same workspace shares one answer.
 */
export function useRelationshipKinds(
  workspaceId: string,
): Catalog<RelationshipKind, RelationshipKindContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load(): Promise<RelationshipKind[]> {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/relationship-kinds", { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:relationship-kinds`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    show,
    load,
    create({ name, inverseName, isDirectional }) {
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/relationship-kinds", {
          params,
          // The user may have entered a second name before they chose that there is only one.
          body: { name, isDirectional, inverseName: isDirectional ? inverseName : undefined },
        }),
      );
    },
    change(original, { name, inverseName }) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/relationship-kinds/{kindId}", {
          params: { path: { workspaceId, kindId: original.id } },
          body: { name, inverseName, updatedAt: original.updatedAt },
        }),
      );
    },
    async remove(kindId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/relationship-kinds/{kindId}", {
          params: { path: { workspaceId, kindId } },
        }),
      );
    },
    blank: { name: "", inverseName: "", isDirectional: false },
    readContent: ({ name, inverseName, isDirectional }) => ({ name, inverseName, isDirectional }),
    most: MOST_RELATIONSHIP_KINDS,
    refusals: {
      changed: "RELATIONSHIP_KIND_CHANGED",
      nameTaken: "RELATIONSHIP_KIND_NAME_TAKEN",
      inUse: "RELATIONSHIP_KIND_IN_USE",
    },
  };
}
