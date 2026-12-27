interface WorkItemBrowsing {
  /** The key in the address. It can be a former one, or one that nobody has. */
  openKey: ComputedRef<string | undefined>;
  selectedId: Readonly<Ref<string | undefined>>;
  select(itemId: string): void;
  navigation: ComputedRef<WorkItemNavigation>;
}

/**
 * Opens the work items of a list over the page that shows it, and moves through them. The address names the
 * open one as `?item=<key>`, so that a reload and a link show the same. `items` are those on the page of the
 * list. `focusItem` moves the focus to one of them, or to the list when it is not there.
 */
export function useWorkItemBrowsing(
  workspaceId: string,
  items: Readonly<Ref<readonly WorkItem[]>>,
  focusItem: (itemId: string | undefined) => void,
): WorkItemBrowsing {
  const route = useRoute();
  const router = useRouter();
  const hasRoom = useHasSidebar();
  const { display, changeDisplay } = useWorkItemDisplay(workspaceId);
  loadWorkItemDisplay(workspaceId);

  const selectedId = ref<string>();
  const selected = computed(() => items.value.find(({ id }) => id === selectedId.value));
  const openKey = computed(() => {
    const { item } = route.query;
    return typeof item === "string" && item !== "" ? item : undefined;
  });
  const presentation = computed<ShownPresentation | undefined>(() => {
    if (!openKey.value) return undefined;
    return hasRoom.value ? display.value.presentation : "screen";
  });

  watch(
    [openKey, items],
    () => {
      const key = openKey.value?.toUpperCase();
      const open = items.value.find((item) => item.key === key);
      if (open) selectedId.value = open.id;
    },
    { immediate: true },
  );

  function findNeighbour(step: -1 | 1): WorkItem | undefined {
    if (!selected.value) return openKey.value ? undefined : items.value[0];
    return items.value[items.value.indexOf(selected.value) + step];
  }

  function goTo(item: WorkItem | undefined): (() => void) | undefined {
    if (!item) return undefined;
    return () => {
      // Back leads to the list from here too, not through every work item that was open.
      if (openKey.value) return void router.replace(toOpenWorkItem(route.query, item.key));
      selectedId.value = item.id;
      focusItem(item.id);
    };
  }

  function close(): void {
    const list = router.resolve(toOpenWorkItem(route.query, undefined));
    // Otherwise, Back would open the work item again.
    const isOpenedFromList = toRecord(window.history.state).back === list.fullPath;
    if (isOpenedFromList) router.back();
    else void router.replace(list);
  }

  // Also when Back closed it.
  watch(openKey, async (key) => {
    if (key) return;
    await nextTick();
    focusItem(selectedId.value);
  });

  const navigation = computed((): WorkItemNavigation => {
    const { value: item } = selected;
    const isOpen = openKey.value !== undefined;
    return {
      selectedId: item?.id,
      presentation: presentation.value,
      next: goTo(findNeighbour(1)),
      previous: goTo(findNeighbour(-1)),
      open:
        item && !isOpen ? () => void router.push(toOpenWorkItem(route.query, item.key)) : undefined,
      close: isOpen ? close : undefined,
      present:
        isOpen && hasRoom.value ? (choice) => changeDisplay({ presentation: choice }) : undefined,
    };
  });
  announceWorkItemNavigation(() => navigation.value);

  return {
    openKey,
    selectedId: readonly(selectedId),
    select(itemId) {
      // The open work item stays the selected one while the focus is in the list beside it.
      if (!openKey.value) selectedId.value = itemId;
    },
    navigation,
  };
}
