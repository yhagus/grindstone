/** How many threads or replies appear at once, and the most that the API puts into one answer. */
const ENTRIES_AT_ONCE = 20;
const MOST_ENTRIES = 100;
/** How many replies come with each thread. */
const LATEST_REPLIES = 5;

export interface Discussion {
  /** The pinned ones first, then the newest first, without `linked`. `undefined` until they are loaded. */
  threads: ComputedRef<readonly CommentThread[] | undefined>;
  /** The thread of the comment that the address names, with the replies around that comment. */
  linked: Readonly<ShallowRef<CommentThread | undefined>>;
  /** Whether the address names a comment that is not there for this user. */
  isLinkBroken: Readonly<Ref<boolean>>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Whether the user may write now. The API checks each comment itself. */
  canComment: Readonly<Ref<boolean>>;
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

  const threads = shallowRef<readonly CommentThread[]>();
  const nextCursor = ref<string>();
  const linked = shallowRef<CommentThread>();
  const isLinkBroken = ref(false);
  const canComment = ref(false);
  const failure = shallowRef<unknown>();
  let lastRead = 0;
  /** Counts what the user changed or loaded, so that no answer from before that takes it back. */
  let changes = 0;

  function readPage(limit: number, cursor?: string) {
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comment-threads", {
        params: { path, query: { limit, cursor } },
      }),
    );
  }

  /** The thread of a comment, or `undefined` when there is none for this user. */
  async function readThread(commentId: string): Promise<CommentThread | undefined> {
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

  /** The next replies in one direction, or none at the end of the thread. */
  async function readReplies(
    { comment, replies }: CommentThread,
    direction: ReplyDirection,
    limit: number,
  ): Promise<CommentReplies> {
    const cursor = direction === "earlier" ? replies.previousCursor : replies.nextCursor;
    if (!cursor) return { items: [] };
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
  async function showAsMuch(fresh: CommentThread, shown?: CommentThread): Promise<CommentThread> {
    const known = shown?.replies.items ?? [];
    let thread = fresh;
    for (const direction of ["earlier", "later"] as const) {
      while (isReplyMissing(thread.replies, known, direction)) {
        const page = await readReplies(thread, direction, toLimit(known.length));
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
  async function readNeededThread(shown: CommentThread): Promise<CommentThread> {
    const fresh = await readThread(shown.comment.id);
    if (fresh) return showAsMuch(fresh, shown);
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

  /** The threads that are shown and those that came since, which are at the start. */
  async function readThreads() {
    const shown = threads.value ?? [];
    let page = await readPage(toLimit(shown.length));
    let items = page.items;
    while (page.nextCursor && !reachesAsFar(items, shown)) {
      page = await readPage(MOST_ENTRIES, page.nextCursor);
      items = [...items, ...page.items];
    }
    const fresh = await Promise.all(
      items.map((thread) =>
        showAsMuch(
          thread,
          shown.find(({ comment }) => comment.id === thread.comment.id),
        ),
      ),
    );
    const open =
      linked.value && !isThreadIn(shown, linked.value) ? [...shown, linked.value] : shown;
    const lost = open.filter((thread) => isThreadNeeded(thread) && !isThreadIn(fresh, thread));
    const needed = await Promise.all(lost.map(readNeededThread));
    return { items: [...fresh, ...needed], cursor: page.nextCursor, canComment: page.canComment };
  }

  async function readLinked(id: string | undefined): Promise<CommentThread | undefined> {
    const fresh = id ? await readThread(id) : undefined;
    const { value: shown } = linked;
    return fresh && showAsMuch(fresh, shown?.comment.id === fresh.comment.id ? shown : undefined);
  }

  /** Loads everything that is shown. Only the last call counts. Returns whether the API gave a verdict. */
  async function read(): Promise<boolean> {
    lastRead += 1;
    const request = lastRead;
    const changesBefore = changes;
    const linkedId = readLinkedId();
    try {
      const [list, thread] = await Promise.all([readThreads(), readLinked(linkedId)]);
      if (request !== lastRead) return true;
      if (changes !== changesBefore) return await read();
      threads.value = list.items;
      nextCursor.value = list.cursor;
      canComment.value = list.canComment;
      linked.value = thread;
      isLinkBroken.value = linkedId !== undefined && !thread;
      failure.value = undefined;
      return true;
    } catch (error) {
      if (request !== lastRead) return true;
      if (isVerdict(error)) threads.value = linked.value = undefined;
      if (!threads.value) failure.value = error;
      return isVerdict(error);
    }
  }

  // What the user may do can change without another revision, so each answer of the API counts.
  watch([readItem, readLinkedId], () => void read(), { immediate: true });
  useLiveComments(workspaceId, readItem, read, countRequests);

  /** What it takes to load again what is shown now. */
  function countRequests(): number {
    const shown = threads.value ?? [];
    const extended = shown.filter(({ replies }) => replies.items.length > LATEST_REPLIES);
    const pages = Math.max(1, Math.ceil(shown.length / MOST_ENTRIES));
    return pages + extended.length + (linked.value ? 1 : 0);
  }

  function updateThread(id: string, update: (thread: CommentThread) => CommentThread): void {
    const apply = (thread: CommentThread): CommentThread =>
      thread.comment.id === id ? update(thread) : thread;
    threads.value = threads.value?.map(apply);
    if (linked.value) linked.value = apply(linked.value);
  }

  // Once the user gave up what they typed, nothing holds the place of what is gone.
  watch(
    () => [...(threads.value ?? []), linked.value].map((thread) => thread && dropUnneeded(thread)),
    (kept) => {
      const others = kept.slice(0, -1).filter((thread) => thread !== undefined);
      const isSameAsShown =
        others.length === threads.value?.length &&
        others.every((thread, index) => thread === threads.value?.[index]);
      if (threads.value && !isSameAsShown) threads.value = others;
      const last = kept.at(-1);
      if (last !== linked.value) linked.value = last;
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
  async function change<Result>(send: () => Promise<Result>): Promise<Result> {
    try {
      const result = await send();
      changes += 1;
      return result;
    } catch (refusal) {
      if (isVerdict(refusal)) await read();
      throw refusal;
    }
  }

  async function loadMore(): Promise<void> {
    const { value: cursor } = nextCursor;
    if (!cursor) return;
    const page = await readPage(ENTRIES_AT_ONCE, cursor);
    // The page can end elsewhere since then.
    if (cursor !== nextCursor.value) return loadMore();
    changes += 1;
    const known = threads.value ?? [];
    threads.value = [...known, ...page.items.filter((thread) => !isThreadIn(known, thread))];
    nextCursor.value = page.nextCursor;
  }

  function toParams({ id }: WorkItemComment) {
    return { path: { ...path, commentId: id } };
  }

  return {
    threads: computed(() =>
      threads.value?.filter(({ comment }) => comment.id !== linked.value?.comment.id),
    ),
    linked,
    isLinkBroken,
    failure,
    canComment,
    hasMore: computed(() => nextCursor.value !== undefined),
    reload: read,
    loadMore,
    async loadReplies(thread, direction) {
      const page = await readReplies(thread, direction, ENTRIES_AT_ONCE);
      changes += 1;
      updateThread(thread.comment.id, (shown) => addReplies(shown, direction, page));
    },
    async start(body) {
      await change(() =>
        unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments", {
            params: { path },
            body: { body },
          }),
        ),
      );
      await read();
    },
    async reply({ comment }, body) {
      const added = await change(() =>
        unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments", {
            params: { path },
            body: { body, threadId: comment.id },
          }),
        ),
      );
      const isGapLeft = [...(threads.value ?? []), linked.value].some(
        (thread) => thread?.comment.id === comment.id && thread.replies.nextCursor,
      );
      updateThread(comment.id, (thread) => addReply(thread, added));
      // The replies between those that were shown and this one follow with the next answer.
      if (isGapLeft) await read();
    },
    async edit(comment, updatedAt, body) {
      const changed = await change(() =>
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
      await change(() =>
        unwrap(
          $api.DELETE("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}", {
            params: toParams(comment),
          }),
        ),
      );
      await read();
    },
    async react(comment, reaction, isOn) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/reactions/{reaction}";
      const params = { path: { ...path, commentId: comment.id, reaction } };
      const changed = await change(() =>
        unwrap(isOn ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      updateThread(comment.threadId, (thread) => replaceComment(thread, changed));
    },
    async assign(comment, userId) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment";
      const params = toParams(comment);
      const changed = await change(() =>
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
      const changed = await change(() =>
        unwrap(isDone ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      updateThread(comment.threadId, (thread) => replaceComment(thread, changed));
    },
    async pin({ comment }, isPinned) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/pin";
      const params = toParams(comment);
      await change(() =>
        unwrap(isPinned ? $api.PUT(address, { params }) : $api.DELETE(address, { params })),
      );
      // It has another place among the threads.
      await read();
    },
    async resolve({ comment }, isResolved) {
      const address =
        "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/resolution";
      const params = toParams(comment);
      const changed = await change(() =>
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
