/** How long a workspace keeps the versions of pages that have no name. Every member may know that. */
export function usePageVersionSettings(workspaceId: string) {
  const { $api } = useNuxtApp();
  const address = "/api/v1/workspaces/{workspaceId}/page-version-settings";
  const params = { path: { workspaceId } };

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:page-version-settings`,
    () => unwrap($api.GET(address, { params })),
  );
  return {
    settings: answer,
    failure,
    reload,
    async changeRetention(retentionDays: number): Promise<void> {
      await show(await unwrap($api.PATCH(address, { params, body: { retentionDays } })));
    },
  };
}
