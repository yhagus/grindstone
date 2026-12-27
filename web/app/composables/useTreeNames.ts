import { treeMessages } from "~/messages/tree";

interface TreeNames {
  /** The name of an entry, or only what it is when the user may not know its name. */
  nameEntry(entry: TreeEntry): string;
  /** The way to an entry and its name, such as "Atlas / Documentation". */
  namePlace(tree: WorkspaceTree, entry: TreeEntry): string;
  /**
   * Names where roles count, within a sentence. The API gives only the ID of such a place, because the
   * user may not know it.
   */
  nameScope(scope: { kind: "project" | "folder"; id: string }): string;
  /** Tells a possible place for a folder or list from others with the same name. */
  nameDestination(tree: WorkspaceTree, destination: TreeEntry): string;
}

/** Names what is in the tree, in the current language. */
export function useTreeNames(): TreeNames {
  const messages = useMessages(treeMessages);
  const { tree: openTree } = useWorkspaceTree();

  function nameEntry(entry: TreeEntry): string {
    return entry.isPathOnly ? messages.value.kinds[entry.kind] : entry.name;
  }

  function namePlace(tree: WorkspaceTree, entry: TreeEntry): string {
    return [...tree.ancestorsOf(entry.id), entry].map(nameEntry).join(" / ");
  }

  return {
    nameEntry,
    namePlace,
    nameScope({ kind, id }) {
      if (!openTree.value) return messages.value.unnamed[kind];
      const entry = openTree.value.find(id);
      if (!entry || entry.isPathOnly) return messages.value.closed[kind];
      return namePlace(openTree.value, entry);
    },
    nameDestination(tree, destination) {
      if (destination.kind === "project") return messages.value.move.root(nameEntry(destination));
      const [, ...folders] = tree.ancestorsOf(destination.id);
      return [...folders, destination].map(nameEntry).join(" / ");
    },
  };
}
