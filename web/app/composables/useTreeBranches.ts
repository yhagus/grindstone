interface TreeBranches {
  /** Whether the user sees what is in the project or folder `id`. */
  isExpanded(id: string): boolean;
  /** Opens or closes a branch as the user chose. The account remembers that. */
  setExpanded(id: string, isExpanded: boolean): void;
  /** Opens branches until the user leaves the workspace, because they have to see what is in them. */
  revealBranches(ids: readonly string[]): void;
  /** Opens a project or folder in this way, together with everything around it. */
  revealContainer(tree: WorkspaceTree, container: TreeEntry): void;
}

/**
 * Which branches of the tree are open, for the sidebar and the drawer alike. Only this knows where that is
 * kept: what the user chose is in their account, for each workspace. What a page or a move revealed stays
 * in memory, so that opening a page sends nothing.
 */
export function useTreeBranches(): TreeBranches {
  const { sidebar, changeSidebar } = useSidebar("staff");
  const { revealedIds } = useTreeMemory();

  function revealBranches(ids: readonly string[]): void {
    if (ids.every((id) => revealedIds.value.has(id))) return;
    revealedIds.value = new Set([...revealedIds.value, ...ids]);
  }

  return {
    isExpanded: (id) => revealedIds.value.has(id) || sidebar.value.expandedBranches.includes(id),
    setExpanded(id, isExpanded) {
      const others = sidebar.value.expandedBranches.filter((other) => other !== id);
      if (isExpanded) {
        // Beyond the limit, the branches that were opened first give way. A branch that is not in the
        // tree now may be back later, so it counts like any other.
        const expandedBranches = [...others, id].slice(-MOST_EXPANDED_BRANCHES);
        changeSidebar({ expandedBranches });
        return;
      }
      revealedIds.value = new Set([...revealedIds.value].filter((other) => other !== id));
      changeSidebar({ expandedBranches: others });
    },
    revealBranches,
    revealContainer(tree, { id }) {
      revealBranches([...tree.ancestorsOf(id).map((ancestor) => ancestor.id), id]);
    },
  };
}

/**
 * Opens the way to the project, folder or list of the open page, when the page opens and when that moves.
 * The page of the workspace calls this once, for every page below it.
 */
export function revealOpenEntry(): void {
  const { tree } = useWorkspaceTree();
  const openEntry = useOpenTreeEntry();
  const { revealBranches } = useTreeBranches();

  const way = computed(() =>
    openEntry.value ? tree.value?.ancestorsOf(openEntry.value.id).map(({ id }) => id) : undefined,
  );
  watch(
    // Another answer with the same way does not open what the user has closed since.
    [() => openEntry.value?.id, () => way.value?.join(" ")],
    () => {
      if (way.value) revealBranches(way.value);
    },
    { immediate: true },
  );
}
