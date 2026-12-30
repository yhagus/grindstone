/** What the user entered for a new request. A reload of the page keeps it. */
interface SubmissionDraft {
  /** The API makes one request with it, however often it is sent. */
  requestKey: string;
  title: string;
  /** Only what the user entered. Every other question has its default. */
  answers: IntakeAnswers;
  hasFiles: boolean;
  /** Whether it was sent without an answer, so that nobody knows whether the request is made. */
  isUncertain: boolean;
}

interface IntakeSubmission {
  title: WritableComputedRef<string>;
  /** The answer to every question of the form. */
  answers: WritableComputedRef<IntakeAnswers>;
  /** Whether files follow, before the request is handed over. */
  hasFiles: WritableComputedRef<boolean>;
  isEdited: ComputedRef<boolean>;
  /** Whether the same has to be sent again to learn what became of it. */
  isUncertain: ComputedRef<boolean>;
  /** What the API refused last in the answers. */
  refused: Readonly<ShallowRef<RefusedAnswers | undefined>>;
  /** Makes the request, once. After a failure, everything stays as it was. */
  send(): Promise<IntakeRequest>;
  /** Starts another request. */
  restart(): void;
}

/**
 * Fills in an intake form. What the user entered stays in the storage of the tab until they leave the form, so
 * that a reload neither loses it nor makes a second request.
 */
export function useIntakeSubmission(
  readForm: () => IntakeForm,
  request: (body: NewIntakeRequest) => Promise<IntakeRequest>,
): IntakeSubmission {
  const profile = useLoadedProfile();
  const storageKey = `intake-draft:${profile.value?.id ?? ""}:${readForm().id}`;
  const draft = shallowRef(readDraft(storageKey) ?? startDraft());
  const refused = shallowRef<RefusedAnswers>();

  watch(draft, (current) => storeDraft(storageKey, current), { flush: "sync" });
  // A reload ends the page without this.
  onScopeDispose(() => storeDraft(storageKey, undefined));

  function edit(edits: Partial<SubmissionDraft>): void {
    draft.value = { ...draft.value, ...edits };
  }

  const answers = computed({
    get: () => completeAnswers(readForm().questions, draft.value.answers),
    set: (current) => {
      const before = answers.value;
      const changed = Object.entries(current).filter(([id, value]) => !isSame(value, before[id]));
      edit({ answers: { ...draft.value.answers, ...Object.fromEntries(changed) } });
    },
  });
  const hasFiles = computed({
    get: () => {
      const { attachments } = readForm();
      return attachments === "required" || (attachments === "optional" && draft.value.hasFiles);
    },
    set: (chosen) => edit({ hasFiles: chosen }),
  });

  return {
    title: computed({ get: () => draft.value.title, set: (title) => edit({ title }) }),
    answers,
    hasFiles,
    isEdited: computed(() => {
      const { title, answers: entered, isUncertain } = draft.value;
      return title.trim() !== "" || Object.keys(entered).length > 0 || isUncertain;
    }),
    isUncertain: computed(() => draft.value.isUncertain),
    refused,
    async send() {
      const { requestKey, title } = draft.value;
      const sent = answers.value;
      refused.value = undefined;
      const wasUncertain = draft.value.isUncertain;
      // It is stored before the request, because the page can end while that is on its way.
      edit({ isUncertain: true });
      try {
        return await request({
          requestKey,
          title: title.trim(),
          answers: sent,
          withAttachments: hasFiles.value,
        });
      } catch (failure) {
        if (isVerdict(failure)) edit({ isUncertain: false });
        // The API did nothing this time, which says nothing about an earlier attempt.
        else if (isTurnedAway(failure)) edit({ isUncertain: wasUncertain });
        refused.value = readRefusedAnswers(failure, sent);
        throw failure;
      }
    },
    restart() {
      refused.value = undefined;
      draft.value = startDraft();
    },
  };
}

function startDraft(): SubmissionDraft {
  // The key of a request is made in the same way as that of a conversion.
  const requestKey = createConversionKey();
  return { requestKey, title: "", answers: {}, hasFiles: false, isUncertain: false };
}

function readDraft(key: string): SubmissionDraft | undefined {
  const { requestKey, title, answers, hasFiles, isUncertain } = toRecord(
    parseJson(readTabStorage(key)),
  );
  if (typeof requestKey !== "string" || typeof title !== "string") return undefined;
  const entered = Object.entries(toRecord(answers)).map(([id, value]) => [
    id,
    readFieldValue(value),
  ]);
  return {
    requestKey,
    title,
    answers: Object.fromEntries(entered),
    hasFiles: hasFiles === true,
    isUncertain: isUncertain === true,
  };
}

/** `null` also when the browser blocks site data. A reload then starts anew. */
function readTabStorage(key: string): string | null {
  try {
    return sessionStorage.getItem(key);
  } catch {
    return null;
  }
}

function storeDraft(key: string, draft: SubmissionDraft | undefined): void {
  try {
    if (draft) sessionStorage.setItem(key, JSON.stringify(draft));
    else sessionStorage.removeItem(key);
  } catch {
    // The browser blocks site data.
  }
}
