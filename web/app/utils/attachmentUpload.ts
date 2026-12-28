export type UploadState =
  /** Why the file cannot be attached. Nothing was sent. */
  | { step: "refused"; refusal: FileRefusal }
  | { step: "waiting" }
  /** `sentShare` is the part of the bytes that is sent, from 0 to 1. */
  | { step: "sending"; sentShare: number }
  /** The bytes are sent, and the API checks them. */
  | { step: "confirming" }
  | { step: "cancelling" }
  | { step: "failed"; reason: unknown };

/** How far an upload got, which is where another attempt goes on. */
type UploadProgress =
  | { reached: "nothing" }
  /** The API keeps room for the file. The attachment will have the ID of this reservation. */
  | { reached: "reservation"; reservationId: string }
  /** The storage has all bytes, so that only the confirmation is missing. */
  | { reached: "transfer"; reservationId: string }
  /** The confirmation is on its way or got lost, so nobody knows whether the file is attached. */
  | { reached: "confirmation"; reservationId: string };

/** A file that the user chose and that is not attached yet. */
export interface AttachmentUpload {
  readonly id: number;
  readonly file: File;
  readonly state: UploadState;
  readonly progress: UploadProgress;
}

/** The upload as those see it who carry it out. */
export interface OngoingUpload extends AttachmentUpload {
  readonly contentType: string;
  state: UploadState;
  progress: UploadProgress;
  /** Stops the transfer and everything after it. Each attempt has one of its own. */
  controller: AbortController;
  /** The last request for room. It sets `progress`. */
  reserving: Promise<unknown>;
}

/** The steps in which leaving would interrupt an upload. After a failure, there is nothing left to interrupt. */
const RUNNING_STEPS: readonly UploadState["step"][] = ["waiting", "sending", "confirming"];

export function isUploadRunning({ step }: UploadState): boolean {
  return RUNNING_STEPS.includes(step);
}

/** What came of an attempt to cancel. "unknown" leaves the upload there, as failed. */
export type CancelOutcome = "cancelled" | "attached" | "unknown";

/** Refusals after which the reservation is of no more use. The cleanup removes one that expired. */
const RESERVATION_ENDS = ["ATTACHMENT_EXPIRED", "ATTACHMENT_MISMATCH", "NOT_FOUND"] as const;

/** The reservation of the upload, as long as it can be completed. */
export function findReservation({ progress }: AttachmentUpload): string | undefined {
  return progress.reached === "nothing" ? undefined : progress.reservationId;
}

/**
 * Attaches the file, from where the attempt before it stopped, and keeps `state` and `progress` up to
 * date. It throws why that failed, for `noteFailure()`, or the reason of the abort.
 */
export async function completeUpload(
  upload: OngoingUpload,
  attachments: WorkItemAttachments,
): Promise<void> {
  const { signal } = upload.controller;
  let { progress } = upload;
  if (progress.reached === "nothing" || progress.reached === "reservation") {
    progress = await sendBytes(upload, attachments);
  }
  signal.throwIfAborted();
  await confirm(upload, progress, attachments);
}

async function sendBytes(
  upload: OngoingUpload,
  attachments: WorkItemAttachments,
): Promise<Extract<UploadProgress, { reached: "transfer" }>> {
  const { signal } = upload.controller;
  upload.state = { step: "sending", sentShare: 0 };
  const link = await reserveLink(upload, attachments);
  await sendFile(upload.file, link, {
    signal,
    onProgress(sentShare) {
      if (!signal.aborted) upload.state = { step: "sending", sentShare };
    },
  });
  const progress = { reached: "transfer", reservationId: link.id } as const;
  upload.progress = progress;
  return progress;
}

function reserveLink(
  upload: OngoingUpload,
  attachments: WorkItemAttachments,
): ReturnType<WorkItemAttachments["reserve"]> {
  const reservationId = findReservation(upload);
  if (reservationId) return attachments.renewLink(reservationId);
  const reserving = attachments.reserve(upload.file, upload.contentType).then((link) => {
    upload.progress = { reached: "reservation", reservationId: link.id };
    return link;
  });
  upload.reserving = reserving;
  return reserving;
}

async function confirm(
  upload: OngoingUpload,
  before: Extract<UploadProgress, { reached: "transfer" | "confirmation" }>,
  attachments: WorkItemAttachments,
): Promise<void> {
  const { reservationId } = before;
  upload.state = { step: "confirming" };
  upload.progress = { reached: "confirmation", reservationId };
  try {
    await attachments.confirm(reservationId);
  } catch (error) {
    if (isVerdict(error)) upload.progress = { reached: "transfer", reservationId };
    // The API did nothing this time, which says nothing about an earlier attempt.
    else if (isTurnedAway(error)) upload.progress = before;
    throw error;
  }
}

/** Whether the API answered that it cannot handle the request now, for want of the storage or of patience. */
function isTurnedAway(error: unknown): boolean {
  return isRefusal(error, "SERVICE_UNAVAILABLE") || isRefusal(error, "RATE_LIMITED");
}

/** Shows why the upload failed, and forgets the progress that the next attempt cannot build on. */
export function noteFailure(upload: OngoingUpload, reason: unknown): void {
  const reservationId = findReservation(upload);
  if (RESERVATION_ENDS.some((code) => isRefusal(reason, code))) {
    upload.progress = { reached: "nothing" };
  } else if (reservationId && isRefusal(reason, "ATTACHMENT_NOT_UPLOADED")) {
    upload.progress = { reached: "reservation", reservationId };
  }
  upload.state = { step: "failed", reason };
}

/** Stops the upload and tells the API, which alone knows whether a confirmation came first. */
export async function cancelUpload(
  upload: OngoingUpload,
  attachments: WorkItemAttachments,
): Promise<CancelOutcome> {
  upload.controller.abort(new Error("The upload is cancelled"));
  upload.state = { step: "cancelling" };
  // Without the ID, the reservation would hold its room until it expires.
  await upload.reserving.catch(() => undefined);
  const reservationId = findReservation(upload);
  if (!reservationId) return "cancelled";
  try {
    await attachments.cancel(reservationId);
    return "cancelled";
  } catch (error) {
    if (isRefusal(error, "ATTACHMENT_COMPLETE")) return "attached";
    // Without a confirmation, the file is not attached, whatever the API could not say.
    if (isVerdict(error) || upload.progress.reached !== "confirmation") return "cancelled";
    upload.state = { step: "failed", reason: error };
    return "unknown";
  }
}
