/** How many entries appear at once. */
const ENTRIES_AT_ONCE = 20;

interface WorkItemTime {
  /** The entries that the user may view, the newest first, with their totals. `undefined` until they are loaded. */
  time: Readonly<ShallowRef<TimeEntries | undefined>>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Asks the API again. The entries stay when it gives no verdict. */
  reload(): Promise<unknown>;
  loadMore(): Promise<void>;
  /** The changes end once the entries show the state after them, also after a refusal. */
  create(description: string, intervals: TimeSpan[]): Promise<TimeEntry>;
  correct(entry: TimeEntry, correction: TimeEntryCorrection): Promise<TimeEntry>;
  stop(entry: TimeEntry): Promise<TimeEntry>;
  remove(entry: TimeEntry): Promise<void>;
}

/** The time that is recorded on the work item with the ID `itemId`. It is loaded as long as it was before. */
export function useWorkItemTime(workspaceId: string, itemId: string): WorkItemTime {
  const requests = useTimeEntryRequests(workspaceId);

  async function readAsMuch(shown: TimeEntries | undefined): Promise<TimeEntries> {
    const count = shown?.items.length ?? 0;
    let list = await requests.list(itemId, { limit: ENTRIES_AT_ONCE });
    while (list.nextCursor && list.items.length < count) {
      const page = await requests.list(itemId, { limit: ENTRIES_AT_ONCE, cursor: list.nextCursor });
      list = addPage(list, page);
    }
    return list;
  }

  const { state: time, failure, load, extend } = usePagedReading<TimeEntries>({ read: readAsMuch });
  void load();
  useClockJump(() => {
    if (time.value?.items.some(({ state }) => state === "running")) void load();
  });

  async function change<Result>(request: Promise<Result>): Promise<Result> {
    try {
      return await request;
    } finally {
      await load();
    }
  }

  return {
    time,
    failure,
    reload: () => load(),
    loadMore: () =>
      extend(
        ({ nextCursor }) =>
          nextCursor
            ? requests.list(itemId, { limit: ENTRIES_AT_ONCE, cursor: nextCursor })
            : undefined,
        addPage,
      ),
    create: (description, intervals) => change(requests.create(itemId, description, intervals)),
    correct: (entry, correction) => change(requests.correct(itemId, entry, correction)),
    stop: (entry) => change(requests.stop(itemId, entry)),
    remove: (entry) => change(requests.remove(itemId, entry)),
  };
}

/** The totals of the latest answer count. An entry that is there already stays where it is. */
function addPage(shown: TimeEntries, page: TimeEntries): TimeEntries {
  const known = new Set(shown.items.map(({ id }) => id));
  return { ...page, items: [...shown.items, ...page.items.filter(({ id }) => !known.has(id))] };
}
