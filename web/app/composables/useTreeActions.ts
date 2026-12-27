import { FolderInput, FolderPlus, ListPlus, Pencil } from "@lucide/vue";
import type { Component } from "vue";

import { treeMessages } from "~/messages/tree";

export interface TreeAction {
  id: string;
  label: string;
  icon: Component;
  run(): void;
}

/**
 * What the user can do with an entry of the tree, wherever that is offered. To add an action, put it into
 * the list here. It only decides what is offered: the API checks every request itself.
 */
export function useTreeActions(): { listActions(entry: TreeEntry): TreeAction[] } {
  const messages = useMessages(treeMessages);
  const { tree } = useWorkspaceTree();
  const { openTreeDialog } = useTreeDialog();

  return {
    listActions(entry) {
      const known = tree.value;
      if (!known || entry.isPathOnly) return [];

      const canHold = entry.kind !== "list";
      const { actions } = messages.value;
      const candidates: (Omit<TreeAction, "run"> & { id: TreeTask; isOffered: boolean })[] = [
        {
          id: "create-folder",
          label: actions.createFolder,
          icon: FolderPlus,
          isOffered: canHold && isPermitted(known, entry, "folder.create"),
        },
        {
          id: "create-list",
          label: actions.createList,
          icon: ListPlus,
          isOffered: canHold && isPermitted(known, entry, "list.create"),
        },
        {
          id: "rename",
          label: actions.rename,
          icon: Pencil,
          isOffered: isReachedNode(entry) && isPermitted(known, entry, `${entry.kind}.update`),
        },
        {
          id: "move",
          label: actions.move,
          icon: FolderInput,
          isOffered: isReachedNode(entry) && canMove(known, entry),
        },
      ];
      return candidates
        .filter(({ isOffered }) => isOffered)
        .map(({ id, label, icon }) => ({
          id,
          label,
          icon,
          run: () => openTreeDialog(id, entry.id),
        }));
    },
  };
}
