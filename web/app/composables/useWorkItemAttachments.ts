import type { components } from "~/generated/api";

type UploadLink = components["schemas"]["v1AttachmentUpload"];

/** What the API says about the files, and the reservations that `limits.availableBytes` includes. */
interface CountedAttachments {
  attachments: Attachments;
  countedReservations: ReadonlySet<string>;
}

export interface WorkItemAttachments {
  /** The newest first. `undefined` until they are loaded. */
  files: ComputedRef<readonly Attachment[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The files stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Whether to offer to add files. The API checks each itself. */
  canAdd: ComputedRef<boolean>;
  /** `undefined` while the user may not add files, and in an installation without object storage. */
  limits: ComputedRef<AttachmentLimits | undefined>;
  /** Whether `limits` already leaves out the room that the reservation holds. */
  isCounted(reservationId: string): boolean;
  /** Reserves room for a file. Nobody sees it before `confirm()`. */
  reserve(file: File, contentType: string): Promise<UploadLink>;
  /** Another link for the same reservation. */
  renewLink(reservationId: string): Promise<UploadLink>;
  /** Completes the attachment once its bytes are sent, and shows it. Repeating this changes nothing. */
  confirm(reservationId: string): Promise<void>;
  /** Gives the room back. The API refuses this with `ATTACHMENT_COMPLETE` after a confirmation. */
  cancel(reservationId: string): Promise<void>;
  /** Lets the browser save the file. */
  download(attachmentId: string): Promise<void>;
}

/** The files of the open work item, which has the ID `itemId`. */
export function useWorkItemAttachments(
  workspaceId: string,
  openItem: OpenWorkItem,
  itemId: string,
): WorkItemAttachments {
  const { $api } = useNuxtApp();
  const path = { workspaceId, itemId };
  const reservationIds = new Set<string>();

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:work-item:${itemId}:attachments`,
    async (): Promise<CountedAttachments> => {
      // The answer may miss a reservation that is made while it is on its way.
      const countedReservations = new Set(reservationIds);
      const attachments = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments", {
          params: { path },
        }),
      );
      return { attachments, countedReservations };
    },
  );
  const canAdd = computed(() =>
    Boolean(answer.value?.attachments.canAdd && !openItem.isReadOnly.value),
  );

  /** Shows the file at once, whatever becomes of the next answer, which also has the room that is left. */
  async function showConfirmed(confirmed: Attachment): Promise<void> {
    if (!answer.value) return;
    const { attachments, countedReservations } = answer.value;
    const others = attachments.items.filter(({ id }) => id !== confirmed.id);
    await show({
      attachments: { ...attachments, items: [confirmed, ...others] },
      countedReservations,
    });
  }

  return {
    files: computed(() => answer.value?.attachments.items),
    failure,
    reload,
    canAdd,
    limits: computed(() => (canAdd.value ? answer.value?.attachments.limits : undefined)),
    isCounted: (reservationId) => Boolean(answer.value?.countedReservations.has(reservationId)),
    async reserve({ name, size }, contentType) {
      const link = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments", {
          params: { path },
          body: { name, contentType, sizeBytes: size },
        }),
      );
      reservationIds.add(link.id);
      return link;
    },
    renewLink: (attachmentId) =>
      unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}/upload-link",
          { params: { path: { ...path, attachmentId } } },
        ),
      ),
    async confirm(attachmentId) {
      const confirmed = await unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}/confirmation",
          { params: { path: { ...path, attachmentId } } },
        ),
      );
      await showConfirmed(confirmed);
    },
    async cancel(attachmentId) {
      await unwrap(
        $api.DELETE(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}",
          { params: { path: { ...path, attachmentId } } },
        ),
      );
    },
    async download(attachmentId) {
      const { url } = await unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}/download-link",
          { params: { path: { ...path, attachmentId } } },
        ),
      );
      startDownload(url);
    },
  };
}
