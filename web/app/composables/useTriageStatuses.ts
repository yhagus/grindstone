/**
 * The triage statuses of a workspace, which every member may read. There is one of each kind, so nobody adds or
 * deletes any. Everyone who calls this for the same workspace shares one answer.
 */
export function useTriageStatuses(
  workspaceId: string,
): EditableCatalog<TriageStatus, TriageStatusContent> {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/triage-statuses";
  const params = { path: { workspaceId } };

  function load(): Promise<TriageStatus[]> {
    return unwrap($api.GET(path, { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:triage-statuses`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    show,
    load,
    change(original, edits) {
      return unwrap(
        $api.PATCH(`${path}/{statusId}`, {
          params: { path: { workspaceId, statusId: original.id } },
          body: { ...edits, updatedAt: original.updatedAt },
        }),
      );
    },
    arrange(ids, expectedIds) {
      return unwrap($api.PUT(`${path}/order`, { params, body: { ids, expectedIds } }));
    },
    readContent: ({ name, color }) => ({ name, color }),
    refusals: { changed: "TRIAGE_STATUS_CHANGED", nameTaken: "TRIAGE_STATUS_NAME_TAKEN" },
  };
}
