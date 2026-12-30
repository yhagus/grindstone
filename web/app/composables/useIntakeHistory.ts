interface IntakeHistory {
  /** The newest first. `undefined` until they are loaded. */
  entries: ComputedRef<readonly IntakeHistoryEntry[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The entries stay when it gives no verdict. */
  reload(): Promise<void>;
}

/** What was decided about an intake request. It follows the changes of others. */
export function useIntakeHistory(workspaceId: string, requestId: string): IntakeHistory {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/history";
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:intake-request:${requestId}:history`,
    () => unwrap($api.GET(path, { params: { path: { workspaceId, requestId } } })),
  );
  useLiveReload(workspaceId, reload, { isReadOnReturn: true });
  return { entries: answer, failure, reload };
}
