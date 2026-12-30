/** The files of an intake request. `readIsSubmitted` tells that they stay as they are. */
export function useIntakeRequestAttachments(
  workspaceId: string,
  requestId: string,
  readIsSubmitted: () => boolean,
): OwnerAttachments {
  const { $api } = useNuxtApp();
  const path = { workspaceId, requestId };
  const params = { path };
  const toFile = (attachmentId: string) => ({ params: { path: { ...path, attachmentId } } });
  const address = "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments";

  return useAttachments(
    `workspace:${workspaceId}:intake-request:${requestId}:attachments`,
    {
      list: () => unwrap($api.GET(address, { params })),
      reserve: (body) => unwrap($api.POST(address, { params, body })),
      renewLink: (id) => unwrap($api.POST(`${address}/{attachmentId}/upload-link`, toFile(id))),
      confirm: (id) => unwrap($api.POST(`${address}/{attachmentId}/confirmation`, toFile(id))),
      cancel: (id) => unwrap($api.DELETE(`${address}/{attachmentId}`, toFile(id))),
      requestDownload: (id) =>
        unwrap($api.POST(`${address}/{attachmentId}/download-link`, toFile(id))),
    },
    readIsSubmitted,
  );
}
