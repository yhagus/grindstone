interface TreeTrash {
  /**
   * Moves `entry` to the Trash with everything in it. When the open page goes with it, this returns the
   * address of what is nearest above it and still there.
   */
  moveToTrash(entry: ReachedEntry): Promise<string | undefined>;
}

/** Moves projects, folders and lists of the open workspace to the Trash. */
export function useTreeTrash(): TreeTrash {
  const route = useRoute();
  const workspace = useOpenWorkspace();
  const { tree } = useWorkspaceTree();
  const openEntry = useOpenTreeEntry();
  const { trashEntry } = useTreeRequests(() => workspace.value?.id ?? "");

  function listWayTo(entry: TreeEntry): TreeEntry[] {
    return [...(tree.value?.ancestorsOf(entry.id) ?? []), entry];
  }

  function findNearestPath(slug: string, formerAncestors: TreeEntry[]): string {
    for (const { id } of formerAncestors.toReversed()) {
      const ancestor = tree.value?.find(id);
      const path = ancestor && findEntryPath(slug, ancestor);
      if (path) return path;
    }
    return `/${slug}/projects`;
  }

  return {
    async moveToTrash(entry) {
      const { path } = route;
      const ancestors = tree.value?.ancestorsOf(entry.id) ?? [];
      const wayToPage = openEntry.value ? listWayTo(openEntry.value) : [];
      const isPageInside = wayToPage.some(({ id }) => id === entry.id);

      await trashEntry(entry);

      // The user may have gone elsewhere while the request was on its way.
      if (!isPageInside || route.path !== path || !workspace.value) return undefined;
      return findNearestPath(workspace.value.slug, ancestors);
    },
  };
}
