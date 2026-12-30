/**
 * The intake requests that the user started on this device in a project and that still wait for their files.
 * `undefined` until the API said what became of them.
 */
export function useUnsubmittedRequests(
  workspaceId: string,
  projectId: string,
): ComputedRef<readonly IntakeRequest[] | undefined> {
  const { $api } = useNuxtApp();
  const profile = useLoadedProfile();

  const requestIds = computed(() =>
    unsubmittedRequests.value
      .filter((each) => each.workspaceId === workspaceId && each.projectId === projectId)
      .filter(({ userId }) => userId === profile.value?.id)
      .map(({ requestId }) => requestId),
  );

  async function find(requestId: string): Promise<IntakeRequest[]> {
    const params = { path: { workspaceId, requestId } };
    const path = "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}";
    try {
      const request = await unwrap($api.GET(path, { params }));
      if (!request.submittedAt) return [request];
      forgetUnsubmittedRequest(requestId);
    } catch (failure) {
      if (isRefusal(failure, "NOT_FOUND")) forgetUnsubmittedRequest(requestId);
    }
    return [];
  }

  const { data } = useAsyncData(
    `workspace:${workspaceId}:project:${projectId}:unsubmitted-requests`,
    async () => (await Promise.all(requestIds.value.map(find))).flat(),
    { watch: [() => requestIds.value.join()] },
  );
  return computed(() => data.value ?? undefined);
}
