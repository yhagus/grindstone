/**
 * The estimation scales of a workspace, in their order, which every member may read. Everyone who calls
 * this for the same workspace shares one answer.
 */
export function useEstimationScales(
  workspaceId: string,
): Catalog<EstimationScale, EstimationScaleContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load(): Promise<EstimationScale[]> {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/estimation-scales", { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:estimation-scales`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    show,
    load,
    create({ name, kind, values }) {
      const body = { name, kind, values: toStoredValues(kind, values) };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/estimation-scales", { params, body }),
      );
    },
    change(original, { name, values }) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/estimation-scales/{scaleId}", {
          params: { path: { workspaceId, scaleId: original.id } },
          body: {
            updatedAt: original.updatedAt,
            name,
            // The API replaces the whole list.
            values: values && toStoredValues(original.kind, values),
          },
        }),
      );
    },
    async remove(scaleId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/estimation-scales/{scaleId}", {
          params: { path: { workspaceId, scaleId } },
        }),
      );
    },
    blank: BLANK_ESTIMATION_SCALE,
    readContent: readEstimationScaleContent,
    most: MOST_ESTIMATION_SCALES,
    rebase: rebaseEstimationScale,
    refusals: {
      changed: "ESTIMATION_SCALE_CHANGED",
      nameTaken: "ESTIMATION_SCALE_NAME_TAKEN",
      inUse: "ESTIMATION_SCALE_IN_USE",
    },
  };
}
