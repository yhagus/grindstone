import type { components } from "~/generated/api";

type UploadLink = components["schemas"]["v1AttachmentUpload"];
type DownloadLink = components["schemas"]["v1AttachmentDownload"];

/** The operations of the API for the files of one work item or page. */
interface AttachmentRequests {
  list(): Promise<Attachments>;
  reserve(body: { name: string; contentType: string; sizeBytes: number }): Promise<UploadLink>;
  renewLink(attachmentId: string): Promise<UploadLink>;
  confirm(attachmentId: string): Promise<Attachment>;
  cancel(attachmentId: string): Promise<unknown>;
  requestDownload(attachmentId: string): Promise<DownloadLink>;
}

/** What the API says about the files, and the reservations that `limits.availableBytes` includes. */
interface CountedAttachments {
  attachments: Attachments;
  countedReservations: ReadonlySet<string>;
}

/** The files of a work item or page, as `useAttachmentUploads()` and the texts use them. */
export interface OwnerAttachments {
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
  /** A link to the bytes, for a short time. Whoever knows it can use it, so it belongs in no text or log. */
  requestLink(attachmentId: string): Promise<DownloadLink>;
  /** Lets the browser save the file. */
  download(attachmentId: string): Promise<void>;
}

/**
 * The files behind `requests`. Everybody with the same `key` shares one answer. `readIsReadOnly` tells that the
 * user may not add any, whatever the answer says.
 */
export function useAttachments(
  key: string,
  requests: AttachmentRequests,
  readIsReadOnly: () => boolean,
): OwnerAttachments {
  const reservationIds = new Set<string>();

  const { answer, failure, reload, show } = useSharedAnswer(
    key,
    async (): Promise<CountedAttachments> => {
      // The answer may miss a reservation that is made while it is on its way.
      const countedReservations = new Set(reservationIds);
      return { attachments: await requests.list(), countedReservations };
    },
  );
  const canAdd = computed(() => Boolean(answer.value?.attachments.canAdd && !readIsReadOnly()));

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
      const link = await requests.reserve({ name, contentType, sizeBytes: size });
      reservationIds.add(link.id);
      return link;
    },
    renewLink: (reservationId) => requests.renewLink(reservationId),
    async confirm(reservationId) {
      await showConfirmed(await requests.confirm(reservationId));
    },
    async cancel(reservationId) {
      await requests.cancel(reservationId);
    },
    requestLink: (attachmentId) => requests.requestDownload(attachmentId),
    async download(attachmentId) {
      const { url } = await requests.requestDownload(attachmentId);
      startDownload(url);
    },
  };
}
