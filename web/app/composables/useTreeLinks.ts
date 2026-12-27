interface TreeLinks {
  /** Every project, folder and list that the user can open, in the order of the tree. */
  links: ComputedRef<NavigationLink[]>;
  /** The link to one of them, also in an archived project. `undefined` when it is out of reach. */
  findLink(id: string): NavigationLink | undefined;
}

/** Links to what is in the tree, for the search, the favorites and the commands. Each says where it is. */
export function useTreeLinks(): TreeLinks {
  const workspace = useOpenWorkspace();
  const { tree } = useWorkspaceTree();
  const openEntry = useOpenTreeEntry();
  const { nameEntry } = useTreeNames();

  function toLink(known: WorkspaceTree, entry: TreeEntry): NavigationLink | undefined {
    const path = workspace.value && findEntryPath(workspace.value.slug, entry);
    if (!path) return undefined;
    const way = known.ancestorsOf(entry.id).map(nameEntry).join(" / ");
    return {
      id: entry.id,
      path,
      label: nameEntry(entry),
      icon: findEntryIcon(entry),
      detail: way || undefined,
    };
  }

  return {
    links: computed(() => {
      const known = tree.value;
      if (!known) return [];
      return known.projects
        .filter((project) => isShownProject(project, openEntry.value?.projectId))
        .flatMap((project) => listBranch(known, project))
        .flatMap((entry) => toLink(known, entry) ?? []);
    }),
    findLink(id) {
      const entry = tree.value?.find(id);
      return tree.value && entry && toLink(tree.value, entry);
    },
  };
}

/** `entry` and everything below it. */
function listBranch(tree: WorkspaceTree, entry: TreeEntry): TreeEntry[] {
  return [entry, ...tree.childrenOf(entry.id).flatMap((child) => listBranch(tree, child))];
}
