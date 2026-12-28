interface WorkItemRelationships {
  /** `undefined` until they are loaded. */
  relationships: ComputedRef<ItemRelationships | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The relationships stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Whether to offer changes. A link needs the right at its other end too, which only the API checks. */
  canEdit: ComputedRef<boolean>;
  /** Both changes end once everything shows the state after them, also after a refusal. */
  link(relationship: NewRelationship): Promise<Relationship>;
  unlink(relationshipId: string): Promise<void>;
}

/**
 * The relationships of the open work item, which has the ID `itemId`. Everyone who calls this for the same
 * one shares the answer.
 */
export function useWorkItemRelationships(
  workspaceId: string,
  openItem: OpenWorkItem,
  itemId: string,
): WorkItemRelationships {
  const { $api } = useNuxtApp();
  const path = { workspaceId, workItemId: itemId };

  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:work-item:${itemId}:relationships`,
    () =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/relationships", {
          params: { path },
        }),
      ),
  );

  useLiveItems(
    workspaceId,
    () =>
      answer.value?.groups.flatMap(({ relationships }) =>
        relationships.map(({ item }) => item.id),
      ) ?? [],
    reload,
  );

  async function change<Result>(send: () => Promise<Result>): Promise<Result> {
    try {
      return await openItem.changeBeside(send);
    } finally {
      await reload();
    }
  }

  return {
    relationships: answer,
    failure,
    reload,
    canEdit: computed(() => Boolean(answer.value?.canEdit && !openItem.isReadOnly.value)),
    link: (relationship) =>
      change(() =>
        unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/relationships", {
            params: { path },
            body: relationship,
          }),
        ),
      ),
    async unlink(relationshipId) {
      await change(() =>
        unwrap(
          $api.DELETE(
            "/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/relationships/{relationshipId}",
            { params: { path: { ...path, relationshipId } } },
          ),
        ),
      );
    },
  };
}
