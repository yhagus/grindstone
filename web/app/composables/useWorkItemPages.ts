import type { components } from "~/generated/api";

type QueryAnswer = Awaited<ReturnType<ReturnType<typeof useWorkItemQuery>>>;
type AnsweredGroup = components["schemas"]["v1QueryWorkItemsResponseGroup"];

/** The work items with one value, as far as they are loaded. Without groups, there is one with an empty value. */
export interface WorkItemPart {
  value: string;
  /** Of all its work items, not only of the loaded ones. */
  count: number;
  /** Each work item once. `undefined` until the first of them are loaded. */
  items: readonly WorkItem[] | undefined;
  hasMore: boolean;
  isLoading: boolean;
  /** Why the last attempt to load more did not succeed. */
  failure: unknown;
}

export interface WorkItemPages {
  /** `undefined` until something is loaded. */
  parts: ComputedRef<readonly WorkItemPart[] | undefined>;
  /** How many work items match. One with several values counts once. */
  total: Readonly<Ref<number>>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Starts again after `failure`. */
  retry(): Promise<void>;
  /** The keys of custom fields that the API does not show to the user. Everything else is loaded without them. */
  refusedFields: Readonly<ShallowRef<readonly string[]>>;
  /** Loads the next work items of a part. A second call meanwhile waits for the same ones. Never throws. */
  loadMore(partValue: string): Promise<void>;
  /**
   * Shows a newer state of a work item, wherever it is loaded, and then checks again where it belongs: at
   * once, or as soon as no place is held.
   */
  replaceItem(item: WorkItem): void;
  /** Takes out a work item that is gone for the user. */
  forgetItem(itemId: string): void;
  /**
   * Loads again as much as is loaded, which can take several requests. What is there stays when the API cannot
   * say what is there now. Calls while this runs lead to one more check together.
   */
  checkAgain(): Promise<void>;
  /** Keeps the work item at this place while the user is at it, even if it belongs elsewhere now. */
  holdPlace(placeKey: string | undefined): void;
}

/** How many work items one request loads: at the start, at the start of each group, and after that. */
const FIRST_LIMIT = 50;
const GROUP_LIMIT = 20;
const NEXT_LIMIT = 100;
/** The most work items that a check of all groups asks for in one request. */
const MOST_CHECKED_AT_ONCE = 1000;
/** The most custom fields that one request can name. */
const MOST_FIELDS = 50;

interface StoredPart {
  value: string;
  count: number;
  /** `undefined` for a group of which the API gave only the count. */
  itemIds: readonly string[] | undefined;
  /** Absent once everything is loaded. */
  nextCursor?: string;
}

interface Stored {
  total: number;
  parts: readonly StoredPart[];
}

/**
 * The work items of a query, which every layout loads through this. It starts with one request, also for all
 * groups together, and goes on by cursor. Another query or field to group by starts afresh. The API allows
 * only so many requests a minute, so ask for more only when somebody can see it.
 */
export function useWorkItemPages(
  workspaceId: string,
  source: {
    readQuery: () => WorkItemQuery;
    /** Empty for no groups. */
    readGroupBy: () => string;
    /** The keys of the custom fields whose values are visible. */
    readFields: () => readonly string[];
  },
): WorkItemPages {
  const queryWorkItems = useWorkItemQuery(workspaceId);
  const { remember: rememberReference } = useWorkItemReferences(workspaceId, () => []);

  const itemsById = shallowReactive(new Map<string, WorkItem>());
  const stored = shallowRef<Stored>();
  const failure = shallowRef<unknown>();
  const refusedFields = shallowRef<readonly string[]>([]);
  const partFailures = shallowReactive(new Map<string, unknown>());
  const loadingParts = shallowReactive(new Map<string, Promise<void>>());

  /** Counts the starts, so that no answer to an earlier query arrives in a later one. */
  let currentStart = 0;
  let heldPlace: string | undefined;
  /** Whether a work item may belong elsewhere since it was replaced. */
  let isOutdated = false;

  function listFields(): string[] {
    const refused = refusedFields.value;
    return source
      .readFields()
      .filter((key) => !refused.includes(key))
      .slice(0, MOST_FIELDS);
  }

  async function ask(
    part: Pick<WorkItemQueryBody, "group" | "cursor" | "limit" | "groupLimit">,
  ): Promise<QueryAnswer> {
    const fields = listFields();
    const groupBy = source.readGroupBy() || undefined;
    try {
      return await queryWorkItems({ ...source.readQuery(), groupBy, fields, ...part });
    } catch (refusal) {
      const refused = listRefusedFields(refusal, fields);
      if (refused.length === 0) throw refusal;
      refusedFields.value = [...refusedFields.value, ...refused];
      return ask(part);
    }
  }

  /** Returns the IDs. An answer that was on its way can be older than what is known. */
  function remember(items: readonly WorkItem[]): string[] {
    for (const item of items) {
      const known = itemsById.get(item.id);
      if (!known || !isLaterState(known, item)) itemsById.set(item.id, item);
    }
    return [...new Set(items.map(({ id }) => id))];
  }

  function toPart({ value, count, items, nextCursor }: AnsweredGroup): StoredPart {
    return { value, count, itemIds: items && remember(items), nextCursor };
  }

  async function askForStart(limit: number): Promise<Stored> {
    const isGrouped = source.readGroupBy() !== "";
    const answer = await ask(isGrouped ? { groupLimit: limit } : { limit });
    answer.references?.forEach(rememberReference);
    const { total, items, nextCursor } = answer;
    const all = { value: "", count: total, items, nextCursor };
    return { total, parts: isGrouped ? answer.groups.map(toPart) : [toPart(all)] };
  }

  async function extend(part: StoredPart, limit: number): Promise<StoredPart> {
    const group = source.readGroupBy() ? part.value : undefined;
    const answer = await ask({ group, cursor: part.nextCursor, limit });
    answer.references?.forEach(rememberReference);
    const itemIds = new Set([...(part.itemIds ?? []), ...remember(answer.items)]);
    return { ...part, itemIds: [...itemIds], nextCursor: answer.nextCursor };
  }

  function show(current: Stored): void {
    stored.value = current;
    const shownIds = new Set(current.parts.flatMap(({ itemIds }) => itemIds ?? []));
    for (const id of itemsById.keys()) {
      if (!shownIds.has(id)) itemsById.delete(id);
    }
  }

  /** Two answers about the same work items could undo each other, so each request waits for the one before. */
  let lastTask: Promise<void> = Promise.resolve();
  function enqueue(task: () => Promise<void>): Promise<void> {
    lastTask = lastTask.then(task);
    return lastTask;
  }

  function start(): Promise<void> {
    const ownStart = ++currentStart;
    waitingCheck = undefined;
    loadingParts.clear();
    refusedFields.value = [];
    isOutdated = false;
    // The requests of the query before do not matter any more.
    lastTask = loadStart(ownStart);
    return lastTask;
  }

  async function loadStart(ownStart: number): Promise<void> {
    try {
      const current = await askForStart(source.readGroupBy() ? GROUP_LIMIT : FIRST_LIMIT);
      if (ownStart !== currentStart) return;
      partFailures.clear();
      show(current);
      failure.value = undefined;
    } catch (refusal) {
      if (ownStart === currentStart) failure.value = refusal;
    }
  }

  async function loadPart(value: string, ownStart: number): Promise<void> {
    const part = stored.value?.parts.find((one) => one.value === value);
    if (ownStart !== currentStart || !part || !hasMore(part)) return;
    try {
      const extended = await extend(part, part.itemIds ? NEXT_LIMIT : GROUP_LIMIT);
      if (ownStart !== currentStart || !stored.value) return;
      const { total, parts } = stored.value;
      // A work item can have been forgotten meanwhile.
      const itemIds = extended.itemIds?.filter((id) => itemsById.has(id));
      const { nextCursor } = extended;
      stored.value = {
        total,
        parts: parts.map((one) => (one.value === value ? { ...one, itemIds, nextCursor } : one)),
      };
      partFailures.delete(value);
    } catch (refusal) {
      if (ownStart === currentStart) partFailures.set(value, refusal);
    }
  }

  function loadMore(value: string): Promise<void> {
    const ownStart = currentStart;
    const loading =
      loadingParts.get(value) ??
      enqueue(() => loadPart(value, ownStart)).finally(() => {
        if (ownStart === currentStart) loadingParts.delete(value);
      });
    loadingParts.set(value, loading);
    return loading;
  }

  /** Asks for the same parts again, each as far as it is loaded. */
  async function askAgain({ parts }: Stored): Promise<Stored> {
    const lengths = new Map(parts.map(({ value, itemIds = [] }) => [value, itemIds.length]));
    const longest = Math.min(NEXT_LIMIT, Math.max(...lengths.values(), GROUP_LIMIT));
    const isLittle = longest * parts.length <= MOST_CHECKED_AT_ONCE;
    const current = await askForStart(isLittle ? longest : GROUP_LIMIT);

    async function catchUp(part: StoredPart): Promise<StoredPart> {
      let reached = part;
      const wanted = lengths.get(part.value) ?? 0;
      while (reached.nextCursor && (reached.itemIds?.length ?? 0) < wanted) {
        const missing = wanted - (reached.itemIds?.length ?? 0);
        reached = await extend(reached, Math.min(NEXT_LIMIT, missing));
      }
      return reached;
    }
    return { total: current.total, parts: await Promise.all(current.parts.map(catchUp)) };
  }

  let waitingCheck: Promise<void> | undefined;

  async function check(ownStart: number): Promise<void> {
    waitingCheck = undefined;
    const before = stored.value;
    if (ownStart !== currentStart || !before) return;
    isOutdated = false;
    try {
      const current = await askAgain(before);
      if (ownStart !== currentStart || !stored.value) return;
      const parts = keepPlace(heldPlace, stored.value.parts, current.parts);
      show({ total: current.total, parts });
      isOutdated ||= !isSame(listItemIds(parts), listItemIds(current.parts));
    } catch {
      // The next check asks again, at the latest when the user goes on to another place.
      isOutdated = true;
    }
  }

  async function checkAgain(): Promise<void> {
    if (failure.value) return start();
    const ownStart = currentStart;
    waitingCheck ??= enqueue(() => check(ownStart));
    return waitingCheck;
  }

  // The caller can make a new but equal query at any time.
  watch(
    () => JSON.stringify([source.readQuery(), source.readGroupBy()]),
    () => void start(),
    { immediate: true },
  );
  watch(source.readFields, (fields, before) => {
    if (fields.some((key) => !before.includes(key))) void checkAgain();
  });
  onScopeDispose(onTabReturn(() => void checkAgain()));

  return {
    parts: computed(() =>
      stored.value?.parts.map((part) => ({
        value: part.value,
        count: part.count,
        items: part.itemIds?.flatMap((id) => itemsById.get(id) ?? []),
        hasMore: hasMore(part),
        isLoading: loadingParts.has(part.value),
        failure: partFailures.get(part.value),
      })),
    ),
    total: computed(() => stored.value?.total ?? 0),
    failure,
    retry: start,
    refusedFields,
    loadMore,
    replaceItem(item) {
      const known = itemsById.get(item.id);
      if (known && !isLaterState(known, item)) itemsById.set(item.id, item);
      if (heldPlace === undefined) void checkAgain();
      else isOutdated = true;
    },
    forgetItem(itemId) {
      if (!stored.value || !itemsById.has(itemId)) return;
      const { total, parts } = stored.value;
      show({
        total: total - 1,
        parts: parts.map((part) =>
          part.itemIds?.includes(itemId)
            ? {
                ...part,
                count: part.count - 1,
                itemIds: part.itemIds.filter((id) => id !== itemId),
              }
            : part,
        ),
      });
    },
    checkAgain,
    holdPlace(placeKey) {
      if (placeKey === heldPlace) return;
      heldPlace = placeKey;
      if (isOutdated) void checkAgain();
    },
  };
}

function hasMore({ itemIds, nextCursor, count }: StoredPart): boolean {
  return itemIds ? nextCursor !== undefined : count > 0;
}

function listItemIds(parts: readonly StoredPart[]): Record<string, readonly string[]> {
  return Object.fromEntries(parts.map(({ value, itemIds = [] }) => [value, itemIds]));
}

/** The API names a field that it refuses by its position among `fields`. */
function listRefusedFields(refusal: unknown, fields: readonly string[]): string[] {
  return rejectedFields(refusal).flatMap((path) => {
    const [part, index] = path.split(".");
    return part === "fields" ? (fields[Number(index)] ?? []) : [];
  });
}

/**
 * Puts the work item at `placeKey` back to where it was among `before`. Until the user leaves it, it is in no
 * group in which it was not before.
 */
function keepPlace(
  placeKey: string | undefined,
  before: readonly StoredPart[],
  current: readonly StoredPart[],
): readonly StoredPart[] {
  const partIndex = before.findIndex(({ value, itemIds }) =>
    itemIds?.some((id) => toPlaceKey(value, id) === placeKey),
  );
  const former = before[partIndex];
  const formerIds = former?.itemIds ?? [];
  const heldId = formerIds.find((id) => toPlaceKey(former?.value ?? "", id) === placeKey);
  if (!former || heldId === undefined) return current;

  const formerValues = before
    .filter(({ itemIds }) => itemIds?.includes(heldId))
    .map(({ value }) => value);
  const others = current.map((part) =>
    formerValues.includes(part.value) && part.value !== former.value
      ? part
      : { ...part, itemIds: part.itemIds?.filter((id) => id !== heldId) },
  );
  if (!others.some(({ value }) => value === former.value)) {
    // The group ended with this work item.
    const values = others.map(({ value }) => value);
    const emptied = { value: former.value, count: 0, itemIds: [] };
    others.splice(findPlaceAfter(before.slice(0, partIndex), values), 0, emptied);
  }
  const idsAbove = formerIds.slice(0, formerIds.indexOf(heldId)).map((value) => ({ value }));
  return others.map((part) =>
    part.value === former.value
      ? {
          ...part,
          itemIds: (part.itemIds ?? []).toSpliced(
            findPlaceAfter(idsAbove, part.itemIds ?? []),
            0,
            heldId,
          ),
        }
      : part,
  );
}

/** The index right after the last of `above` that is still among `values`. */
function findPlaceAfter(above: readonly { value: string }[], values: readonly string[]): number {
  const known = new Set(values);
  const nearest = above.findLast(({ value }) => known.has(value));
  return nearest ? values.indexOf(nearest.value) + 1 : 0;
}
