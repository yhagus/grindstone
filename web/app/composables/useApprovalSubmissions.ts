const SUBMISSIONS_AT_ONCE = 20;

interface SubmissionList {
  items: readonly ApprovalSubmission[];
  nextCursor?: number;
}

interface EarlierSubmissions {
  /** The latest first. `undefined` until they are loaded. */
  submissions: ComputedRef<readonly ApprovalSubmission[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  hasEarlier: ComputedRef<boolean>;
  loadEarlier(): Promise<void>;
  reload(): Promise<unknown>;
}

/**
 * The submissions of a request before the latest one. They are over, so they are loaded again only when another
 * one follows.
 */
export function useApprovalSubmissions(
  workspaceId: string,
  itemId: string,
  readRequest: () => ApprovalRequest,
): EarlierSubmissions {
  const { loadSubmissions } = useApprovalCalls(workspaceId, itemId);

  function readPage(cursor: number): Promise<SubmissionList> {
    return loadSubmissions(readRequest().id, { limit: SUBMISSIONS_AT_ONCE, cursor });
  }

  const {
    state: list,
    failure,
    load,
    extend,
  } = usePagedReading<SubmissionList>({ read: () => readPage(readRequest().submission.number) });
  watch(
    () => readRequest().submission.number,
    () => void load(),
    { immediate: true },
  );

  return {
    submissions: computed(() => list.value?.items),
    failure,
    hasEarlier: computed(() => list.value?.nextCursor !== undefined),
    loadEarlier: () =>
      extend(
        ({ nextCursor }) => (nextCursor === undefined ? undefined : readPage(nextCursor)),
        (shown, page) => ({ items: [...shown.items, ...page.items], nextCursor: page.nextCursor }),
      ),
    reload: () => load(),
  };
}
