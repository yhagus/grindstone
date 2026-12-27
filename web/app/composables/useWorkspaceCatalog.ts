/** Every permission that roles of the workspace can give, in the order in which pages list them. */
export function useWorkspaceCatalog(workspaceId: string) {
  const { $api } = useNuxtApp();
  return useAsyncData(`workspace:${workspaceId}:permission-catalog`, () =>
    unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/permissions", {
        params: { path: { workspaceId } },
      }),
    ),
  );
}
