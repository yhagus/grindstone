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
  /**
   * The groups of the dated ones, as far as they are loaded. One with several values is in each of their groups.
   * One that just got its first dates stays among the undated ones until its group is known.
   */
  datedGroups: ComputedRef<readonly WorkItemPart[]>;
  /** How many there are of each, also of those that are not loaded. */
  datedCount: ComputedRef<number>;
  undatedCount: ComputedRef<number>;
  /** Whether work items of the range are on their way, so that others can be missing or stand for them. */
  isLoading: ComputedRef<boolean>;
  /** Whether nothing is known of the present range and query yet. What is there comes from those before. */
  isStarting: Readonly<Ref<boolean>>;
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
    /** The key of the field that groups the dated ones. Empty or absent for no groups. */
    readGroupBy?: () => string;
    /** Hears that the user lost access to the work item at the held place, once it is gone from there. */
    onHeldGone: (item: WorkItem) => void;
  },
): WorkItemSchedule {
  const readGroupBy = source.readGroupBy ?? (() => "");
  function loadPages(
    readSchedule: () => WorkItemQuery["schedule"],
    readGroups: () => string,
  ): WorkItemPages {
    return useWorkItemPages(workspaceId, {
      readQuery: () => ({ ...source.readQuery(), schedule: readSchedule() }),
      readGroupBy: readGroups,
      readFields: source.readFields,
      onHeldGone: source.onHeldGone,
    });
  }
  const datedPages = loadPages(() => {
    const { first, last } = source.readRange();
    return { from: first, to: last };
  }, readGroupBy);
  const undatedPages = loadPages(
    () => ({ undated: true }),
    () => "",
  );

  const datedParts = computed(() => datedPages.parts.value);
  const undatedPart = computed(() => undatedPages.parts.value?.[0]);
  const expected = shallowReactive(new Map<string, ItemDates>());

  /** Each work item once. Since a change, both can have it, one of them in an earlier state. */
  const storedById = computed(() => {
    const items = new Map<string, WorkItem>();
    const loaded = [...(datedParts.value ?? []), ...(undatedPart.value ? [undatedPart.value] : [])];
    for (const item of loaded.flatMap((part) => part.items ?? [])) {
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
    items: readonly WorkItem[],
    belongs: (item: WorkItem) => boolean,
  ): readonly WorkItem[] {
    const order = new Map(items.map(({ id }, index) => [id, index]));
    return shown.value
      .filter(belongs)
      .toSorted((one, other) => (order.get(one.id) ?? -1) - (order.get(other.id) ?? -1));
  }
  function isInRange(item: WorkItem): boolean {
    const span = readDaySpan(item);
    return span !== undefined && hasCommonDay(span, source.readRange());
  }
  const groupedIds = computed(
    () => new Set((datedParts.value ?? []).flatMap(({ items = [] }) => items.map(({ id }) => id))),
  );
  function waitsForGroup(item: WorkItem): boolean {
    return readGroupBy() !== "" && isInRange(item) && !groupedIds.value.has(item.id);
  }

  const dated = computed(() => {
    const items = datedParts.value?.flatMap((part) => part.items ?? []);
    return items && arrange(items, (item) => isInRange(item) && !waitsForGroup(item));
  });
  const datedGroups = computed(() =>
    (datedParts.value ?? []).map((part): WorkItemPart => {
      const ids = new Set(part.items?.map(({ id }) => id));
      const items =
        readGroupBy() === ""
          ? dated.value
          : arrange(part.items ?? [], (item) => ids.has(item.id) && isInRange(item));
      return { ...part, items, count: count(part.hasMore, part.count, items) };
    }),
  );
  const undated = computed(
    () =>
      undatedPart.value?.items &&
      arrange(
        undatedPart.value.items,
        (item) => readDaySpan(item) === undefined || waitsForGroup(item),
      ),
  );

  const hasMoreDated = computed(() => datedParts.value?.some(({ hasMore }) => hasMore) ?? false);
  watch(
    datedParts,
    (parts = []) => {
      const loaded = parts.reduce((sum, { items = [] }) => sum + items.length, 0);
      if (loaded >= MOST_LOADED || parts.some(({ isLoading }) => isLoading)) return;
      // Of a group without work items here, only the count is known. There can be hundreds of those.
      const next = parts.find(({ items, hasMore, failure }) => items && hasMore && !failure);
      if (next) void datedPages.loadMore(next.value);
    },
    { immediate: true },
  );

  return {
    dated,
    undated,
    datedGroups,
    datedCount: computed(() => count(hasMoreDated.value, datedPages.total.value, dated.value)),
    undatedCount: computed(() => {
      const { hasMore = false, count: known = 0 } = undatedPart.value ?? {};
      return count(hasMore, known, undated.value);
    }),
    isLoading: computed(
      () =>
        datedPages.isStarting.value ||
        (datedParts.value?.some(({ isLoading }) => isLoading) ?? !datedPages.failure.value),
    ),
    isStarting: datedPages.isStarting,
    hasMoreDated,
    async loadMoreDated() {
      const next = datedParts.value?.find(({ hasMore }) => hasMore);
      if (next) await datedPages.loadMore(next.value);
    },
    datedFailure: computed(
      () => datedParts.value?.find(({ failure }) => failure !== undefined)?.failure,
    ),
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
      for (const pages of [datedPages, undatedPages]) {
        const isThere = pages.parts.value?.some(({ value, items }) =>
          items?.some(({ id }) => toPlaceKey(value, id) === placeKey),
        );
        pages.holdPlace(isThere ? placeKey : undefined);
      }
    },
  };
}

/** What is shown is newer than the count of the API, but only the API knows of what is not loaded. */
function count(hasMore: boolean, known: number, items: readonly WorkItem[] = []): number {
  return hasMore ? Math.max(known, items.length) : items.length;
}
