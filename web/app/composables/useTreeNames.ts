import { treeMessages } from "~/messages/tree";

interface TreeNames {
  /** The name of an entry, or only what it is when the user may not know its name. */
  nameEntry(entry: TreeEntry): string;
  /** Tells a possible place for a folder or list from others with the same name. */
  nameDestination(tree: WorkspaceTree, destination: TreeEntry): string;
}

/** Names what is in the tree, in the current language. */
export function useTreeNames(): TreeNames {
  const messages = useMessages(treeMessages);

  function nameEntry(entry: TreeEntry): string {
    return entry.isPathOnly ? messages.value.kinds[entry.kind] : entry.name;
  }

  return {
    nameEntry,
    nameDestination(tree, destination) {
      if (destination.kind === "project") return messages.value.move.root(nameEntry(destination));
      const [, ...folders] = tree.ancestorsOf(destination.id);
      return [...folders, destination].map(nameEntry).join(" / ");
    },
  };
}
