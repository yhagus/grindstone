/** A file that somebody without an account chose for their request. */
export interface PublicIntakeFile extends OngoingUpload {
  /** Whether it arrived. It then belongs to the request, and nobody can take it out. */
  isAttached: boolean;
}

interface PublicIntakeFiles {
  /** Also those that cannot be sent, until the user takes them out. */
  files: Readonly<ShallowRef<readonly PublicIntakeFile[]>>;
  /** Checks the files. Nothing is sent yet. Returns the names of those for which the request has no place. */
  add(chosen: readonly File[]): string[];
  remove(file: PublicIntakeFile): void;
  /** Sends one file, from where the last attempt stopped. It never throws: `state` says why that failed. */
  send(file: PublicIntakeFile, sender: UploadSender): Promise<void>;
  /** Forgets what was sent, for another request with the same files. */
  reset(): void;
  clear(): void;
}

/** The files for a request through a published form. They are chosen first and sent once the API has the answers. */
export function usePublicIntakeFiles(
  readLimits: () => PublicFileLimits | undefined,
): PublicIntakeFiles {
  const files = shallowRef<readonly PublicIntakeFile[]>([]);
  let lastId = 0;

  function track(file: File, contentType: string, state: UploadState): void {
    lastId += 1;
    const tracked: PublicIntakeFile = shallowReactive({
      id: lastId,
      file,
      contentType,
      state,
      progress: { reached: "nothing" },
      controller: new AbortController(),
      reserving: Promise.resolve(),
      isAttached: false,
    });
    files.value = [...files.value, tracked];
  }

  function stopAll(): void {
    for (const { controller } of files.value) {
      controller.abort(new Error("The request is given up"));
    }
  }
  onScopeDispose(stopAll);

  return {
    files,
    add(chosen) {
      const limits = readLimits();
      if (!limits) return [];
      const withoutPlace: string[] = [];
      for (const file of chosen) {
        const count = files.value.filter(({ state }) => state.step !== "refused").length;
        const check = checkFile(file, limits);
        if ("refusal" in check) track(file, "", { step: "refused", refusal: check.refusal });
        else if (count >= limits.maxFiles) withoutPlace.push(file.name);
        else track(file, check.contentType, { step: "waiting" });
      }
      return withoutPlace;
    },
    remove(file) {
      files.value = files.value.filter((other) => other !== file);
    },
    async send(file, sender) {
      file.controller = new AbortController();
      try {
        await completeUpload(file, sender);
        file.isAttached = true;
      } catch (error) {
        if (isRefusal(error, "ATTACHMENT_COMPLETE")) file.isAttached = true;
        else if (!file.controller.signal.aborted) noteFailure(file, error);
      }
    },
    reset() {
      stopAll();
      for (const file of files.value) {
        file.isAttached = false;
        file.progress = { reached: "nothing" };
        if (file.state.step !== "refused") file.state = { step: "waiting" };
      }
    },
    clear() {
      stopAll();
      files.value = [];
    },
  };
}
