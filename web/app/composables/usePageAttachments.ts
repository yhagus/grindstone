/** The files of a page. `readCanEdit` tells whether the user may change its text now. */
export function usePageAttachments(
  workspaceId: string,
  pageId: string,
  readCanEdit: () => boolean,
): OwnerAttachments {
  const { $api } = useNuxtApp();
  const path = { workspaceId, pageId };
  const params = { path };
  const toFile = (attachmentId: string) => ({ params: { path: { ...path, attachmentId } } });
  const address = "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments";

  return useAttachments(
    `workspace:${workspaceId}:page:${pageId}:attachments`,
    {
      list: () => unwrap($api.GET(address, { params })),
      reserve: (body) => unwrap($api.POST(address, { params, body })),
      renewLink: (id) => unwrap($api.POST(`${address}/{attachmentId}/upload-link`, toFile(id))),
      confirm: (id) => unwrap($api.POST(`${address}/{attachmentId}/confirmation`, toFile(id))),
      cancel: (id) => unwrap($api.DELETE(`${address}/{attachmentId}`, toFile(id))),
      requestDownload: (id) =>
        unwrap($api.POST(`${address}/{attachmentId}/download-link`, toFile(id))),
    },
    () => !readCanEdit(),
  );
}
