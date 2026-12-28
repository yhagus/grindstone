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
  /** Whether the work items of the present query are still on their way. `parts` has those of the one before. */
  isStarting: Readonly<Ref<boolean>>;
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
   * say what is there now, and is asked again. When it refuses the query, `failure` takes the place of
   * everything. Calls while this runs lead to one more check together. This is for a change of the user's own.
   */
  checkAgain(): Promise<void>;
  /** The same after something that no message follows, such as a refused change. */
  checkNow(): Promise<void>;
  /** Keeps the work item at this place while the user is at it, even if it belongs elsewhere now. */
  holdPlace(placeKey: string | undefined): void;
}

/** How many work items one request loads: at the start, at the start of each group, and after that. */
const FIRST_LIMIT = 50;
const GROUP_LIMIT = 20;
const NEXT_LIMIT = 100;
/** The most work items that a check of all groups asks for in one request. */
const MOST_CHECKED_AT_ONCE = 1000;
/** How many work items an answer about changed ones has. More changes at once lead to a full check. */
const CHANGED_LIMIT = 100;
/** The most custom fields that one request can name. */
export const MOST_QUERIED_FIELDS = 50;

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
 *
 * It follows the live connection by itself. A message names work items but not whether they match the query or
 * where they belong, so one request asks for the matching ones that changed last, with the present counts. Only
 * when that does not tell the place of one, more of what is loaded is read again.
 */
export function useWorkItemPages(
  workspaceId: string,
  source: {
    readQuery: () => WorkItemQuery;
    /** Empty for no groups. */
    readGroupBy: () => string;
    /** The keys of the custom fields whose values are visible. */
    readFields: () => readonly string[];
    /** Hears that the user lost access to the work item at the held place, once it is gone from there. */
    onHeldGone: (item: WorkItem) => void;
    /** A condition of the page that the query does not name, see `useWorkItemQuery()`. */
    fixed?: WorkItemCondition;
  },
): WorkItemPages {
  const queryWorkItems = useWorkItemQuery(workspaceId, source.fixed);
  const { remember: rememberReference, forget: forgetReference } = useWorkItemReferences(
    workspaceId,
    () => [],
  );
  const { $api, $live } = useNuxtApp();

  const itemsById = shallowReactive(new Map<string, WorkItem>());
  const stored = shallowRef<Stored>();
  const failure = shallowRef<unknown>();
  const refusedFields = shallowRef<readonly string[]>([]);
  const partFailures = shallowReactive(new Map<string, unknown>());
  const loadingParts = shallowReactive(new Map<string, Promise<void>>());

  /** Counts the starts, so that no answer to an earlier query arrives in a later one. */
  let currentStart = 0;
  const isStarting = ref(false);
  let heldPlace: string | undefined;
  /** The work item that only has its place because that is held. The counts are without it. */
  let uncountedId: string | undefined;
  /** Whether a work item may belong elsewhere since it was replaced. */
  let isOutdated = false;
  /** Whether anything was asked for, so that it can be out of date. */
  let hasAsked = false;

  /** What messages named since the last check. `isAllChanged` when that can be anything. */
  let changedIds = new Set<string>();
  /** The same for changes of the user's own, of which the state is known already. */
  let ownIds = new Set<string>();
  /** The revision of each work item in the last answer about the query. */
  const answeredRevisions = new Map<string, string>();
  let isAllChanged = false;
  /** The work items that got another state in a field that decides about their place, and are still at the former one. */
  const displacedIds = new Set<string>();
  /** Hears of each request while a read that the user did not ask for runs. */
  let noteRequests: NoteRequests | undefined;
  /** Counts the messages that took something away, and which of them named a work item last. */
  let removals = 0;
  const removedAt = new Map<string, number>();

  function listFields(): string[] {
    const refused = refusedFields.value;
    return source
      .readFields()
      .filter((key) => !refused.includes(key))
      .slice(0, MOST_QUERIED_FIELDS);
  }

  async function ask(
    part: Pick<
      WorkItemQueryBody,
      "group" | "cursor" | "limit" | "groupLimit" | "sorts" | "itemIds"
    >,
  ): Promise<QueryAnswer> {
    hasAsked = true;
    const askedAt = removals;
    const fields = listFields();
    const groupBy = source.readGroupBy() || undefined;
    noteRequests?.(1);
    try {
      const answer = await queryWorkItems({ ...source.readQuery(), groupBy, fields, ...part });
      return leaveOut(answer, (id) => (removedAt.get(id) ?? 0) > askedAt);
    } catch (refusal) {
      const refused = listRefusedFields(refusal, fields);
      if (refused.length === 0) throw refusal;
      refusedFields.value = [...refusedFields.value, ...refused];
      return ask(part);
    }
  }

  /** Takes over a state unless it is older than what is known, as an answer that was on its way can be. */
  function adopt(item: WorkItem): void {
    const known = itemsById.get(item.id);
    if (known && isLaterState(known, item)) return;
    const fields = listFieldsOfPlace(source.readQuery(), source.readGroupBy());
    if (known && !isPlaceKept(known, item, fields)) displacedIds.add(item.id);
    itemsById.set(item.id, item);
  }

  /** Returns the IDs. */
  function remember(items: readonly WorkItem[]): string[] {
    for (const item of items) {
      adopt(item);
      answeredRevisions.set(item.id, item.updatedAt);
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
      if (shownIds.has(id)) continue;
      itemsById.delete(id);
      answeredRevisions.delete(id);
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
    isStarting.value = true;
    settleReading();
    displacedIds.clear();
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
      // Otherwise, nobody would learn of a change between this answer and the first message.
      if (!hasAsked) await $live.untilSubscribed(workspaceId);
      if (ownStart !== currentStart) return;
      const current = await askForStart(source.readGroupBy() ? GROUP_LIMIT : FIRST_LIMIT);
      if (ownStart !== currentStart) return;
      partFailures.clear();
      show(current);
      failure.value = undefined;
    } catch (refusal) {
      if (ownStart === currentStart) failure.value = refusal;
    } finally {
      if (ownStart === currentStart) isStarting.value = false;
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
    const current = await askForStart(chooseCheckLimit(parts));

    async function catchUp(part: StoredPart): Promise<StoredPart> {
      let reached = part;
      const wanted = lengths.get(part.value) ?? 0;
      while (reached.nextCursor && (reached.itemIds?.length ?? 0) < wanted) {
        const missing = wanted - (reached.itemIds?.length ?? 0);
        reached = await extend(reached, Math.min(NEXT_LIMIT, missing));
      }
      return reached;
    }
    const reached = await Promise.all(current.parts.map(catchUp));
    displacedIds.clear();
    return { total: current.total, parts: reached };
  }

  let waitingCheck: Promise<void> | undefined;

  /** A message about the change is on its way too, and one check is enough for both. */
  async function checkOwnChange(): Promise<void> {
    if (failure.value || !$live.isSubscribed(workspaceId)) return checkAgain();
    isAllChanged = true;
    reading.requestOwn();
  }

  async function checkNow(): Promise<void> {
    if (failure.value) return checkAgain();
    isAllChanged = true;
    reading.requestNow();
  }

  async function check(
    ownStart: number,
    read: (before: Stored) => Promise<Stored>,
  ): Promise<boolean> {
    const before = stored.value;
    if (ownStart !== currentStart || !before) return true;
    isOutdated = false;
    try {
      const current = await read(before);
      if (ownStart !== currentStart || !stored.value) return true;
      // A message can have taken a work item out meanwhile.
      const present = current.parts.map((part) => ({
        ...part,
        itemIds: part.itemIds?.filter((id) => itemsById.has(id)),
      }));
      const lost = await findLostHeld(present);
      if (ownStart !== currentStart || !stored.value) return true;
      const parts = lost ? present : keepPlace(heldPlace, stored.value.parts, present);
      show({ total: current.total, parts });
      isOutdated ||= !isSame(listItemIds(parts), listItemIds(present));
      if (lost) source.onHeldGone(lost);
      return true;
    } catch (refusal) {
      if (ownStart !== currentStart) return true;
      if (isRefusedQuery(refusal)) {
        showRefusal(refusal);
        return true;
      }
      isAllChanged = true;
      return false;
    }
  }

  /** Nothing of what was there may stay: it can be private now, and nobody would keep it up to date. */
  function showRefusal(refusal: unknown): void {
    settleReading();
    stored.value = undefined;
    itemsById.clear();
    answeredRevisions.clear();
    partFailures.clear();
    failure.value = refusal;
  }

  function readHeldId(): string | undefined {
    return heldPlace?.slice(heldPlace.lastIndexOf("/") + 1);
  }

  /**
   * The work item at the held place when the user lost access to it, so that nothing of it can stay. One that
   * is not in the answer can also just match no more, and keeps its place.
   */
  async function findLostHeld(present: readonly StoredPart[]): Promise<WorkItem | undefined> {
    uncountedId = undefined;
    const id = readHeldId();
    const held = id === undefined ? undefined : itemsById.get(id);
    if (!held || present.some(({ itemIds }) => itemIds?.includes(held.id))) return undefined;
    try {
      const params = { path: { workspaceId, itemId: held.id } };
      const itemPath = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}";
      noteRequests?.(1);
      adopt(await unwrap($api.GET(itemPath, { params })));
    } catch (refusal) {
      if (isRefusal(refusal, "NOT_FOUND")) return held;
    }
    uncountedId = held.id;
    return undefined;
  }

  async function checkAgain(): Promise<void> {
    if (failure.value) return start();
    const ownStart = currentStart;
    waitingCheck ??= enqueue(async () => {
      waitingCheck = undefined;
      settleReading();
      if (!(await check(ownStart, askAgain))) reading.retry();
    });
    return waitingCheck;
  }

  /** How many requests `askAgain()` sends for what is loaded now, if there is still as much of it. */
  function countFullCheck(): number {
    if (!stored.value) return 1;
    const { parts } = stored.value;
    const limit = chooseCheckLimit(parts);
    return parts.reduce((sum, { itemIds = [] }) => {
      const further = Math.max(0, itemIds.length - limit);
      return sum + Math.ceil(further / NEXT_LIMIT);
    }, 1);
  }

  /** The work items that messages and the user's own changes named, and of which the place is not known. */
  function listUnansweredIds(): Set<string> {
    return new Set([...changedIds, ...[...ownIds].filter((id) => !isAnswered(id))]);
  }

  function needsFullCheck(ids: ReadonlySet<string>): boolean {
    return isAllChanged || ids.size > CHANGED_LIMIT || countFullCheck() === 1;
  }

  /** At least how many requests `readChanges()` sends. Only the answers tell whether it takes more. */
  function countRequests(): number {
    return needsFullCheck(listUnansweredIds()) ? countFullCheck() : 1;
  }

  const reading = createLiveReading(readChanges, countRequests);

  /** Everything that messages said until now is part of the answer to the next request. */
  function settleReading(): void {
    reading.settle();
    changedIds = new Set();
    ownIds = new Set();
    isAllChanged = false;
  }

  /** Whether an answer about the query had the state that is shown, so that its place is known too. */
  function isAnswered(id: string): boolean {
    const known = itemsById.get(id);
    return (
      known !== undefined && answeredRevisions.get(id) === known.updatedAt && !displacedIds.has(id)
    );
  }

  async function readChanges(note: NoteRequests): Promise<boolean> {
    if (failure.value) {
      note(1);
      await start();
      return true;
    }
    const ownStart = currentStart;
    let hasSucceeded = true;
    await enqueue(async () => {
      if (ownStart !== currentStart) return;
      const ids = listUnansweredIds();
      if (!isAllChanged && ids.size === 0) return;
      const isFull = needsFullCheck(ids);
      settleReading();
      noteRequests = note;
      hasSucceeded = await check(ownStart, (before) =>
        isFull ? askAgain(before) : askForChanged(before, ids),
      );
      noteRequests = undefined;
    });
    return hasSucceeded;
  }

  /** `before` with the present state of the work items in `ids`, with as few requests as possible. */
  async function askForChanged(before: Stored, ids: ReadonlySet<string>): Promise<Stored> {
    const latest = [{ field: "updated_at", descending: true }];
    const answer = await ask({ sorts: latest, limit: CHANGED_LIMIT });
    answer.references?.forEach(rememberReference);
    const { moved, gone } = await placeChanged(ids, answer);
    const counts = source.readGroupBy() ? answer.groups : [{ value: "", count: answer.total }];
    const hasSameGroups = isSame(
      counts.map(({ value }) => value),
      before.parts.map(({ value }) => value),
    );
    if (!hasSameGroups) return askAgain(before);

    moved.forEach((id) => displacedIds.delete(id));
    const kept: Stored = {
      total: answer.total,
      parts: before.parts.map((part, index) => ({
        ...part,
        count: counts[index]?.count ?? part.count,
        itemIds: part.itemIds?.filter((id) => !gone.has(id)),
      })),
    };
    if (moved.size === 0) {
      remember(answer.items.filter(({ id }) => itemsById.has(id)));
      return kept;
    }
    const [only] = kept.parts;
    if (source.readGroupBy() || !only) return askAgain(before);
    return { total: kept.total, parts: [await findPlaces(only, moved)] };
  }

  /**
   * Tells which of the work items in `ids` match no more, and which can have another place or are new.
   * `latest` are the matching ones that changed last.
   */
  async function placeChanged(
    ids: ReadonlySet<string>,
    latest: QueryAnswer,
  ): Promise<{ moved: Set<string>; gone: Set<string> }> {
    const fields = listFieldsOfPlace(source.readQuery(), source.readGroupBy());
    const moved = new Set<string>();
    const absent = new Set<string>();
    for (const id of ids) {
      const known = itemsById.get(id);
      const now = latest.items.find((item) => item.id === id);
      const isKept = known && now && !displacedIds.has(id) && isPlaceKept(known, now, fields);
      if (now && !isKept) moved.add(id);
      if (!now) absent.add(id);
    }
    const gone = new Set([...absent].filter((id) => itemsById.has(id)));
    if (absent.size === 0 || !latest.nextCursor) return { moved, gone };

    // A few changes, such as that of a parent, give a work item no other revision, so it is not among the
    // latest although it matches. The counts of this answer are about these work items alone.
    const answer = await ask({ itemIds: [...absent], limit: CHANGED_LIMIT });
    for (const item of answer.items) {
      if (!absent.has(item.id)) continue;
      gone.delete(item.id);
      const known = itemsById.get(item.id);
      if (known && isPlaceKept(known, item, fields)) adopt(item);
      else moved.add(item.id);
    }
    return { moved, gone };
  }

  /** Reads `part` again from the start, until every work item in `moved` has its place or all is read. */
  async function findPlaces(part: StoredPart, moved: ReadonlySet<string>): Promise<StoredPart> {
    const others = part.itemIds?.filter((id) => !moved.has(id)) ?? [];
    let reached: StoredPart = { ...part, itemIds: [], nextCursor: undefined };
    do {
      reached = await extend(reached, NEXT_LIMIT);
      const found = new Set(reached.itemIds);
      const rest = others.filter((id) => !found.has(id));
      // The order of the rest is still the same.
      if ([...moved].every((id) => found.has(id)) && rest.length > 0) {
        return { ...part, itemIds: [...found, ...rest] };
      }
    } while (reached.nextCursor && (reached.itemIds?.length ?? 0) < (part.itemIds?.length ?? 0));
    return reached;
  }

  function takeOut(itemIds: readonly string[]): void {
    const loaded = itemIds.filter((id) => itemsById.has(id));
    if (!stored.value || loaded.length === 0) return;
    const { total, parts } = stored.value;
    const counted = loaded.filter((id) => id !== uncountedId);
    show({
      total: total - counted.length,
      parts: parts.map((part) => {
        const left = part.itemIds?.filter((id) => !loaded.includes(id));
        const lost = part.itemIds?.filter((id) => counted.includes(id)).length ?? 0;
        return { ...part, count: part.count - lost, itemIds: left };
      }),
    });
  }

  useLiveUpdates(workspaceId, (message) => {
    switch (message.type) {
      case "work_items": {
        removals += 1;
        for (const id of message.removed) {
          removedAt.set(id, removals);
          changedIds.add(id);
          forgetReference(id);
        }
        const heldId = readHeldId();
        const held = heldId && message.removed.includes(heldId) && itemsById.get(heldId);
        takeOut(message.removed);
        if (held) source.onHeldGone(held);
        for (const id of message.changed) changedIds.add(id);
        return reading.request();
      }
      case "refresh":
      case "subscribed":
        if (!hasAsked) return;
        isAllChanged = true;
        return reading.request();
      case "refused":
        // Nothing of it may appear again, whatever is still on its way.
        currentStart += 1;
        isStarting.value = false;
        settleReading();
        stored.value = undefined;
        return itemsById.clear();
      case "views":
    }
  });

  // The caller can make a new but equal query at any time.
  watch(
    () => JSON.stringify([source.readQuery(), source.readGroupBy()]),
    () => void start(),
    { immediate: true },
  );
  watch(source.readFields, (fields, before) => {
    if (fields.some((key) => !before.includes(key))) void checkAgain();
  });
  onScopeDispose(
    onTabReturn(() => {
      isAllChanged = true;
      reading.request();
    }),
  );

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
    isStarting: readonly(isStarting),
    retry: start,
    refusedFields,
    loadMore,
    replaceItem(item) {
      if (itemsById.has(item.id)) adopt(item);
      if (isAnswered(item.id)) return;
      ownIds.add(item.id);
      if (heldPlace !== undefined) isOutdated = true;
      else if ($live.isSubscribed(workspaceId)) reading.requestOwn();
      else void checkAgain();
    },
    forgetItem: (itemId) => takeOut([itemId]),
    checkAgain: checkOwnChange,
    checkNow,
    holdPlace(placeKey) {
      if (placeKey === heldPlace) return;
      heldPlace = placeKey;
      if (isOutdated) void checkNow();
    },
  };
}

/** An ended session says nothing about the query, and everything else waits for a better moment. */
function isRefusedQuery(failure: unknown): boolean {
  return isVerdict(failure) && failure.status !== 401;
}

function hasMore({ itemIds, nextCursor, count }: StoredPart): boolean {
  return itemIds ? nextCursor !== undefined : count > 0;
}

/** How many work items of each group one request can ask for, to load `parts` again with few requests. */
function chooseCheckLimit(parts: readonly StoredPart[]): number {
  const lengths = parts.map(({ itemIds = [] }) => itemIds.length);
  const longest = Math.min(NEXT_LIMIT, Math.max(...lengths, GROUP_LIMIT));
  return longest * parts.length <= MOST_CHECKED_AT_ONCE ? longest : GROUP_LIMIT;
}

function listItemIds(parts: readonly StoredPart[]): Record<string, readonly string[]> {
  return Object.fromEntries(parts.map(({ value, itemIds = [] }) => [value, itemIds]));
}

/** The API names a field that it refuses by its position among `fields`. */
export function listRefusedFields(refusal: unknown, fields: readonly string[]): string[] {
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

/** The answer without the work items that `isGone` names. */
function leaveOut(answer: QueryAnswer, isGone: (id: string) => boolean): QueryAnswer {
  const isLeft = ({ id }: { id: string }): boolean => !isGone(id);
  return {
    ...answer,
    items: answer.items.filter(isLeft),
    groups: answer.groups.map((group) => ({ ...group, items: group.items?.filter(isLeft) })),
    references: answer.references?.filter(isLeft),
  };
}

/** The fields that decide where a work item belongs. */
function listFieldsOfPlace({ sorts = [] }: WorkItemQuery, groupBy: string): string[] {
  const sorted = sorts.map(({ field }) => field);
  return groupBy ? [...sorted, groupBy] : sorted;
}

/**
 * What a work item has in a field that can decide about its place. A field that is not here can have changed, such
 * as `cycles`, because a work item does not name the closed ones.
 */
const PLACE_VALUES: Record<string, (item: WorkItem) => unknown> = {
  title: ({ title }) => title,
  status: ({ statusId }) => statusId,
  "status.effect": ({ status }) => status.effect,
  type: ({ typeId }) => typeId,
  priority: ({ priorityId }) => priorityId,
  estimate: ({ estimateId }) => estimateId,
  labels: ({ labelIds }) => labelIds,
  assignees: ({ assignees }) => assignees,
  primary_assignee: ({ assignees }) => assignees,
  start_date: ({ startDate }) => startDate,
  due_date: ({ dueDate }) => dueDate,
  project: ({ projectId }) => projectId,
  list: ({ listId }) => listId,
  parent: ({ parent }) => parent,
  created_by: ({ createdBy }) => createdBy,
  created_at: ({ createdAt }) => createdAt,
};

function isPlaceKept(before: WorkItem, now: WorkItem, fields: readonly string[]): boolean {
  return fields.every((field) => {
    const read = PLACE_VALUES[field];
    return read !== undefined && isSame(read(before), read(now));
  });
}
