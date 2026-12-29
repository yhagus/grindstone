/** How many entries appear at once, and the most that the API puts into one answer or takes in one change. */
const ENTRIES_AT_ONCE = 20;
const MOST_ENTRIES = 100;

export interface Inbox {
  /** Those of the view, the newest first. `undefined` until they are loaded. */
  entries: ComputedRef<readonly InboxEntry[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  hasMore: ComputedRef<boolean>;
  loadMore(): Promise<void>;
  /** Asks the API again for as much as is shown. */
  reload(): Promise<unknown>;
  /** Changes whole entries, as far as the user has seen them. */
  change(entries: readonly InboxEntry[], change: InboxChange): Promise<void>;
  /** Marks one notification as read. */
  read(notification: InboxNotification): Promise<void>;
  /** Marks everything in the view as read, also what is not loaded, but nothing that came since. */
  readAll(): Promise<void>;
  /** Rises each time that entries went because their work item or page is out of reach now. */
  losses: Readonly<Ref<number>>;
  /** Rises each time that the API had notifications that came since the user last saw the view. */
  arrivals: Readonly<Ref<number>>;
}

interface EntryList {
  items: readonly InboxEntry[];
  nextCursor?: string;
  asOf?: string;
}

/**
 * The notifications of the user in one view of the workspace. It follows the live connection: whatever
 * changes, as much is loaded again as was there before.
 */
export function useInbox(workspaceId: string, readView: () => InboxView): Inbox {
  const { $api, $live } = useNuxtApp();
  const { showCounts, wakeUps, noteSnooze } = useInboxCounts();
  const path = { workspaceId };

  const losses = ref(0);
  const arrivals = ref(0);
  let hasAsked = false;

  function readPage(view: InboxView, limit: number, cursor?: string) {
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/inbox", {
        params: { path, query: { view, limit, cursor } },
      }),
    );
  }

  /** The entries that came since, and as many as were shown below them. */
  async function readAsMuch(
    before: EntryList | undefined,
    noteRequests: NoteRequests,
  ): Promise<EntryList> {
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    if (!hasAsked) await $live.untilSubscribed(workspaceId);
    hasAsked = true;
    const view = readView();
    const shown = before?.items ?? [];
    const known = new Set(shown.map(({ groupKey }) => groupKey));
    const limit = Math.min(MOST_ENTRIES, Math.max(ENTRIES_AT_ONCE, shown.length));
    noteRequests(1);
    const first = await readPage(view, limit);
    let { items, nextCursor } = first;
    const countNew = (): number => items.filter(({ groupKey }) => !known.has(groupKey)).length;
    while (nextCursor && items.length < shown.length + countNew()) {
      noteRequests(1);
      const page = await readPage(view, ENTRIES_AT_ONCE, nextCursor);
      items = addEntries(items, page.items);
      nextCursor = page.nextCursor;
    }
    return { items, nextCursor, asOf: first.asOf };
  }

  const {
    state: list,
    failure,
    load,
    change: changeList,
    clear,
    extend,
  } = usePagedReading<EntryList>({
    read: readAsMuch,
    onRead(fresh, shown) {
      if (shown && hasNews(fresh.items, shown.asOf)) arrivals.value += 1;
    },
  });

  const reading = createLiveReading(load, () =>
    Math.max(1, Math.ceil((list.value?.items.length ?? 0) / MOST_ENTRIES)),
  );

  watch(
    readView,
    () => {
      clear();
      void load();
    },
    { immediate: true },
  );
  watch(wakeUps, () => reading.request());
  onScopeDispose(onTabReturn(reading.request));
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "refused") return clear();
    // What a rule does to the inbox or a work item has a message of its own.
    if (message.type === "views" || message.type === "automation_runs" || !hasAsked) return;
    if (message.type === "work_items" || message.type === "pages") dropSources(message.removed);
    reading.request();
  });

  /** Takes away what is about these work items or pages before the API is asked, because the user may not see it any more. */
  function dropSources(lostIds: readonly string[]): void {
    if (lostIds.length === 0) return;
    const countBefore = list.value?.items.length ?? 0;
    changeList((shown) => ({
      ...shown,
      items: hideLostSources(shown.items, lostIds),
    }));
    if ((list.value?.items.length ?? 0) < countBefore) losses.value += 1;
  }

  /** Shows the state after a change of the user's own in `view`, and then asks for that of the API. */
  function show(
    view: InboxView,
    update: (items: readonly InboxEntry[]) => readonly InboxEntry[],
    counts: InboxCounts,
  ): void {
    showCounts(workspaceId, counts);
    changeList((shown) => (view === readView() ? { ...shown, items: update(shown.items) } : shown));
    reading.requestOwn();
  }

  return {
    entries: computed(() => list.value?.items),
    failure,
    hasMore: computed(() => list.value?.nextCursor !== undefined),
    loadMore: () =>
      extend(
        ({ nextCursor }) =>
          nextCursor ? readPage(readView(), ENTRIES_AT_ONCE, nextCursor) : undefined,
        (shown, { items, nextCursor }) => ({
          ...shown,
          items: addEntries(shown.items, items),
          nextCursor,
        }),
      ),
    reload: () => load(),
    async change(entries, change) {
      const view = readView();
      const until = list.value?.asOf;
      for (let start = 0; start < entries.length; start += MOST_ENTRIES) {
        const chosen = entries.slice(start, start + MOST_ENTRIES);
        const groupKeys = chosen.map(({ groupKey }) => groupKey);
        const counts = await unwrap(
          $api.PATCH("/api/v1/workspaces/{workspaceId}/inbox", {
            params: { path },
            body: { groupKeys, view, until, ...change },
          }),
        );
        show(view, (items) => changeEntries(items, view, groupKeys, change), counts);
      }
      if (change.snooze?.until) noteSnooze(change.snooze.until);
    },
    async read({ id }) {
      const view = readView();
      const counts = await unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/inbox", {
          params: { path },
          body: { notificationIds: [id], isRead: true },
        }),
      );
      show(view, (items) => readNotification(items, view, id), counts);
    },
    async readAll() {
      const { asOf: until, items = [] } = list.value ?? {};
      if (!until) return;
      const view = readView();
      const counts = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/inbox/read-all", {
          params: { path },
          body: { view, until },
        }),
      );
      const groupKeys = items.map(({ groupKey }) => groupKey);
      show(view, (shown) => changeEntries(shown, view, groupKeys, { isRead: true }), counts);
    },
    losses,
    arrivals,
  };
}

function hasNews(items: readonly InboxEntry[], asOf: string | undefined): boolean {
  // An empty view has no such moment.
  const seenAt = asOf ? Date.parse(asOf) : 0;
  return items.some(({ notifications }) =>
    notifications.some(({ createdAt }) => Date.parse(createdAt) > seenAt),
  );
}

/** Later pages can have an entry again whose place changed meanwhile. The one that is shown stays. */
function addEntries(shown: readonly InboxEntry[], others: readonly InboxEntry[]): InboxEntry[] {
  const known = new Set(shown.map(({ groupKey }) => groupKey));
  return [...shown, ...others.filter(({ groupKey }) => !known.has(groupKey))];
}
