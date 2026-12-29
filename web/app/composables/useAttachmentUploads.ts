/** How many files are on their way at once. The others wait. */
const MOST_AT_ONCE = 3;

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

/**
 * Sends files for a work item or page, straight to the object storage, a few at a time. `reloadOwner` reads that
 * again after a file is attached or refused. `onAttached` gets each file that is attached, with what the user
 * chose for it. Whatever is not attached when the calling component goes is cancelled, so ask the user before that.
 */
export function useAttachmentUploads(
  attachments: OwnerAttachments,
  reloadOwner: () => Promise<unknown>,
  onAttached: (attached: RichTextName, file: File) => void,
): AttachmentUploads {
  const uploads = shallowRef<readonly OngoingUpload[]>([]);
  let lastId = 0;

  function track(file: File, contentType: string, state: UploadState): void {
    lastId += 1;
    const upload: OngoingUpload = shallowReactive({
      id: lastId,
      file,
      contentType,
      state,
      progress: { reached: "nothing" },
      controller: new AbortController(),
      reserving: Promise.resolve(),
    });
    uploads.value = [...uploads.value, upload];
  }

  function remove(upload: OngoingUpload): void {
    uploads.value = uploads.value.filter((other) => other !== upload);
  }

  function isTracked(upload: OngoingUpload): boolean {
    return uploads.value.includes(upload);
  }

  /** The confirmation, an attempt to cancel and a new list can each find out first that the file is attached. */
  function settleAttached(upload: OngoingUpload): void {
    if (!isTracked(upload)) return;
    // An attachment keeps the ID of its reservation.
    onAttached({ id: findReservation(upload) ?? "", name: upload.file.name }, upload.file);
    remove(upload);
    // The history of a work item has another entry. Unsaved edits stay on top of what this loads.
    void reloadOwner();
  }

  // A later answer can tell what became of an upload.
  watch(attachments.files, (files = []) => {
    const ids = new Set(files.map(({ id }) => id));
    for (const upload of uploads.value) {
      const { progress } = upload;
      if (progress.reached === "confirmation" && ids.has(progress.reservationId)) {
        settleAttached(upload);
      }
    }
  });

  /** The room that the API does not know about yet. */
  const uncountedBytes = computed(() =>
    uploads.value
      .filter((upload) => {
        const reservationId = findReservation(upload);
        if (reservationId) return !attachments.isCounted(reservationId);
        return upload.state.step === "waiting" || upload.state.step === "sending";
      })
      .reduce((sum, { file }) => sum + file.size, 0),
  );
  const remainingLimits = computed(() => {
    const limits = attachments.limits.value;
    if (!limits) return undefined;
    const availableBytes = Math.max(limits.availableBytes - uncountedBytes.value, 0);
    return { ...limits, availableBytes };
  });

  async function run(upload: OngoingUpload): Promise<void> {
    const { signal } = upload.controller;
    try {
      await completeUpload(upload, attachments);
      settleAttached(upload);
    } catch (error) {
      if (isRefusal(error, "ATTACHMENT_COMPLETE")) return settleAttached(upload);
      // Whoever cancelled the upload decides what becomes of it.
      if (signal.aborted) return;
      noteFailure(upload, error);
      // The page shows something that is no longer so, such as the room or the rights of the user.
      if (isVerdict(error)) void reloadOwner();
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

  reportUnsavedEdits(computed(() => uploads.value.some(({ state }) => isUploadRunning(state))));
  onScopeDispose(() => {
    const abandoned = uploads.value.filter(({ state }) => state.step !== "refused");
    uploads.value = [];
    for (const upload of abandoned) void cancelUpload(upload, attachments);
  });

  function findUpload({ id }: AttachmentUpload): OngoingUpload | undefined {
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
      const outcome = await cancelUpload(upload, attachments);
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
