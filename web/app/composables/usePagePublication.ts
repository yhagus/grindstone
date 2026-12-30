/** Who can read the page besides the members who may open it. */
export function usePagePublication(workspaceId: string, pageId: string): Publication {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, pageId } };
  const address = "/api/v1/workspaces/{workspaceId}/pages/{pageId}";

  return usePublication(workspaceId, `workspace:${workspaceId}:page:${pageId}:publication`, {
    read: async () => (await unwrap($api.GET(address, { params }))).publication,
    publish: async () => (await unwrap($api.POST(`${address}/publish`, { params }))).publication,
    withdraw: async () => (await unwrap($api.POST(`${address}/withdraw`, { params }))).publication,
    listHistory: () => unwrap($api.GET(`${address}/publications`, { params })),
  });
}
