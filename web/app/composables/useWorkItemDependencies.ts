import type { DrawnLink } from "~/utils/savedViews";
import type { Dependency, WorkItemLink } from "~/utils/workItemDependencies";

interface WorkItemDependencies {
  dependencies: ComputedRef<readonly Dependency[]>;
  /** Those of one work item, at either end. */
  findDependenciesOf(itemId: string): readonly Dependency[];
  /** Why they are not loaded. Those from before stay. */
  failure: ComputedRef<unknown>;
  retry(): Promise<void>;
}

/** The most work items that one request takes, for links and for the work items themselves. */
const MOST_LINKED = 500;
const MOST_NAMED = 100;

/**
 * The relationships of the loaded work items that say an order, as far as the user may view the work items at
 * both ends. Those that are not loaded by the layout are asked for by ID. There is no trace of any other. It
 * follows the live connection.
 */
export function useWorkItemDependencies(
  workspaceId: string,
  source: {
    readItems: () => readonly WorkItem[];
    /** While more work items are on their way, nothing is asked. */
    readIsLoading: () => boolean;
    /** `undefined` for the kinds that suit every workspace. */
    readDrawn: () => readonly DrawnLink[] | undefined;
  },
): WorkItemDependencies {
  const { $api } = useNuxtApp();
  const queryWorkItems = useWorkItemQuery(workspaceId);
  const {
    entries: kinds,
    failure: kindsFailure,
    reload: reloadKinds,
  } = useRelationshipKinds(workspaceId);
  useLiveReload(workspaceId, reloadKinds);

  const links = shallowRef<readonly WorkItemLink[]>([]);
  /** The work items at the other ends that the layout does not load. */
  const others = shallowRef<ReadonlyMap<string, WorkItem>>(new Map());
  const failure = shallowRef<unknown>();
  /** Counts the reads, so that no answer to an earlier one arrives in a later one. */
  let currentRead = 0;

  const drawn = computed(() => source.readDrawn() ?? listStandardLinks(kinds.value ?? []));
  const itemsById = computed(() => new Map(source.readItems().map((item) => [item.id, item])));
  const dependencies = computed(() =>
    listDependencies(links.value, {
      drawn: drawn.value,
      kinds: kinds.value ?? [],
      findItem: (id) => itemsById.value.get(id) ?? others.value.get(id),
    }),
  );
  const byItem = computed(() => {
    const found = new Map<string, Dependency[]>();
    for (const dependency of dependencies.value) {
      for (const { id } of [dependency.first, dependency.second]) {
        found.set(id, [...(found.get(id) ?? []), dependency]);
      }
    }
    return found;
  });

  async function askForLinks(itemIds: readonly string[]): Promise<WorkItemLink[]> {
    const params = { path: { workspaceId } };
    const answers = await Promise.all(
      splitInto(itemIds, MOST_LINKED).map((ids) =>
        unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-item-link-query", {
            params,
            body: { itemIds: ids },
          }),
        ),
      ),
    );
    // One between two of the parts is in both answers.
    return [...new Map(answers.flat().map((link) => [link.id, link])).values()];
  }

  async function askForItems(
    itemIds: readonly string[],
    archived: boolean,
  ): Promise<Map<string, WorkItem>> {
    const answers = await Promise.all(
      splitInto(itemIds, MOST_NAMED).map((ids) =>
        queryWorkItems({ itemIds: ids, limit: MOST_NAMED, archived }),
      ),
    );
    return new Map(answers.flatMap(({ items }) => items.map((item) => [item.id, item])));
  }

  /** An archived work item is still at the other end of its links. */
  async function findOthers(itemIds: readonly string[]): Promise<Map<string, WorkItem>> {
    const active = await askForItems(itemIds, false);
    const archived = await askForItems(
      itemIds.filter((id) => !active.has(id)),
      true,
    );
    return new Map([...active, ...archived]);
  }

  async function read(): Promise<boolean> {
    const ownRead = ++currentRead;
    const itemIds = [...itemsById.value.keys()];
    try {
      const found = drawn.value.length > 0 ? await askForLinks(itemIds) : [];
      if (ownRead !== currentRead) return true;
      const drawnKinds = new Set(drawn.value.map(({ kindId }) => kindId));
      const missing = found
        .filter(({ kindId }) => drawnKinds.has(kindId))
        .flatMap(({ fromId, toId }) => [fromId, toId])
        .filter((id) => !itemsById.value.has(id));
      const named = await findOthers([...new Set(missing)]);
      if (ownRead !== currentRead) return true;
      links.value = found;
      others.value = named;
      failure.value = undefined;
      return true;
    } catch (refusal) {
      if (ownRead !== currentRead) return true;
      failure.value = refusal;
      return false;
    }
  }

  const reading = createLiveReading(read, () => 2);
  useLiveUpdates(workspaceId, (message) => {
    switch (message.type) {
      case "work_items": {
        const ends = links.value.flatMap(({ fromId, toId }) => [fromId, toId]);
        const known = new Set([...itemsById.value.keys(), ...ends]);
        if (message.removed.length > 0) {
          // An answer that is on its way can still have them.
          currentRead += 1;
          const removed = new Set(message.removed);
          others.value = new Map([...others.value].filter(([id]) => !removed.has(id)));
          return reading.request();
        }
        if (message.changed.some((id) => known.has(id))) reading.request();
        return;
      }
      case "refresh":
      case "subscribed":
        return reading.request();
      case "refused":
        currentRead += 1;
        links.value = [];
        others.value = new Map();
    }
  });

  watch(
    () => ({
      isLoading: source.readIsLoading(),
      asked: [...itemsById.value.keys()].toSorted().join(),
      drawn: drawn.value.map(({ kindId }) => kindId).join(),
    }),
    ({ isLoading, asked, drawn: kindIds }, before) => {
      const isSameQuestion = asked === before?.asked && kindIds === before.drawn;
      if (isLoading || (isSameQuestion && !before.isLoading)) return;
      reading.settle();
      void read();
    },
    { immediate: true },
  );

  return {
    dependencies,
    findDependenciesOf: (itemId) => byItem.value.get(itemId) ?? [],
    failure: computed(() => kindsFailure.value ?? failure.value),
    async retry() {
      if (kindsFailure.value) await reloadKinds();
      await read();
    },
  };
}

function splitInto<Value>(values: readonly Value[], size: number): Value[][] {
  const count = Math.ceil(values.length / size);
  return Array.from({ length: count }, (_, index) =>
    values.slice(index * size, (index + 1) * size),
  );
}
