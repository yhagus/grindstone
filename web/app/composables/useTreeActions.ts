import {
  Archive,
  ArchiveRestore,
  ArrowDown,
  ArrowUp,
  Download,
  FilePlus,
  FolderInput,
  FolderPlus,
  Globe,
  History,
  ListPlus,
  LayoutTemplate,
  Lock,
  LockOpen,
  Pencil,
  Shapes,
  Star,
  StarOff,
  Trash2,
  UserPlus,
  Workflow,
} from "@lucide/vue";
import type { Component } from "vue";

import { navigationMessages } from "~/messages/navigation";
import { pageExportMessages } from "~/messages/pageExport";
import { pageTemplateMessages } from "~/messages/pageTemplates";
import { pageVersionMessages } from "~/messages/pageVersions";
import { publicationMessages } from "~/messages/publications";
import { treeMessages } from "~/messages/tree";

export interface TreeAction {
  id: string;
  label: string;
  icon: Component;
  /** A line separates the groups in a menu. */
  group: "create" | "edit" | "place" | "access" | "personal" | "lifecycle";
  /** Has a button of its own on the page of the entry. The menu there holds the others. */
  isFrequent?: boolean;
  opensDialog?: boolean;
  run(): unknown;
}

interface TreeActionOptions {
  /** Edits the name of an entry where it stands. Without it, a dialog opens for that. */
  startRename?: (entryId: string) => void;
}

/**
 * What the user can do with an entry of the tree: the menu in the tree, the buttons on its page and the
 * commands all show this list. To add an action, put it in here. This only decides what is offered: the
 * API checks every request itself.
 */
export function useTreeActions({ startRename }: TreeActionOptions = {}): {
  listActions(entry: TreeEntry): TreeAction[];
} {
  const messages = useMessages(treeMessages);
  const navigation = useMessages(navigationMessages);
  const templates = useMessages(pageTemplateMessages);
  const versions = useMessages(pageVersionMessages);
  const workspace = useOpenWorkspace();
  const exportTexts = useMessages(pageExportMessages);
  const publications = useMessages(publicationMessages);
  const listTemplatePlaces = usePageTemplatePlaces();
  const { tree } = useWorkspaceTree();
  const { openTreeDialog } = useTreeDialog();
  const { moveByOne } = useTreeMoves();
  const { isPinned, toggleFavorite } = useSidebarSections("staff");

  return {
    listActions(entry) {
      const known = tree.value;
      if (!known || entry.isPathOnly) return [];

      const { actions } = messages.value;
      const { favorites } = navigation.value;
      const { id: entryId, kind } = entry;
      const node = isReachedNode(entry) ? entry : undefined;
      const canChange = canEdit(known, entry);
      const canRestrict = kind === "folder" && isPermitted(known, entry, "membership.assign_roles");
      const pinned = isPinned(entryId);

      const candidates: (TreeAction & { isOffered: boolean })[] = [
        {
          id: "create-folder",
          label: actions.createFolder,
          icon: FolderPlus,
          group: "create",
          isFrequent: true,
          opensDialog: true,
          isOffered: canAdd(known, entry, "folder"),
          run: () => openTreeDialog("create-folder", entryId),
        },
        {
          id: "create-list",
          label: actions.createList,
          icon: ListPlus,
          group: "create",
          isFrequent: true,
          opensDialog: true,
          isOffered: canAdd(known, entry, "list"),
          run: () => openTreeDialog("create-list", entryId),
        },
        {
          id: "create-page",
          label: kind === "page" ? actions.createSubpage : actions.createPage,
          icon: FilePlus,
          group: "create",
          isFrequent: true,
          opensDialog: true,
          isOffered: canAdd(known, entry, "page"),
          run: () => openTreeDialog("create-page", entryId),
        },
        {
          id: "rename",
          label: actions.rename,
          icon: Pencil,
          group: "edit",
          isFrequent: true,
          opensDialog: !startRename,
          isOffered: canChange,
          run: () => (startRename ? startRename(entryId) : openTreeDialog("rename", entryId)),
        },
        {
          id: "change-icon",
          label: actions.changeIcon,
          icon: Shapes,
          group: "edit",
          opensDialog: true,
          isOffered: canChange,
          run: () => openTreeDialog("change-icon", entryId),
        },
        {
          id: "choose-workflow",
          label: actions.chooseWorkflow,
          icon: Workflow,
          group: "edit",
          opensDialog: true,
          isOffered: kind === "list" && canChange,
          run: () => openTreeDialog("choose-workflow", entryId),
        },
        {
          id: "versions",
          label: versions.value.title,
          icon: History,
          group: "edit",
          isFrequent: true,
          isOffered: kind === "page" && workspace.value !== undefined,
          run: () => workspace.value && navigateTo(toVersionsPath(workspace.value.slug, entryId)),
        },
        {
          id: "save-template",
          label: templates.value.save.action,
          icon: LayoutTemplate,
          group: "edit",
          opensDialog: true,
          isOffered: kind === "page" && listTemplatePlaces(entry).length > 0,
          run: () => openTreeDialog("save-template", entryId),
        },
        {
          id: "move",
          label: actions.move,
          icon: FolderInput,
          group: "place",
          isFrequent: true,
          opensDialog: true,
          isOffered: node !== undefined && canMove(known, node),
          run: () => openTreeDialog("move", entryId),
        },
        {
          id: "move-up",
          label: actions.moveUp,
          icon: ArrowUp,
          group: "place",
          isOffered: node !== undefined && findNeighbourPlace(known, node, -1) !== undefined,
          run: () => moveByOne(entryId, -1),
        },
        {
          id: "move-down",
          label: actions.moveDown,
          icon: ArrowDown,
          group: "place",
          isOffered: node !== undefined && findNeighbourPlace(known, node, 1) !== undefined,
          run: () => moveByOne(entryId, 1),
        },
        {
          id: "share",
          label: actions.share,
          icon: UserPlus,
          group: "access",
          isFrequent: true,
          opensDialog: true,
          isOffered: canSharePage(known, entry) || (kind === "folder" && canAssignIn(entry)),
          run: () => openTreeDialog("share", entryId),
        },
        {
          id: "publish",
          label: publications.value.action,
          icon: Globe,
          group: "access",
          opensDialog: true,
          // Everybody who can open a page can see who else reads it, and why they cannot change that.
          isOffered: kind === "page",
          run: () => openTreeDialog("publish", entryId),
        },
        {
          id: "restrict",
          label: actions.restrict,
          icon: Lock,
          group: "access",
          opensDialog: true,
          isOffered: canRestrict && !entry.isRestricted,
          run: () => openTreeDialog("restrict", entryId),
        },
        {
          id: "unrestrict",
          label: actions.unrestrict,
          icon: LockOpen,
          group: "access",
          opensDialog: true,
          isOffered: canRestrict && entry.isRestricted,
          run: () => openTreeDialog("unrestrict", entryId),
        },
        {
          id: "favorite",
          label: pinned ? favorites.unpin : favorites.pin,
          icon: pinned ? StarOff : Star,
          group: "personal",
          isOffered: true,
          run: () => toggleFavorite(entryId),
        },
        {
          id: "export",
          label: exportTexts.value.action,
          icon: Download,
          group: "personal",
          opensDialog: true,
          isOffered: kind === "page",
          run: () => openTreeDialog("export", entryId),
        },
        {
          id: "archive",
          label: actions.archive,
          icon: Archive,
          group: "lifecycle",
          opensDialog: true,
          isOffered: kind === "project" && canChange,
          run: () => openTreeDialog("archive", entryId),
        },
        {
          id: "unarchive",
          label: actions.unarchive,
          icon: ArchiveRestore,
          group: "lifecycle",
          opensDialog: true,
          isOffered:
            entry.kind === "project" &&
            entry.archivedAt !== undefined &&
            entry.permissions.includes("project.update"),
          run: () => openTreeDialog("unarchive", entryId),
        },
        {
          id: "trash",
          label: actions.trash,
          icon: Trash2,
          group: "lifecycle",
          opensDialog: true,
          isOffered: canTrash(entry),
          run: () => openTreeDialog("trash", entryId),
        },
      ];
      return candidates.filter(({ isOffered }) => isOffered);
    },
  };
}
