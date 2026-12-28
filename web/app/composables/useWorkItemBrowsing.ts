import type { WorkItemPlace } from "~/utils/workItemLayouts";

interface WorkItemBrowsing {
  /** The key in the address. It can be a former one, or one that nobody has. */
  openKey: ComputedRef<string | undefined>;
  /** The key of the place that the keyboard is at. */
  selectedKey: Readonly<Ref<string | undefined>>;
  select(placeKey: string): void;
  /** Goes to what is now where the selected work item was, after that is gone. */
  returnToPlace(): Promise<void>;
  navigation: ComputedRef<WorkItemNavigation>;
}

/** What the browsing needs from the layout that shows the work items. */
interface BrowsedLayout {
  hasMoreAfter(placeKey: string): boolean;
  loadMoreAfter(placeKey: string): Promise<void>;
  /** Brings the place in sight. */
  revealPlace(placeKey: string): Promise<void>;
  /** Moves the focus to the place, or to the list without one. */
  focusPlace(placeKey: string | undefined): Promise<void>;
}

/**
 * Opens the work items of a list over the page that shows it, and moves through them. The address names the
 * open one as `?item=<key>`, so that a reload and a link show the same. `places` has the loaded ones in the
 * order in which the keyboard goes through them.
 */
export function useWorkItemBrowsing(
  workspaceId: string,
  places: Readonly<Ref<readonly WorkItemPlace[]>>,
  layout: BrowsedLayout,
): WorkItemBrowsing {
  const route = useRoute();
  const router = useRouter();
  const hasRoom = useHasSidebar();
  const { display, changeDisplay } = useWorkItemDisplay(workspaceId);
  loadWorkItemDisplay(workspaceId);

  const selectedKey = ref<string>();
  /** Where the selected place is, or was before it was gone. */
  let selectedIndex = 0;
  const selected = computed(() => places.value.find(({ key }) => key === selectedKey.value));
  const openKey = computed(() => {
    const { item } = route.query;
    return typeof item === "string" && item !== "" ? item : undefined;
  });
  const presentation = computed<ShownPresentation | undefined>(() => {
    if (!openKey.value) return undefined;
    return hasRoom.value ? display.value.presentation : "screen";
  });

  /** Follows the open work item, and a selected one that belongs to another group now. */
  function findCurrentPlace(): WorkItemPlace | undefined {
    const key = openKey.value?.toUpperCase();
    if (key && selected.value?.item.key !== key) {
      return places.value.find(({ item }) => item.key === key);
    }
    const itemId = selectedKey.value?.split("/").at(-1);
    return selected.value ?? places.value.find(({ item }) => item.id === itemId);
  }

  watch(
    [openKey, places],
    () => {
      const current = findCurrentPlace();
      if (current) select(current.key);
    },
    { immediate: true },
  );

  function select(placeKey: string): void {
    selectedKey.value = placeKey;
    const index = places.value.findIndex(({ key }) => key === placeKey);
    if (index >= 0) selectedIndex = index;
  }

  function findNeighbour(step: -1 | 1): WorkItemPlace | undefined {
    if (selected.value) return places.value[places.value.indexOf(selected.value) + step];
    if (openKey.value) return undefined;
    // What was selected is gone, so the next one is in its place.
    const index = step === 1 ? selectedIndex : selectedIndex - 1;
    return places.value[selectedKey.value ? index : 0];
  }

  async function goTo({ key, item }: WorkItemPlace): Promise<void> {
    select(key);
    if (!openKey.value) return layout.focusPlace(key);
    // Back leads to the list from here too, not through every work item that was open.
    await router.replace(toOpenWorkItem(route.query, item.key));
    await layout.revealPlace(key);
  }

  function goBy(step: -1 | 1): (() => Promise<void>) | undefined {
    const neighbour = findNeighbour(step);
    const placeKey = selected.value?.key;
    if (step === 1 && placeKey && layout.hasMoreAfter(placeKey)) {
      return async () => {
        await layout.loadMoreAfter(placeKey);
        await nextTick();
        // Without an answer, the user stays where they are and can try again.
        if (layout.hasMoreAfter(placeKey)) return;
        const next = findNeighbour(step);
        if (next) await goTo(next);
      };
    }
    return neighbour && (() => goTo(neighbour));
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
    await returnToPlace();
  });

  async function returnToPlace(): Promise<void> {
    const place = selected.value ?? places.value[Math.min(selectedIndex, places.value.length - 1)];
    await layout.focusPlace(selectedKey.value && place?.key);
  }

  const navigation = computed((): WorkItemNavigation => {
    const item = selected.value?.item;
    const isOpen = openKey.value !== undefined;
    return {
      selectedId: item?.id,
      presentation: presentation.value,
      next: goBy(1),
      previous: goBy(-1),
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
    selectedKey: readonly(selectedKey),
    select(placeKey) {
      // The open work item stays the selected one while the focus is in the list beside it.
      if (!openKey.value) select(placeKey);
    },
    returnToPlace,
    navigation,
  };
}
