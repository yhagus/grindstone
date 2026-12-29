/** How many dates appear at once. */
const OCCURRENCES_AT_ONCE = 20;

interface LoadedOccurrences {
  /** What became of the dates of the schedule, the latest first. `undefined` until they are loaded. */
  occurrences: ComputedRef<readonly RecurringWorkItemOccurrence[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  hasMore: ComputedRef<boolean>;
  loadMore(): Promise<void>;
  /** Asks the API again for as much as is shown. The dates stay when it gives no verdict. */
  reload(): Promise<unknown>;
  /** Tries a failed date again and shows the answer in its place, which can be another failure. */
  retry(occurrenceId: string): Promise<RecurringWorkItemOccurrence>;
}

/** What became of the dates of one schedule. No live message tells of them. */
export function useRecurringWorkItemOccurrences(
  workspaceId: string,
  scheduleId: string,
): LoadedOccurrences {
  const requests = useRecurringWorkItemRequests(workspaceId);

  const readPage = (cursor?: string): Promise<OccurrencePage> =>
    requests.loadOccurrences(scheduleId, { limit: OCCURRENCES_AT_ONCE, cursor });

  async function readAsMuch(shown: OccurrencePage | undefined): Promise<OccurrencePage> {
    const count = shown?.items.length ?? 0;
    let list = await readPage();
    while (list.nextCursor && list.items.length < count) {
      list = addPage(list, await readPage(list.nextCursor));
    }
    return list;
  }

  const {
    state: list,
    failure,
    load,
    change,
    extend,
  } = usePagedReading<OccurrencePage>({ read: readAsMuch });
  void load();

  return {
    occurrences: computed(() => list.value?.items),
    failure,
    hasMore: computed(() => list.value?.nextCursor !== undefined),
    loadMore: () =>
      extend(({ nextCursor }) => (nextCursor ? readPage(nextCursor) : undefined), addPage),
    reload: () => load(),
    async retry(occurrenceId) {
      const current = await requests.retryOccurrence(scheduleId, occurrenceId);
      change((shown) => ({
        ...shown,
        items: shown.items.map((each) => (each.id === current.id ? current : each)),
      }));
      return current;
    },
  };
}

function addPage(shown: OccurrencePage, page: OccurrencePage): OccurrencePage {
  const known = new Set(shown.items.map(({ id }) => id));
  return { ...page, items: [...shown.items, ...page.items.filter(({ id }) => !known.has(id))] };
}
