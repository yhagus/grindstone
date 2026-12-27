interface TreeBranches {
  /** Whether the user sees what is in the project or folder `id`. */
  isExpanded(id: string): boolean;
  setExpanded(ids: readonly string[], isExpanded: boolean): void;
}

/**
 * Which branches of the tree are open, for the sidebar and the drawer alike. Only this knows where that is
 * kept: in memory, until the account remembers it.
 */
export function useTreeBranches(): TreeBranches {
  const expandedIds = useState<ReadonlySet<string>>("expanded-tree-branches", () => new Set());

  return {
    isExpanded: (id) => expandedIds.value.has(id),
    setExpanded(ids, isExpanded) {
      const changed = new Set(expandedIds.value);
      for (const id of ids) {
        if (isExpanded) changed.add(id);
        else changed.delete(id);
      }
      expandedIds.value = changed;
    },
  };
}
