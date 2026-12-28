interface WorkItemDrafts {
  /** The last changed first, without descriptions and custom fields. `undefined` until they are loaded. */
  drafts: ComputedRef<WorkItemDraft[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
  remove(draftId: string): Promise<void>;
}

function toDraftsKey(workspaceId: string): string {
  return `workspace:${workspaceId}:work-item-drafts`;
}

/** The drafts of the user in the workspace. */
export function useWorkItemDrafts(workspaceId: string): WorkItemDrafts {
  const { $api } = useNuxtApp();
  const { answer, failure, reload, show } = useSharedAnswer(
    toDraftsKey(workspaceId),
    (): Promise<WorkItemDraft[]> =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-item-drafts", {
          params: { path: { workspaceId } },
        }),
      ),
  );

  return {
    drafts: answer,
    failure,
    reload,
    async remove(draftId) {
      const params = { path: { workspaceId, draftId } };
      try {
        await unwrap(
          $api.DELETE("/api/v1/workspaces/{workspaceId}/work-item-drafts/{draftId}", { params }),
        );
      } catch (refusal) {
        // It became a work item or was deleted in another tab, so it is gone as the user wants.
        if (!isRefusal(refusal, "NOT_FOUND")) throw refusal;
      }
      await show((answer.value ?? []).filter(({ id }) => id !== draftId));
    },
  };
}

/** Loads the drafts again if the open page shows them. */
export async function reloadWorkItemDrafts(workspaceId: string): Promise<void> {
  await refreshNuxtData(toDraftsKey(workspaceId));
}
