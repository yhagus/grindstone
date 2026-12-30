/**
 * The intake requests that the user started in a project and that still wait for their files, the newest first.
 * `undefined` until they are loaded.
 */
export function useUnsubmittedRequests(
  workspaceId: string,
  projectId: string,
): ComputedRef<readonly IntakeRequestSummary[] | undefined> {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-requests";
  const { answer, reload } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:unsubmitted-requests`,
    () =>
      loadEveryPage((page) => {
        const query = { ...page, unsubmitted: true };
        return unwrap($api.GET(path, { params: { path: { workspaceId, projectId }, query } }));
      }),
  );
  // Another tab or device can submit one, which only the author would hear of.
  useReadOnReturn(reload);
  return answer;
}
