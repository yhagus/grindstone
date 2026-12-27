import { treeMessages } from "~/messages/tree";

interface TreeMoves {
  /** Whether a move is on its way. The next one waits for its end, because it starts from the result. */
  isMoving: ComputedRef<boolean>;
  /** Moves `node` for a form, which shows the refusal that this throws. */
  moveTo(node: ReachedNode, container: ReachedEntry, beforeId?: string): Promise<void>;
  /**
   * Moves the folder or list `nodeId` and shows that at once. After a failure, the tree shows the saved
   * order again and `<TreeNotice>` explains why.
   */
  moveAtOnce(nodeId: string, place: TreePlace): Promise<void>;
  /** Moves it up (`-1`) or down (`1`) in its folder, in the same way. */
  moveByOne(nodeId: string, step: -1 | 1): Promise<void>;
}

/** Where the user was before a move, to find out what it cost them. */
interface Whereabouts {
  project?: TreeEntry;
  openEntryId?: string;
  path: string;
}

/**
 * Moves folders and lists. The dialog, the menu, the commands and dragging all come here, so they send the
 * same request and end the same way.
 */
export function useTreeMoves(): TreeMoves {
  const messages = useMessages(treeMessages);
  const route = useRoute();
  const workspace = useOpenWorkspace();
  const { tree, pendingMove, reload } = useWorkspaceTree();
  const { moveNode } = useTreeRequests(() => workspace.value?.id ?? "");
  const openEntry = useOpenTreeEntry();
  const { revealBranches } = useTreeBranches();
  const { nameEntry, nameDestination } = useTreeNames();
  const { announce, reportProblem } = useTreeNotice();
  const { openDialog, closeDialog } = useFrameDialogs();

  function readWhereabouts(node: ReachedNode): Whereabouts {
    return {
      project: tree.value?.find(node.projectId),
      openEntryId: openEntry.value?.id,
      path: route.path,
    };
  }

  /**
   * Says so when the user has lost the project since `before`, and leaves the open page if that is gone
   * with it. Returns whether that was the case.
   */
  async function handleLostProject(before: Whereabouts): Promise<boolean> {
    const { project, openEntryId, path } = before;
    if (!tree.value || !project) return false;
    const current = tree.value.find(project.id);
    const isLost = !current || (current.isPathOnly && !project.isPathOnly);
    if (!isLost) return false;

    // The dialog would cover the notice, and what it is about is gone.
    if (openDialog.value === "tree") closeDialog();
    reportProblem({ kind: "project-lost", name: nameEntry(project) });
    const openPage = openEntryId ? tree.value.find(openEntryId) : undefined;
    const isPageLost = openEntryId !== undefined && (!openPage || openPage.isPathOnly);
    if (isPageLost && route.path === path && workspace.value) {
      await navigateTo(`/${workspace.value.slug}/projects`);
    }
    return true;
  }

  function announcePlace({ id, name }: ReachedNode, container: ReachedEntry): void {
    if (!tree.value) return;
    const siblings = tree.value.childrenOf(container.id);
    const place = siblings.findIndex((sibling) => sibling.id === id) + 1;
    const destination = nameDestination(tree.value, container);
    const { done, placed } = messages.value.move;
    announce(
      place > 0 ? placed(name, place, siblings.length, destination) : done(name, destination),
    );
  }

  function revealContainer(container: ReachedEntry): void {
    const ancestors = tree.value?.ancestorsOf(container.id) ?? [];
    revealBranches([...ancestors, container].map(({ id }) => id));
  }

  async function moveAtOnce(nodeId: string, place: TreePlace): Promise<void> {
    const node = tree.value?.find(nodeId);
    const container = tree.value?.find(place.containerId);
    if (pendingMove.value || !node || !isReachedNode(node)) return;
    if (!container || container.isPathOnly) return;

    const before = readWhereabouts(node);
    pendingMove.value = { nodeId, ...place };
    revealContainer(container);
    try {
      await moveNode(node, container, place.beforeId);
      pendingMove.value = undefined;
      announcePlace(node, container);
    } catch (error) {
      pendingMove.value = undefined;
      if (await handleLostProject(before)) return;
      reportProblem({ kind: "not-moved", name: node.name, error });
      // The answer got lost, so the API may have moved it all the same.
      if (!isVerdict(error)) await reload();
    }
  }

  return {
    isMoving: computed(() => pendingMove.value !== undefined),
    async moveTo(node, container, beforeId) {
      const before = readWhereabouts(node);
      try {
        await moveNode(node, container, beforeId);
      } catch (failure) {
        await handleLostProject(before);
        throw failure;
      }
      revealContainer(container);
    },
    moveAtOnce,
    async moveByOne(nodeId, step) {
      const node = tree.value?.find(nodeId);
      if (!tree.value || !node || !isReachedNode(node)) return;
      const place = findNeighbourPlace(tree.value, node, step);
      if (place) await moveAtOnce(nodeId, place);
    },
  };
}
