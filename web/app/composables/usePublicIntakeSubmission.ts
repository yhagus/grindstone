/** What came of the last attempt, besides a refusal, which is thrown. */
export type PublicIntakeOutcome =
  | "submitted"
  /** The form no longer takes requests. `closedUncertain` says that an earlier attempt may have arrived. */
  | "closed"
  | "closedUncertain"
  /** A file cannot be sent or did not arrive, so the request waits. */
  | "fileNotSent"
  /** The page was loaded again while the request waited for its files. */
  | "filesLost"
  /** The request waited too long for its files, and the API removed it. */
  | "draftGone";

interface PublicIntakeSubmission {
  /** What the form asks now. */
  form: Readonly<ShallowRef<PublicIntakeForm>>;
  questions: ComputedRef<readonly IntakeQuestion[]>;
  draft: IntakeDraft;
  files: Readonly<ShallowRef<readonly PublicIntakeFile[]>>;
  addFiles(chosen: readonly File[]): string[];
  removeFile(file: PublicIntakeFile): void;
  /** Sends a single file that failed again. The request still waits afterwards. */
  retryFile(file: PublicIntakeFile): Promise<void>;
  /** Whether the API has the answers already, so that only the files can change. */
  hasSentAnswers: ComputedRef<boolean>;
  /** Whether something is on its way. */
  isBusy: Readonly<Ref<boolean>>;
  outcome: Readonly<Ref<PublicIntakeOutcome | undefined>>;
  /** Makes one request, whatever is missing for that. It throws what the API refuses. */
  send(): Promise<void>;
  /** Takes the answers back to change them. The files are sent anew. */
  changeAnswers(): void;
  /** Leaves `submitted` for an empty form. */
  startAnother(): void;
}

/**
 * Sends a request through the published form behind `token`: the answers, then each file, then the word that this is all.
 * Every attempt goes on where the last one stopped, so that a lost answer never makes a second request.
 */
export function usePublicIntakeSubmission(
  token: string,
  openedForm: PublicIntakeForm,
): PublicIntakeSubmission {
  const requests = usePublicIntakeRequests();
  const form = shallowRef(openedForm);
  const questions = computed(() => form.value.questions.map(toIntakeQuestion));
  const draft = useIntakeDraft(namePublicDraft(token), () => questions.value);
  const {
    files,
    add,
    remove,
    send: sendFile,
    reset,
    clear,
  } = usePublicIntakeFiles(() => form.value.fileLimits);
  /** Leads to the request while it waits for its files. A secret, so it stays in the memory of the page. */
  const waiting = shallowRef<{ draftToken: string; sender: UploadSender }>();
  const isBusy = ref(false);
  const outcome = ref<PublicIntakeOutcome>();

  /** Reads the form again, which can ask something else by now. A failure without a verdict changes nothing. */
  async function checkIsOpen(): Promise<boolean> {
    try {
      form.value = await requests.read(token);
      return true;
    } catch (error) {
      return !isRefusal(error, "NOT_FOUND");
    }
  }

  function startOver(): void {
    draft.renew();
    waiting.value = undefined;
    reset();
  }

  /** Sends the answers. Afterwards the request is submitted, or `waiting` for its files. */
  async function sendAnswers(): Promise<PublicIntakeOutcome | undefined> {
    const willSendFiles = form.value.attachments !== "none" && files.value.length > 0;
    if (!draft.isUncertain.value) draft.hasFiles.value = willSendFiles;
    const { isSubmitted, draftToken } = await draft.attempt((body) =>
      requests.submit({ ...body, token, withAttachments: draft.hasFiles.value }),
    );
    if (isSubmitted || !draftToken) return "submitted";
    if (!willSendFiles) {
      draft.renew();
      return "filesLost";
    }
    waiting.value = { draftToken, sender: requests.startSender(token, draftToken) };
    return undefined;
  }

  /** Sends the files that are missing, one after the other. Returns whether all of them arrived. */
  async function sendFiles(sender: UploadSender): Promise<boolean> {
    const missing = files.value.filter(({ isAttached }) => !isAttached);
    for (const file of missing) file.state = { step: "waiting" };
    for (const file of missing) {
      await sendFile(file, sender);
      throwLostDraft(file);
    }
    return missing.every(({ isAttached }) => isAttached);
  }

  async function advance(): Promise<PublicIntakeOutcome> {
    if (files.value.some(({ state }) => state.step === "refused")) return "fileNotSent";
    if (!waiting.value) {
      const end = await sendAnswers();
      if (end) return end;
    }
    if (!waiting.value) throw new Error("There is no request that waits for files.");
    const { draftToken, sender } = waiting.value;
    if (!(await sendFiles(sender))) return "fileNotSent";
    await draft.attempt(({ requestKey }) => requests.finish({ token, requestKey, draftToken }));
    return "submitted";
  }

  /** Runs one attempt at a time, and finds out what a refusal means for the whole request. */
  async function run(
    attempt: () => Promise<PublicIntakeOutcome | undefined>,
  ): Promise<PublicIntakeOutcome | undefined> {
    const wasUncertain = draft.isUncertain.value;
    try {
      return await attempt();
    } catch (failure) {
      if (!isVerdict(failure)) throw failure;
      if (!(await checkIsOpen())) return wasUncertain ? "closedUncertain" : "closed";
      // The form is there, so it is the request that is gone.
      if (!isRefusal(failure, "NOT_FOUND")) throw failure;
      startOver();
      return "draftGone";
    }
  }

  async function runAlone(attempt: () => Promise<PublicIntakeOutcome | undefined>): Promise<void> {
    if (isBusy.value) return;
    isBusy.value = true;
    outcome.value = undefined;
    try {
      const end = await run(attempt);
      if (end === "submitted") {
        draft.restart();
        waiting.value = undefined;
        clear();
      }
      outcome.value = end;
    } finally {
      isBusy.value = false;
    }
  }

  return {
    form,
    questions,
    draft,
    files,
    addFiles: add,
    removeFile: remove,
    retryFile: (file) =>
      runAlone(async () => {
        if (!waiting.value) return undefined;
        await sendFile(file, waiting.value.sender);
        throwLostDraft(file);
        return undefined;
      }),
    hasSentAnswers: computed(() => waiting.value !== undefined),
    isBusy,
    outcome,
    send: () => runAlone(advance),
    changeAnswers() {
      outcome.value = undefined;
      startOver();
    },
    startAnother() {
      outcome.value = undefined;
    },
  };
}

/** The API answers so for a file when the link of the form or the request itself is gone, which ends the attempt. */
function throwLostDraft({ state }: PublicIntakeFile): void {
  if (state.step === "failed" && isRefusal(state.reason, "NOT_FOUND")) throw state.reason;
}
