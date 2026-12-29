/** The files of the open work item, which has the ID `itemId`. */
export function useWorkItemAttachments(
  workspaceId: string,
  openItem: OpenWorkItem,
  itemId: string,
): OwnerAttachments {
  const { $api } = useNuxtApp();
  const path = { workspaceId, itemId };
  const params = { path };
  const toFile = (attachmentId: string) => ({ params: { path: { ...path, attachmentId } } });
  const address = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments";

  return useAttachments(
    `workspace:${workspaceId}:work-item:${itemId}:attachments`,
    {
      list: () => unwrap($api.GET(address, { params })),
      reserve: (body) => unwrap($api.POST(address, { params, body })),
      renewLink: (id) => unwrap($api.POST(`${address}/{attachmentId}/upload-link`, toFile(id))),
      confirm: (id) => unwrap($api.POST(`${address}/{attachmentId}/confirmation`, toFile(id))),
      cancel: (id) => unwrap($api.DELETE(`${address}/{attachmentId}`, toFile(id))),
      requestDownload: (id) =>
        unwrap($api.POST(`${address}/{attachmentId}/download-link`, toFile(id))),
    },
    () => openItem.isReadOnly.value,
  );
}
