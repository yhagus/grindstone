/** How many files are on their way at once. The others wait. */
const MOST_AT_ONCE = 3;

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

/** The steps in which leaving would interrupt an upload. After a failure, there is nothing left to interrupt. */
const RUNNING_STEPS: readonly UploadState["step"][] = ["waiting", "sending", "confirming"];

/** A file that the user chose and that is not attached yet. */
export interface AttachmentUpload {
  readonly id: number;
  readonly file: File;
  readonly state: UploadState;
  /** Whether a confirmation is on its way or got lost, so that nobody knows whether the file is attached. */
  readonly isOutcomeUnknown: boolean;
}

/** What came of an attempt to cancel. "unknown" leaves the upload there, as failed. */
export type CancelOutcome = "cancelled" | "attached" | "unknown";

interface AttachmentUploads {
  uploads: Readonly<ShallowRef<readonly AttachmentUpload[]>>;
  /** The limits for the next file, less the room for files that wait or that the API did not count yet. */
  remainingLimits: ComputedRef<AttachmentLimits | undefined>;
  /** Checks the files and starts to send those that fit. */
  add(files: readonly File[]): void;
  /** Goes on where the upload failed. A living reservation stays the same, so no file is attached twice. */
  retry(upload: AttachmentUpload): void;
  /** Ends the upload and gives its room back. Never throws. */
  cancel(upload: AttachmentUpload): Promise<CancelOutcome>;
}

interface Upload extends AttachmentUpload {
  readonly contentType: string;
  state: UploadState;
  /** Stops the transfer and everything after it. Each attempt has one of its own. */
  controller: AbortController;
  /** The last request for room. It sets `reservationId`. */
  reserving: Promise<unknown>;
  /** The attachment that the API reserved, as long as it can be completed. */
  reservationId?: string;
  /** Whether the storage has all bytes, so that only the confirmation is missing. */
  isSent: boolean;
  isOutcomeUnknown: boolean;
}

/** Refusals after which the reservation is of no more use. The cleanup removes one that expired. */
const RESERVATION_ENDS = ["ATTACHMENT_EXPIRED", "ATTACHMENT_MISMATCH", "NOT_FOUND"] as const;

/**
 * Sends files for the open work item, straight to the object storage, a few at a time. `onAttached` gets
 * the name of each file that is attached. Whatever is not attached when the
 * calling component goes is cancelled, so ask the user before that.
 */
export function useAttachmentUploads(
  attachments: WorkItemAttachments,
  openItem: OpenWorkItem,
  onAttached: (name: string) => void,
): AttachmentUploads {
  const uploads = shallowRef<readonly Upload[]>([]);
  let lastId = 0;

  function track(file: File, contentType: string, state: UploadState): void {
    lastId += 1;
    const upload: Upload = shallowReactive({
      id: lastId,
      file,
      contentType,
      state,
      controller: new AbortController(),
      reserving: Promise.resolve(),
      isSent: false,
      isOutcomeUnknown: false,
    });
    uploads.value = [...uploads.value, upload];
  }

  function remove(upload: Upload): void {
    uploads.value = uploads.value.filter((other) => other !== upload);
  }

  function isTracked(upload: Upload): boolean {
    return uploads.value.includes(upload);
  }

  /** The confirmation, an attempt to cancel and a new list can each find out first that the file is attached. */
  function settleAttached(upload: Upload): void {
    if (!isTracked(upload)) return;
    onAttached(upload.file.name);
    remove(upload);
    // The history has another entry. Unsaved edits stay on top of what this loads.
    void openItem.reload();
  }

  // An attachment keeps the ID of its reservation, so a later answer can tell what became of an upload.
  watch(attachments.files, (files = []) => {
    const ids = new Set(files.map(({ id }) => id));
    for (const upload of uploads.value) {
      if (upload.isOutcomeUnknown && ids.has(upload.reservationId ?? "")) settleAttached(upload);
    }
  });

  /** The room that the API does not know about yet. */
  const uncountedBytes = computed(() =>
    uploads.value
      .filter(({ state, reservationId }) => {
        if (reservationId) return !attachments.isCounted(reservationId);
        return state.step === "waiting" || state.step === "sending";
      })
      .reduce((sum, { file }) => sum + file.size, 0),
  );
  const remainingLimits = computed(() => {
    const limits = attachments.limits.value;
    if (!limits) return undefined;
    const availableBytes = Math.max(limits.availableBytes - uncountedBytes.value, 0);
    return { ...limits, availableBytes };
  });

  async function reserveLink(
    upload: Upload,
  ): Promise<{ url: string; headers: Record<string, string> }> {
    if (upload.reservationId) return attachments.renewLink(upload.reservationId);
    const reserving = attachments.reserve(upload.file, upload.contentType).then((link) => {
      upload.reservationId = link.id;
      return link;
    });
    upload.reserving = reserving;
    return reserving;
  }

  async function sendBytes(upload: Upload, signal: AbortSignal): Promise<void> {
    upload.state = { step: "sending", sentShare: 0 };
    const link = await reserveLink(upload);
    await sendFile(upload.file, link, {
      signal,
      onProgress(sentShare) {
        if (!signal.aborted) upload.state = { step: "sending", sentShare };
      },
    });
    upload.isSent = true;
  }

  async function confirm(upload: Upload): Promise<void> {
    if (!upload.reservationId) throw new Error("There is no reservation to confirm");
    upload.state = { step: "confirming" };
    const wasOutcomeUnknown = upload.isOutcomeUnknown;
    upload.isOutcomeUnknown = true;
    try {
      await attachments.confirm(upload.reservationId);
    } catch (error) {
      if (isVerdict(error)) upload.isOutcomeUnknown = false;
      // The API did nothing this time, which says nothing about an earlier attempt.
      else if (isTurnedAway(error)) upload.isOutcomeUnknown = wasOutcomeUnknown;
      throw error;
    }
  }

  /** Remembers what the next attempt cannot build on. */
  function forgetProgress(upload: Upload, failure: unknown): void {
    const isReservationOver = RESERVATION_ENDS.some((code) => isRefusal(failure, code));
    if (isReservationOver) upload.reservationId = undefined;
    if (isReservationOver || isRefusal(failure, "ATTACHMENT_NOT_UPLOADED")) upload.isSent = false;
  }

  async function run(upload: Upload): Promise<void> {
    const { signal } = upload.controller;
    try {
      if (!upload.isSent) await sendBytes(upload, signal);
      signal.throwIfAborted();
      await confirm(upload);
      settleAttached(upload);
    } catch (error) {
      if (isRefusal(error, "ATTACHMENT_COMPLETE")) return settleAttached(upload);
      // Whoever cancelled the upload decides what becomes of it.
      if (signal.aborted) return;
      forgetProgress(upload, error);
      upload.state = { step: "failed", reason: error };
      // The page shows something that is no longer so, such as the room or the rights of the user.
      if (isVerdict(error)) void openItem.reload();
    } finally {
      startWaiting();
    }
  }

  function startWaiting(): void {
    const running = uploads.value.filter(({ state }) =>
      ["sending", "confirming"].includes(state.step),
    );
    const waiting = uploads.value.filter(({ state }) => state.step === "waiting");
    for (const upload of waiting.slice(0, Math.max(MOST_AT_ONCE - running.length, 0))) {
      upload.controller = new AbortController();
      void run(upload);
    }
  }

  /** Stops the upload and tells the API, which alone knows whether a confirmation came first. */
  async function cancelUpload(upload: Upload): Promise<CancelOutcome> {
    upload.controller.abort(new Error("The upload is cancelled"));
    upload.state = { step: "cancelling" };
    // Without the ID, the reservation would hold its room until it expires.
    await upload.reserving.catch(() => undefined);
    if (!upload.reservationId) return "cancelled";
    try {
      await attachments.cancel(upload.reservationId);
      return "cancelled";
    } catch (error) {
      if (isRefusal(error, "ATTACHMENT_COMPLETE")) return "attached";
      // Without a confirmation, the file is not attached, whatever the API could not say.
      if (isVerdict(error) || !upload.isOutcomeUnknown) return "cancelled";
      upload.state = { step: "failed", reason: error };
      return "unknown";
    }
  }

  reportUnsavedEdits(
    computed(() => uploads.value.some(({ state }) => RUNNING_STEPS.includes(state.step))),
  );
  onScopeDispose(() => {
    const abandoned = uploads.value.filter(({ state }) => state.step !== "refused");
    uploads.value = [];
    for (const upload of abandoned) void cancelUpload(upload);
  });

  function findUpload({ id }: AttachmentUpload): Upload | undefined {
    return uploads.value.find((upload) => upload.id === id);
  }

  return {
    uploads,
    remainingLimits,
    add(files) {
      for (const file of files) {
        // Each file leaves less room for the next one.
        const limits = remainingLimits.value;
        if (!limits) return;
        const check = checkFile(file, limits);
        if ("refusal" in check) track(file, "", { step: "refused", refusal: check.refusal });
        else track(file, check.contentType, { step: "waiting" });
      }
      startWaiting();
    },
    retry(shown) {
      const upload = findUpload(shown);
      if (upload?.state.step !== "failed") return;
      upload.state = { step: "waiting" };
      startWaiting();
    },
    async cancel(shown) {
      const upload = findUpload(shown);
      if (!upload || upload.state.step === "cancelling") return "cancelled";
      if (upload.state.step === "refused") {
        remove(upload);
        return "cancelled";
      }
      const outcome = await cancelUpload(upload);
      // The confirmation succeeded meanwhile.
      if (!isTracked(upload)) return "attached";
      if (outcome === "attached") settleAttached(upload);
      if (outcome === "cancelled") {
        remove(upload);
        void attachments.reload();
      }
      startWaiting();
      return outcome;
    },
  };
}

/** Whether the API answered that it cannot handle the request now, for want of the storage or of patience. */
function isTurnedAway(error: unknown): boolean {
  return isRefusal(error, "SERVICE_UNAVAILABLE") || isRefusal(error, "RATE_LIMITED");
}
