import type { DaySpan } from "~/utils/civilDays";
import type { WorkItemQuery } from "~/utils/workItemLayouts";
import type { ItemDates } from "~/utils/workItemSchedule";

export interface WorkItemSchedule {
  /**
   * The work items on any day of the range, in the order of the query. `undefined` until some are loaded. The
   * dates are those that `expectDates()` said, if it did.
   */
  dated: ComputedRef<readonly WorkItem[] | undefined>;
  /** Those without a date that the user may view, page by page. */
  undated: ComputedRef<readonly WorkItem[] | undefined>;
  /** How many there are of each, also of those that are not loaded. */
  datedCount: ComputedRef<number>;
  undatedCount: ComputedRef<number>;
  /** Whether work items of the range are on their way, so that others can be missing or stand for them. */
  isLoading: ComputedRef<boolean>;
  /** Whether the range has more than this loads by itself. Say so, and offer `loadMoreDated()`. */
  hasMoreDated: ComputedRef<boolean>;
  loadMoreDated(): Promise<void>;
  /** Why the last attempt to load more of them did not succeed. */
  datedFailure: ComputedRef<unknown>;
  hasMoreUndated: ComputedRef<boolean>;
  loadMoreUndated(): Promise<void>;
  undatedFailure: ComputedRef<unknown>;

  /** The rest is as in `WorkItemPages`, about both together. */
  failure: ComputedRef<unknown>;
  retry(): Promise<void>;
  refusedFields: ComputedRef<readonly string[]>;
  /** The last known state of a loaded work item, with the dates that are stored. */
  findStored(itemId: string): WorkItem | undefined;
  /** Shows other dates than the stored ones while a change is on its way. `undefined` ends that. */
  expectDates(itemId: string, dates: ItemDates | undefined): void;
  replaceItem(item: WorkItem): void;
  forgetItem(itemId: string): void;
  checkAgain(): Promise<void>;
  holdPlace(placeKey: string | undefined): void;
}

/** How many work items of a range load without a question. The API allows 100 requests a minute. */
const MOST_LOADED = 500;

/**
 * The key of the place of a work item in a layout with dates. It has one place, whether it has dates or not, so
 * that it keeps the focus when it gets some.
 */
export function toScheduledPlaceKey(itemId: string): string {
  return toPlaceKey("", itemId);
}

/**
 * The work items of a query over time: those on the days of a range, all of them, and those without dates. Both
 * come from `useWorkItemPages()` and follow the live connection. The dates of a work item decide where it is
 * shown, so one that gets other dates moves at once.
 */
export function useWorkItemSchedule(
  workspaceId: string,
  source: {
    readQuery: () => WorkItemQuery;
    /** Up to 400 days. */
    readRange: () => DaySpan;
    /** The keys of the custom fields whose values are visible. */
    readFields: () => readonly string[];
    /** Hears that the user lost access to the work item at the held place, once it is gone from there. */
    onHeldGone: (item: WorkItem) => void;
  },
): WorkItemSchedule {
  function loadPages(readSchedule: () => WorkItemQuery["schedule"]): WorkItemPages {
    return useWorkItemPages(workspaceId, {
      readQuery: () => ({ ...source.readQuery(), schedule: readSchedule() }),
      readGroupBy: () => "",
      readFields: source.readFields,
      onHeldGone: source.onHeldGone,
    });
  }
  const datedPages = loadPages(() => {
    const { first, last } = source.readRange();
    return { from: first, to: last };
  });
  const undatedPages = loadPages(() => ({ undated: true }));

  const datedPart = computed(() => datedPages.parts.value?.[0]);
  const undatedPart = computed(() => undatedPages.parts.value?.[0]);
  const expected = shallowReactive(new Map<string, ItemDates>());

  /** Each work item once. Since a change, both can have it, one of them in an earlier state. */
  const storedById = computed(() => {
    const items = new Map<string, WorkItem>();
    for (const item of [...(datedPart.value?.items ?? []), ...(undatedPart.value?.items ?? [])]) {
      const known = items.get(item.id);
      if (!known || isLaterState(item, known)) items.set(item.id, item);
    }
    return items;
  });
  const shown = computed(() =>
    [...storedById.value.values()].map((item) => ({ ...item, ...expected.get(item.id) })),
  );

  /** `items` as they are shown now, after the ones that only just belong to them. */
  function arrange(
    part: WorkItemPart | undefined,
    belongs: (item: WorkItem) => boolean,
  ): readonly WorkItem[] | undefined {
    if (!part?.items) return undefined;
    const order = new Map(part.items.map(({ id }, index) => [id, index]));
    return shown.value
      .filter(belongs)
      .toSorted((one, other) => (order.get(one.id) ?? -1) - (order.get(other.id) ?? -1));
  }
  const dated = computed(() =>
    arrange(datedPart.value, (item) => {
      const span = readDaySpan(item);
      return span !== undefined && hasCommonDay(span, source.readRange());
    }),
  );
  const undated = computed(() =>
    arrange(undatedPart.value, (item) => readDaySpan(item) === undefined),
  );

  watch(
    datedPart,
    (part) => {
      if (!part?.items || !part.hasMore || part.isLoading || part.failure) return;
      if (part.items.length < MOST_LOADED) void datedPages.loadMore("");
    },
    { immediate: true },
  );

  return {
    dated,
    undated,
    datedCount: computed(() => count(datedPart.value, dated.value)),
    undatedCount: computed(() => count(undatedPart.value, undated.value)),
    isLoading: computed(
      () =>
        datedPages.isStarting.value || (datedPart.value?.isLoading ?? !datedPages.failure.value),
    ),
    hasMoreDated: computed(() => datedPart.value?.hasMore ?? false),
    loadMoreDated: () => datedPages.loadMore(""),
    datedFailure: computed(() => datedPart.value?.failure),
    hasMoreUndated: computed(() => undatedPart.value?.hasMore ?? false),
    loadMoreUndated: () => undatedPages.loadMore(""),
    undatedFailure: computed(() => undatedPart.value?.failure),

    failure: computed(() => datedPages.failure.value ?? undatedPages.failure.value),
    async retry() {
      const failed = [datedPages, undatedPages].filter(({ failure }) => failure.value);
      await Promise.all(failed.map((pages) => pages.retry()));
    },
    refusedFields: computed(() => [
      ...new Set([...datedPages.refusedFields.value, ...undatedPages.refusedFields.value]),
    ]),
    findStored: (itemId) => storedById.value.get(itemId),
    expectDates(itemId, dates) {
      if (dates) expected.set(itemId, dates);
      else expected.delete(itemId);
    },
    replaceItem(item) {
      // The one that does not have it yet looks at once whether it belongs there now.
      datedPages.replaceItem(item);
      undatedPages.replaceItem(item);
    },
    forgetItem(itemId) {
      expected.delete(itemId);
      datedPages.forgetItem(itemId);
      undatedPages.forgetItem(itemId);
    },
    async checkAgain() {
      await Promise.all([datedPages.checkAgain(), undatedPages.checkAgain()]);
    },
    holdPlace(placeKey) {
      for (const [pages, part] of [
        [datedPages, datedPart.value],
        [undatedPages, undatedPart.value],
      ] as const) {
        const isThere = part?.items?.some(({ id }) => toScheduledPlaceKey(id) === placeKey);
        pages.holdPlace(isThere ? placeKey : undefined);
      }
    },
  };
}

/** What is shown is newer than the count of the API, but only the API knows of what is not loaded. */
function count(part: WorkItemPart | undefined, items: readonly WorkItem[] = []): number {
  return part?.hasMore ? Math.max(part.count, items.length) : items.length;
}
