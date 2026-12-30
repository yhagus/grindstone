/** What the user entered for a new request. A reload of the page keeps it. */
interface StoredDraft {
  /** The API makes one request with it, however often it is sent. */
  requestKey: string;
  title: string;
  /** Only what the user entered. Every other question has its default. */
  answers: IntakeAnswers;
  hasFiles: boolean;
  /** Whether it was sent without an answer, so that nobody knows whether the request is made. */
  isUncertain: boolean;
}

type DraftBody = Required<Pick<NewIntakeRequest, "requestKey" | "title">> & {
  answers: IntakeAnswers;
};

export interface IntakeDraft {
  title: WritableComputedRef<string>;
  /** The answer to every question of the form. */
  answers: WritableComputedRef<IntakeAnswers>;
  /** Whether the user wants to send files with the request. */
  hasFiles: WritableComputedRef<boolean>;
  isEdited: ComputedRef<boolean>;
  /** Whether the same has to be sent again to learn what became of it. */
  isUncertain: ComputedRef<boolean>;
  /** What the API refused last in the answers. */
  refused: Readonly<ShallowRef<RefusedAnswers | undefined>>;
  /**
   * Sends what the user entered with `request`, which may be one of several steps. After a failure, everything stays as it
   * was, and `isUncertain` says whether the step may have succeeded.
   */
  attempt<Result>(request: (body: DraftBody) => Promise<Result>): Promise<Result>;
  /** Makes another request of the same input. Whatever became of the one before is given up. */
  renew(): void;
  /** Starts another request without any input. */
  restart(): void;
}

/**
 * Fills in an intake form, with an account or without. What the user entered stays in the storage of the tab as
 * `storageKey` until they leave the form, so that a reload neither loses it nor makes a second request.
 */
export function useIntakeDraft(
  storageKey: string,
  readQuestions: () => readonly IntakeQuestion[],
): IntakeDraft {
  const draft = shallowRef(readDraft(storageKey) ?? startDraft());
  const refused = shallowRef<RefusedAnswers>();

  watch(draft, (current) => storeDraft(storageKey, current), { flush: "sync" });
  // A reload ends the page without this.
  onScopeDispose(() => storeDraft(storageKey, undefined));

  function edit(edits: Partial<StoredDraft>): void {
    draft.value = { ...draft.value, ...edits };
  }

  const answers = computed({
    get: () => completeAnswers(readQuestions(), draft.value.answers),
    set: (current) => {
      const before = answers.value;
      const changed = Object.entries(current).filter(([id, value]) => !isSame(value, before[id]));
      edit({ answers: { ...draft.value.answers, ...Object.fromEntries(changed) } });
    },
  });

  return {
    title: computed({ get: () => draft.value.title, set: (title) => edit({ title }) }),
    answers,
    hasFiles: computed({
      get: () => draft.value.hasFiles,
      set: (hasFiles) => edit({ hasFiles }),
    }),
    isEdited: computed(() => {
      const { title, answers: entered, isUncertain } = draft.value;
      return title.trim() !== "" || Object.keys(entered).length > 0 || isUncertain;
    }),
    isUncertain: computed(() => draft.value.isUncertain),
    refused,
    async attempt(request) {
      const { requestKey, title, isUncertain: wasUncertain } = draft.value;
      const sent = answers.value;
      refused.value = undefined;
      // It is stored before the request, because the page can end while that is on its way.
      edit({ isUncertain: true });
      try {
        const result = await request({ requestKey, title: title.trim(), answers: sent });
        edit({ isUncertain: false });
        return result;
      } catch (failure) {
        if (isVerdict(failure)) edit({ isUncertain: false });
        // The API did nothing this time, which says nothing about an earlier attempt.
        else if (isTurnedAway(failure)) edit({ isUncertain: wasUncertain });
        refused.value = readRefusedAnswers(failure, sent);
        throw failure;
      }
    },
    renew() {
      edit({ requestKey: createConversionKey(), isUncertain: false });
    },
    restart() {
      refused.value = undefined;
      draft.value = startDraft();
    },
  };
}

function startDraft(): StoredDraft {
  // The key of a request is made in the same way as that of a conversion.
  const requestKey = createConversionKey();
  return { requestKey, title: "", answers: {}, hasFiles: false, isUncertain: false };
}

function readDraft(key: string): StoredDraft | undefined {
  const { requestKey, title, answers, hasFiles, isUncertain } = toRecord(
    parseJson(readTabStorage(key)),
  );
  if (typeof requestKey !== "string" || typeof title !== "string") return undefined;
  const entered = Object.entries(toRecord(answers)).map(([id, value]) => [
    id,
    readFieldValue(value),
  ]);
  return {
    // The API would answer the key of a request that waits for its files with what was sent then.
    requestKey: isUncertain === true ? requestKey : createConversionKey(),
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

function storeDraft(key: string, draft: StoredDraft | undefined): void {
  try {
    if (draft) sessionStorage.setItem(key, JSON.stringify(draft));
    else sessionStorage.removeItem(key);
  } catch {
    // The browser blocks site data.
  }
}
