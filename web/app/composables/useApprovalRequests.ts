/** How many requests appear at once, and the most that the API puts into one answer. */
const REQUESTS_AT_ONCE = 20;
const MOST_REQUESTS = 100;

interface ApprovalList {
  items: readonly ApprovalRequest[];
  nextCursor?: string;
  canRequest: boolean;
  /** The request that the address names. It is among `items` as well once their page is loaded. */
  linked?: ApprovalRequest;
  /** Whether the address names a request that is not there for the user. */
  isLinkBroken: boolean;
}

export interface ApprovalRequests {
  /** The newest first, after a linked one from a page that is not loaded. `undefined` until they are loaded. */
  requests: ComputedRef<readonly ApprovalRequest[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  canRequest: ComputedRef<boolean>;
  isLinkBroken: ComputedRef<boolean>;
  hasEarlier: ComputedRef<boolean>;
  loadEarlier(): Promise<void>;
  reload(): Promise<unknown>;
  /**
   * Sends a change and shows the request after it. After a refusal, everything is loaded again before this throws,
   * so that the explanation stands beside the current state.
   */
  change(send: (calls: ApprovalCalls) => Promise<ApprovalRequest>): Promise<void>;
}

/**
 * The approval requests of a work item. They are loaded again whenever the work item is, because its status decides
 * who can do what, and after each message about them.
 */
export function useApprovalRequests(
  workspaceId: string,
  readItem: () => WorkItem,
  readLinkedId: () => string | undefined,
): ApprovalRequests {
  const calls = useApprovalCalls(workspaceId, readItem().id);

  async function readAsMuch(
    shown: ApprovalList | undefined,
    noteRequests: NoteRequests,
  ): Promise<ApprovalList> {
    const count = shown?.items.length ?? 0;
    const limit = Math.min(MOST_REQUESTS, Math.max(REQUESTS_AT_ONCE, count));
    noteRequests(1);
    const first = await calls.loadRequests({ limit });
    let { items, nextCursor } = first;
    while (nextCursor && items.length < count) {
      noteRequests(1);
      const page = await calls.loadRequests({ limit: REQUESTS_AT_ONCE, cursor: nextCursor });
      items = [...items, ...page.items];
      nextCursor = page.nextCursor;
    }
    return {
      items,
      nextCursor,
      canRequest: first.canRequest,
      ...(await readLinked(items, noteRequests)),
    };
  }

  async function readLinked(
    items: readonly ApprovalRequest[],
    noteRequests: NoteRequests,
  ): Promise<Pick<ApprovalList, "linked" | "isLinkBroken">> {
    const linkedId = readLinkedId();
    if (!linkedId) return { isLinkBroken: false };
    const known = items.find(({ id }) => id === linkedId);
    if (known) return { linked: known, isLinkBroken: false };
    noteRequests(1);
    try {
      return { linked: await calls.loadRequest(linkedId), isLinkBroken: false };
    } catch (error) {
      if (!isUnavailableAddress(error)) throw error;
      return { isLinkBroken: true };
    }
  }

  const {
    state: list,
    failure,
    load,
    change: changeList,
    extend,
  } = usePagedReading<ApprovalList>({ read: readAsMuch });
  watch([readItem, readLinkedId], () => void load(), { immediate: true });
  useLiveApprovals(workspaceId, readItem, load, () =>
    Math.max(1, Math.ceil((list.value?.items.length ?? 0) / MOST_REQUESTS)),
  );

  function show(request: ApprovalRequest): void {
    changeList((shown) => {
      const isListed = shown.items.some(({ id }) => id === request.id);
      const isLinked = shown.linked?.id === request.id;
      const items = shown.items.map((each) => (each.id === request.id ? request : each));
      return {
        ...shown,
        linked: isLinked ? request : shown.linked,
        items: isListed || isLinked ? items : [request, ...items],
      };
    });
  }

  return {
    requests: computed(() => {
      const { items, linked } = list.value ?? {};
      const isListed = !linked || items?.some(({ id }) => id === linked.id);
      return isListed ? items : [linked, ...(items ?? [])];
    }),
    failure,
    canRequest: computed(() => list.value?.canRequest ?? false),
    isLinkBroken: computed(() => list.value?.isLinkBroken ?? false),
    hasEarlier: computed(() => list.value?.nextCursor !== undefined),
    loadEarlier: () =>
      extend(
        ({ nextCursor }) =>
          nextCursor
            ? calls.loadRequests({ limit: REQUESTS_AT_ONCE, cursor: nextCursor })
            : undefined,
        (shown, page) => ({
          ...shown,
          items: [...shown.items, ...page.items],
          nextCursor: page.nextCursor,
        }),
      ),
    reload: () => load(),
    async change(send) {
      try {
        show(await send(calls));
      } catch (refusal) {
        if (isVerdict(refusal) && !isRefusal(refusal, "VALIDATION_FAILED")) await load();
        throw refusal;
      }
    },
  };
}
