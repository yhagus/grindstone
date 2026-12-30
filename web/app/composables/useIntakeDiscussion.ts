interface IntakeDiscussion {
  /** The oldest first. `undefined` until they are loaded. */
  messages: ComputedRef<readonly IntakeMessage[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The messages stay when it gives no verdict. */
  reload(): Promise<void>;
  send(body: string): Promise<void>;
}

/** What the reviewers and the author of an intake request wrote to each other. It follows the changes of others. */
export function useIntakeDiscussion(workspaceId: string, requestId: string): IntakeDiscussion {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/messages";
  const params = { path: { workspaceId, requestId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:intake-request:${requestId}:messages`,
    () => loadEveryPage((query) => unwrap($api.GET(path, { params: { ...params, query } }))),
  );
  useLiveReload(workspaceId, reload, { isReadOnReturn: true });

  return {
    messages: answer,
    failure,
    reload,
    async send(body) {
      await unwrap($api.POST(path, { params, body: { body } }));
      await reload();
    },
  };
}
