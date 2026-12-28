/** How many work items one request can change. */
export const MOST_CHOSEN_ITEMS = 100;
/** How many work items are loaded at the same time. */
const REQUESTS_AT_ONCE = 10;

export interface WorkItemSelection {
  /** In the order of the choice, each as the user saw it last. */
  chosen: ComputedRef<readonly WorkItem[]>;
  isChosen(itemId: string): boolean;
  isFull: ComputedRef<boolean>;
  /** Adds `items`, as many as there is room for, or takes them out. */
  setChosen(items: readonly WorkItem[], isChosen: boolean): void;
  clear(): void;
  /** Takes over a newer state of a chosen work item. */
  update(item: WorkItem): void;
  /** Loads the chosen work items again, all or those with `itemIds`. One that is gone leaves the selection. */
  refresh(itemIds?: readonly string[]): Promise<void>;
  /** Takes out those that the user may no longer view. `isAnnounced` adds their keys to `goneKeys`. */
  drop(itemIds: readonly string[], isAnnounced: boolean): void;
  /** The keys of those that left the selection this way, until the user chooses again. */
  goneKeys: Readonly<Ref<readonly string[]>>;
}

/**
 * Several work items of a list that the user chose to change together. `shown` are those on the open page of
 * the list. The others stay chosen.
 */
export function useWorkItemSelection(
  workspaceId: string,
  shown: Readonly<Ref<readonly WorkItem[]>>,
): WorkItemSelection {
  const { $api } = useNuxtApp();
  const chosenById = shallowReactive(new Map<string, WorkItem>());
  const goneKeys = shallowRef<readonly string[]>([]);

  function update(item: WorkItem): void {
    const known = chosenById.get(item.id);
    // An answer that was on its way can be older than what is known.
    if (known && !isLaterState(known, item)) chosenById.set(item.id, item);
  }
  watch(shown, (items) => items.forEach(update));

  function drop(itemIds: readonly string[], isAnnounced: boolean): void {
    const keys = itemIds.flatMap((id) => chosenById.get(id)?.key ?? []);
    if (keys.length === 0) return;
    for (const id of itemIds) chosenById.delete(id);
    if (isAnnounced) goneKeys.value = [...goneKeys.value, ...keys];
  }

  async function refreshOne({ id }: WorkItem): Promise<void> {
    const params = { path: { workspaceId, itemId: id } };
    try {
      update(
        await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params })),
      );
    } catch (failure) {
      // Without a verdict, the next request of the user finds out.
      if (isRefusal(failure, "NOT_FOUND")) drop([id], true);
    }
  }

  return {
    chosen: computed(() => [...chosenById.values()]),
    isChosen: (itemId) => chosenById.has(itemId),
    isFull: computed(() => chosenById.size >= MOST_CHOSEN_ITEMS),
    setChosen(items, isChosen) {
      goneKeys.value = [];
      for (const item of items) {
        if (!isChosen) chosenById.delete(item.id);
        else if (chosenById.size < MOST_CHOSEN_ITEMS) chosenById.set(item.id, item);
      }
    },
    clear() {
      goneKeys.value = [];
      chosenById.clear();
    },
    update,
    async refresh(itemIds) {
      const items = [...chosenById.values()].filter(({ id }) => itemIds?.includes(id) ?? true);
      for (let start = 0; start < items.length; start += REQUESTS_AT_ONCE) {
        await Promise.all(items.slice(start, start + REQUESTS_AT_ONCE).map(refreshOne));
      }
    },
    drop,
    goneKeys,
  };
}
