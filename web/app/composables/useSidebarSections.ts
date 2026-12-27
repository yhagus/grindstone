interface SidebarSections {
  /** The sections that the user kept, in their order. */
  shown: ComputedRef<NavigationSection[]>;
  /** Every section that the user can hide and order, hidden ones included, in their order. */
  arrangeable: ComputedRef<NavigationSection[]>;
  /** The pinned links that the user can open, in their order. */
  favorites: ComputedRef<NavigationLink[]>;
  isHidden(sectionId: string): boolean;
  toggleHidden(sectionId: string): void;
  toggleFavorite(destinationId: string): void;
  /** These put something in the place of its neighbour, which is `step` places further on. */
  moveSection(sectionId: string, step: -1 | 1): void;
  moveFavorite(destinationId: string, step: -1 | 1): void;
}

/**
 * The navigation of `identity` as the user arranged it. This changes only what the sidebar shows: hidden
 * screens stay open at their address, and a favorite gives access to nothing. `useNavigation()` has
 * everything that the user can open.
 */
export function useSidebarSections(identity: DashboardIdentity): SidebarSections {
  const { sections } = useNavigation(identity);
  const { sidebar, changeSidebar } = useSidebar(identity);

  /** Sections that the user never moved follow the others, in the order of the registry. */
  const arrangeable = computed(() => {
    const { sectionOrder } = sidebar.value;
    const titled = sections.value.filter(({ title }) => title);
    const moved = sectionOrder.flatMap((id) => titled.filter((section) => section.id === id));
    return [...moved, ...titled.filter(({ id }) => !sectionOrder.includes(id))];
  });
  const shown = computed(() => [
    ...sections.value.filter(({ title }) => !title),
    ...arrangeable.value.filter(({ id }) => !isHidden(id)),
  ]);

  const links = computed(() => sections.value.flatMap((section) => section.links));
  const favorites = computed(() =>
    sidebar.value.favorites.flatMap(({ id }) => links.value.filter((link) => link.id === id)),
  );

  function isHidden(sectionId: string): boolean {
    return sidebar.value.hiddenSections.includes(sectionId);
  }

  return {
    shown,
    arrangeable,
    favorites,
    isHidden,
    toggleHidden(sectionId) {
      changeSidebar({ hiddenSections: toggleItem(sidebar.value.hiddenSections, sectionId) });
    },
    toggleFavorite(destinationId) {
      const pinned = sidebar.value.favorites;
      const others = pinned.filter(({ id }) => id !== destinationId);
      const isPinned = others.length < pinned.length;
      changeSidebar({
        favorites: isPinned ? others : [...pinned, { type: "destination", id: destinationId }],
      });
    },
    moveSection(sectionId, step) {
      const visible = arrangeable.value.map(({ id }) => id);
      // Sections that the user cannot see at the moment keep their place.
      const { sectionOrder } = sidebar.value;
      const all = [...sectionOrder, ...visible.filter((id) => !sectionOrder.includes(id))];
      const neighbour = visible[visible.indexOf(sectionId) + step];
      if (neighbour) changeSidebar({ sectionOrder: swapItems(all, sectionId, neighbour) });
    },
    moveFavorite(destinationId, step) {
      const visible = favorites.value.map(({ id }) => id);
      const neighbour = visible[visible.indexOf(destinationId) + step];
      const pinned = sidebar.value.favorites;
      const favorite = pinned.find(({ id }) => id === destinationId);
      const other = pinned.find(({ id }) => id === neighbour);
      if (favorite && other) changeSidebar({ favorites: swapItems(pinned, favorite, other) });
    },
  };
}

/** Adds `item` to the end of `list`, or removes it. */
export function toggleItem(list: string[], item: string): string[] {
  return list.includes(item) ? list.filter((other) => other !== item) : [...list, item];
}

function swapItems<Item>(list: Item[], one: Item, other: Item): Item[] {
  return list.map((item) => {
    if (item === one) return other;
    return item === other ? one : item;
  });
}
