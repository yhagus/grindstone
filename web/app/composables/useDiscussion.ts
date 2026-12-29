/** How many threads or replies appear at once, and the most that the API puts into one answer. */
const ENTRIES_AT_ONCE = 20;
const MOST_ENTRIES = 100;
/** How many replies come with each thread. */
const LATEST_REPLIES = 5;

export interface Discussion {
  /** The pinned ones first, then the newest first, without `linked`. `undefined` until they are loaded. */
  threads: ComputedRef<readonly CommentThread[] | undefined>;
  /** The thread of the comment that the address names, with the replies around that comment. */
  linked: ComputedRef<CommentThread | undefined>;
  /** Whether the address names a comment that is not there for this user. */
  isLinkBroken: ComputedRef<boolean>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Whether the user may write now. The API checks each comment itself. */
  canComment: ComputedRef<boolean>;
  hasMore: ComputedRef<boolean>;
  loadMore(): Promise<void>;
  loadReplies(thread: CommentThread, direction: ReplyDirection): Promise<void>;
  /** Asks the API again for as much as is shown. */
  reload(): Promise<unknown>;
  start(body: string): Promise<void>;
  reply(thread: CommentThread, body: string): Promise<void>;
  /** `updatedAt` is that of the comment when the edit started. */
  edit(comment: WorkItemComment, updatedAt: string, body: string): Promise<void>;
  remove(comment: WorkItemComment): Promise<void>;
  react(comment: WorkItemComment, reaction: ReactionName, isOn: boolean): Promise<void>;
  /** Asks somebody to follow the comment up, in the place of whoever it was before, or nobody any more. */
  assign(comment: WorkItemComment, userId: string | undefined): Promise<void>;
  /** Marks the assignment of the comment as done, or as open again. */
  completeAssignment(comment: WorkItemComment, isDone: boolean): Promise<void>;
  pin(thread: CommentThread, isPinned: boolean): Promise<void>;
  resolve(thread: CommentThread, isResolved: boolean): Promise<void>;
}

interface DiscussionOptions {
  workspaceId: string;
  /** The open work item. Each answer about it can bring other rights here. */
  readItem: () => WorkItem;
  /** The comment that the address names. */
  readLinkedId: () => string | undefined;
  /** Whether the user is typing something that belongs to a comment, which then stays without its text. */
  isNeeded: (commentId: string) => boolean;
}

interface DiscussionState {
  /** Those of the pages so far, also the one that is `linked`. */
  threads: readonly CommentThread[];
  nextCursor?: string;
  canComment: boolean;
  linked?: CommentThread;
  isLinkBroken: boolean;
}

/**
 * The discussion of the open work item. It follows the live connection: whatever changes, as much is loaded
 * again as was there before.
 */
export function useDiscussion({
  workspaceId,
  readItem,
  readLinkedId,
  isNeeded,
}: DiscussionOptions): Discussion {
  const { $api } = useNuxtApp();
  const path = { workspaceId, itemId: readItem().id };

  function readPage(limit: number, cursor?: string) {
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comment-threads", {
        params: { path, query: { limit, cursor } },
      }),
    );
  }

  /** The thread of a comment, or `undefined` when there is none for this user. */
  async function readThread(
    commentId: string,
    noteRequests: NoteRequests,
  ): Promise<CommentThread | undefined> {
    noteRequests(1);
    try {
      return await unwrap(
        $api.GET(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/thread",
          { params: { path: { ...path, commentId } } },
        ),
      );
    } catch (refusal) {
      if (isUnavailableAddress(refusal)) return undefined;
      throw refusal;
    }
  }

  /** The next replies in one direction, or `undefined` at the end of the thread. */
  function readReplies(
    { comment, replies }: CommentThread,
    direction: ReplyDirection,
    limit: number,
  ): Promise<CommentReplies> | undefined {
    const cursor = direction === "earlier" ? replies.previousCursor : replies.nextCursor;
    if (!cursor) return undefined;
    return unwrap(
      $api.GET(
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/replies",
        {
          params: { path: { ...path, commentId: comment.id }, query: { limit, cursor } },
        },
      ),
    );
  }

  /** Loads the replies between those in `fresh` and the ends of what was shown. */
  async function showAsMuch(
    fresh: CommentThread,
    shown: CommentThread | undefined,
    noteRequests: NoteRequests,
  ): Promise<CommentThread> {
    const known = shown?.replies.items ?? [];
    let thread = fresh;
    for (const direction of ["earlier", "later"] as const) {
      while (isReplyMissing(thread.replies, known, direction)) {
        noteRequests(1);
        const page = await readReplies(thread, direction, toLimit(known.length));
        if (!page) break;
        thread = addReplies(thread, direction, page);
      }
    }
    return keepNeededReplies(thread, shown);
  }

  /** Leaves a place for each deleted reply that the user is editing, so that their text stays. */
  function keepNeededReplies(fresh: CommentThread, shown?: CommentThread): CommentThread {
    const { items } = fresh.replies;
    const lost = (shown?.replies.items ?? []).filter(
      ({ id }) => isNeeded(id) && !items.some((item) => item.id === id),
    );
    if (lost.length === 0) return fresh;
    const merged = [...items, ...lost.map(toDeletedComment)].toSorted(
      (one, other) => Date.parse(one.createdAt) - Date.parse(other.createdAt),
    );
    return { ...fresh, replies: { ...fresh.replies, items: merged } };
  }

  function isThreadNeeded({ comment, replies }: CommentThread): boolean {
    return [comment, ...replies.items].some(({ id }) => isNeeded(id));
  }

  /** The state of a thread that is no longer among the others while the user is typing in it. */
  async function readNeededThread(
    shown: CommentThread,
    noteRequests: NoteRequests,
  ): Promise<CommentThread> {
    const fresh = await readThread(shown.comment.id, noteRequests);
    if (fresh) return showAsMuch(fresh, shown, noteRequests);
    const nothing = {
      ...shown,
      comment: toDeletedComment(shown.comment),
      replies: { items: [] },
      replyCount: 0,
      isPinned: false,
      resolvedAt: undefined,
      canPin: false,
      canResolve: false,
    };
    return keepNeededReplies(nothing, shown);
  }

  /** The threads that were shown and those that came since, which are at the start. */
  async function readThreads(before: DiscussionState | undefined, noteRequests: NoteRequests) {
    const shown = before?.threads ?? [];
    noteRequests(1);
    let page = await readPage(toLimit(shown.length));
    let items = page.items;
    while (page.nextCursor && !reachesAsFar(items, shown)) {
      noteRequests(1);
      page = await readPage(MOST_ENTRIES, page.nextCursor);
      items = [...items, ...page.items];
    }
    const fresh = await Promise.all(
      items.map((thread) =>
        showAsMuch(
          thread,
          shown.find(({ comment }) => comment.id === thread.comment.id),
          noteRequests,
        ),
      ),
    );
    const linked = before?.linked;
    const open = linked && !isThreadIn(shown, linked) ? [...shown, linked] : shown;
    const lost = open.filter((thread) => isThreadNeeded(thread) && !isThreadIn(fresh, thread));
    const needed = await Promise.all(lost.map((thread) => readNeededThread(thread, noteRequests)));
    const { nextCursor, canComment } = page;
    return { threads: [...fresh, ...needed], nextCursor, canComment };
  }

  async function readLinked(
    id: string | undefined,
    shown: CommentThread | undefined,
    noteRequests: NoteRequests,
  ): Promise<CommentThread | undefined> {
    const fresh = id ? await readThread(id, noteRequests) : undefined;
    const before = shown?.comment.id === fresh?.comment.id ? shown : undefined;
    return fresh && showAsMuch(fresh, before, noteRequests);
  }

  const { state, failure, load, change, extend } = usePagedReading<DiscussionState>({
    async read(shown, noteRequests) {
      const linkedId = readLinkedId();
      const [list, linked] = await Promise.all([
        readThreads(shown, noteRequests),
        readLinked(linkedId, shown?.linked, noteRequests),
      ]);
      return {
        ...list,
        linked,
        isLinkBroken: linkedId !== undefined && !linked,
      };
    },
  });

  // What the user may do can change without another revision, so each answer of the API counts.
  watch([readItem, readLinkedId], () => void load(), { immediate: true });
  const reading = createLiveReading(load, estimateRequests);
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "comments" && message.changed.includes(path.itemId)) reading.request();
    if (message.type !== "work_items") return;
    const named = new Set([...message.changed, ...message.removed]);
    // The titles of the work items that came from a comment change and go with those.
    if (!listShownThreads().some((thread) => listConvertedIds(thread).some((id) => named.has(id))))
      return;
    if (message.removed.length > 0) {
      updateThreads((thread) => hideConvertedItems(thread, message.removed));
    }
    reading.request();
  });

  function listShownThreads(): CommentThread[] {
    const { threads = [], linked } = state.value ?? {};
    return linked ? [...threads, linked] : [...threads];
  }

  /** About what it takes to load again what is shown now. */
  function estimateRequests(): number {
    const { threads = [], linked } = state.value ?? {};
    const extended = threads.filter(({ replies }) => replies.items.length > LATEST_REPLIES);
    const pages = Math.max(1, Math.ceil(threads.length / MOST_ENTRIES));
    return pages + extended.length + (linked ? 1 : 0);
  }

  function updateThreads(update: (thread: CommentThread) => CommentThread): void {
    change((shown) => ({
      ...shown,
      threads: shown.threads.map(update),
      linked: shown.linked && update(shown.linked),
    }));
  }

  function updateThread(id: string, update: (thread: CommentThread) => CommentThread): void {
    updateThreads((thread) => (thread.comment.id === id ? update(thread) : thread));
  }

  // Once the user gave up what they typed, nothing holds the place of what is gone.
  watch(
    () => listShownThreads().map(dropUnneeded),
    (kept) => {
      const shown = listShownThreads();
      if (kept.length === shown.length && kept.every((thread, at) => thread === shown[at])) return;
      change((current) => ({
        ...current,
        threads: current.threads.flatMap((thread) => dropUnneeded(thread) ?? []),
        linked: current.linked && dropUnneeded(current.linked),
      }));
    },
  );

  function dropUnneeded(thread: CommentThread): CommentThread | undefined {
    const items = thread.replies.items.filter(({ id, isDeleted }) => !isDeleted || isNeeded(id));
    if (isThreadGone(thread) && items.length === 0 && !isNeeded(thread.comment.id))
      return undefined;
    if (items.length === thread.replies.items.length) return thread;
    return { ...thread, replies: { ...thread.replies, items } };
  }

  /** Sends a change. After a refusal, the page shows the state that led to it. */
  async function sendChange<Result>(send: () => Promise<Result>): Promise<Result> {
    try {
      const result = await send();
      change();
      return result;
    } catch (refusal) {
      if (isVerdict(refusal)) await load();
      throw refusal;
    }
  }

  function toParams({ id }: WorkItemComment) {
    return { path: { ...path, commentId: id } };
  }

  return {
    threads: computed(() =>
      state.value?.threads.filter(({ comment }) => comment.id !== state.value?.linked?.comment.id),
    ),
    linked: computed(() => state.value?.linked),
    isLinkBroken: computed(() => state.value?.isLinkBroken ?? false),
    failure,
    canComment: computed(() => state.value?.canComment ?? false),
    hasMore: computed(() => state.value?.nextCursor !== undefined),
    reload: () => load(),
    loadMore: () =>
      extend(
        ({ nextCursor }) => (nextCursor ? readPage(ENTRIES_AT_ONCE, nextCursor) : undefined),
        (shown, { items, nextCursor }) => ({
          ...shown,
          threads: [
            ...shown.threads,
            ...items.filter((thread) => !isThreadIn(shown.threads, thread)),
          ],
          nextCursor,
        }),
      ),
    async loadReplies({ comment }, direction) {
      await extend(
        () => {
          const shown = listShownThreads().find((thread) => thread.comment.id === comment.id);
          return shown && readReplies(shown, direction, ENTRIES_AT_ONCE);
        },
        (shown, page) => {
          const add = (thread: CommentThread): CommentThread =>
            thread.comment.id === comment.id ? addReplies(thread, direction, page) : thread;
          return {
            ...shown,
            threads: shown.threads.map(add),
            linked: shown.linked && add(shown.linked),
          };
        },
      );
    },
    async start(body) {
      await sendChange(() =>
        unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments", {
            params: { path },
            body: { body },
          }),
        ),
      );
      await load();
    },
    async reply({ comment }, body) {
      const added = await sendChange(() =>
        unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments", {
            params: { path },
            body: { body, threadId: comment.id },
          }),
        ),
      );
      const isGapLeft = listShownThreads().some(
        (thread) => thread.comment.id === comment.id && thread.replies.nextCursor,
      );
      updateThread(comment.id, (thread) => addReply(thread, added));
      // The replies between those that were shown and this one follow with the next answer.
      if (isGapLeft) await load();
    },
    async edit(comment, updatedAt, body) {
      const changed = await sendChange(() =>
        unwrap(
          $api.PATCH("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}", {
            params: toParams(comment),
            body: { updatedAt, body },
          }),
        ),
      );
      updateThread(comment.threadId, (thread) => replaceComment(thread, changed));
    },
    async remove(comment) {
      await sendChange(() =>
        unwrap(
          $api.DELETE("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}", {
            params: toParams(comment),
          }),
        ),
      );
      await load();
    },
    async react(comment, reaction, isOn) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/reactions/{reaction}";
      const params = { path: { ...path, commentId: comment.id, reaction } };
      const changed = await sendChange(() =>
        unwrap(isOn ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      updateThread(comment.threadId, (thread) => replaceComment(thread, changed));
    },
    async assign(comment, userId) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment";
      const params = toParams(comment);
      const changed = await sendChange(() =>
        unwrap(
          userId === undefined
            ? $api.DELETE(address, { params })
            : $api.PUT(address, { params, body: { userId } }),
        ),
      );
      updateThread(comment.threadId, (thread) => replaceComment(thread, changed));
    },
    async completeAssignment(comment, isDone) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment/completion";
      const params = toParams(comment);
      const changed = await sendChange(() =>
        unwrap(isDone ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      updateThread(comment.threadId, (thread) => replaceComment(thread, changed));
    },
    async pin({ comment }, isPinned) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/pin";
      const params = toParams(comment);
      await sendChange(() =>
        unwrap(isPinned ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      // It has another place among the threads.
      await load();
    },
    async resolve({ comment }, isResolved) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/resolution";
      const params = toParams(comment);
      const changed = await sendChange(() =>
        unwrap(isResolved ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      // The answer has only the latest replies.
      updateThread(comment.id, ({ replies }) => ({ ...changed, replies }));
    },
  };
}

/** How many entries to ask for, to have as many as are shown. */
function toLimit(shown: number): number {
  return Math.min(MOST_ENTRIES, Math.max(ENTRIES_AT_ONCE, shown));
}
