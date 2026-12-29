import { treeMessages } from "~/messages/tree";

interface TreeMoves {
  /** Moves `node` for a form, which shows the refusal that this throws. */
  moveTo(node: ReachedNode, container: TreeEntry, beforeId?: string): Promise<void>;
  /**
   * Moves the folder, list or page `nodeId` and shows that at once. While another move is on its way, it waits
   * for the end of that, because it starts from the result. After a failure, the tree shows the saved order
   * again, those that waited are dropped, and `<TreeNotice>` explains all of that. When the user leaves the
   * workspace, those that still wait are dropped too, and they read about it when they come back.
   */
  moveAtOnce(nodeId: string, place: TreePlace): Promise<void>;
  /** Moves it up (`-1`) or down (`1`) in what holds it, in the same way. */
  moveByOne(nodeId: string, step: -1 | 1): Promise<void>;
}

/** Where the user was before a move, to find out what it cost them. */
interface Whereabouts {
  workspaceId?: string;
  project?: TreeEntry;
  openEntryId?: string;
  path: string;
}

/**
 * Moves folders, lists and pages. The dialog, the menu, the commands and dragging all come here, so they send the
 * same request and end the same way.
 */
export function useTreeMoves(): TreeMoves {
  const messages = useMessages(treeMessages);
  const route = useRoute();
  const workspace = useOpenWorkspace();
  const { tree, isOutdated, reload } = useWorkspaceTree();
  const { pendingMoves, isSendingMoves } = useTreeMemory();
  const { moveNode } = useTreeRequests(() => workspace.value?.id ?? "");
  const openEntry = useOpenTreeEntry();
  const { revealContainer } = useTreeBranches();
  const { nameEntry, nameDestination } = useTreeNames();
  const { announce, reportProblem } = useTreeNotice();
  const { openDialog, closeDialog } = useFrameDialogs();

  function readWhereabouts(node: ReachedNode): Whereabouts {
    return {
      workspaceId: tree.value?.workspaceId,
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
    const { workspaceId, project, openEntryId, path } = before;
    // In another workspace, there is nothing to compare.
    if (!tree.value || !project || tree.value.workspaceId !== workspaceId) return false;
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

  function announcePlace(node: ReachedNode, container: TreeEntry): void {
    if (!tree.value) return;
    const { id, name } = node;
    const siblings = tree.value
      .childrenOf(container.id)
      .filter((sibling) => sharesOrder(sibling, node));
    // An outdated tree still has the former order.
    const place = isOutdated.value ? 0 : siblings.findIndex((sibling) => sibling.id === id) + 1;
    const destination = nameDestination(tree.value, container);
    const { done, placed } = messages.value.move;
    announce(
      place > 0 ? placed(name, place, siblings.length, destination) : done(name, destination),
    );
  }

  async function moveAtOnce(nodeId: string, place: TreePlace): Promise<void> {
    if (!tree.value) return;
    const node = tree.value.find(nodeId);
    const container = tree.value.find(place.containerId);
    if (!node || !isReachedNode(node) || !container) return;

    revealContainer(tree.value, container);
    const { workspaceId } = tree.value;
    pendingMoves.value = [
      ...pendingMoves.value,
      { workspaceId, nodeId, name: node.name, ...place },
    ];
    await sendPendingMoves();
  }

  /** Sends the moves one after the other until none is left. Does nothing while that is going on already. */
  async function sendPendingMoves(): Promise<void> {
    if (isSendingMoves.value) return;
    isSendingMoves.value = true;
    try {
      let [move] = pendingMoves.value;
      while (move) {
        await sendMove(move);
        [move] = pendingMoves.value;
      }
    } finally {
      isSendingMoves.value = false;
    }
  }

  /** Sends `move`, the first of those that wait, and takes it from them in any case. */
  async function sendMove(move: TreeMove): Promise<void> {
    const { workspaceId, nodeId, name, containerId, beforeId } = move;
    if (tree.value?.workspaceId !== workspaceId) {
      const names = nameMoves(dropPendingMoves(workspaceId));
      reportProblem({ kind: "not-sent", names }, workspaceId);
      return;
    }

    const node = tree.value.find(nodeId);
    const container = tree.value.find(containerId);
    // The tree may have changed while this waited.
    if (!node || !isReachedNode(node) || !container) {
      const dropped = nameOthers(move, dropPendingMoves(workspaceId));
      reportProblem({ kind: "not-moved", name, dropped });
      return;
    }

    const before = readWhereabouts(node);
    try {
      await moveNode(node, container, beforeId);
      const isForgotten = !pendingMoves.value.includes(move);
      pendingMoves.value = pendingMoves.value.filter((other) => other !== move);
      if (!isForgotten && isOpen(workspaceId)) announcePlace(node, container);
    } catch (error) {
      // The session has ended or acts under another identity, which learns nothing of this.
      if (!pendingMoves.value.includes(move)) return;
      const dropped = nameOthers(move, dropPendingMoves(workspaceId));
      if (await handleLostProject(before)) return;
      reportProblem({ kind: "not-moved", name, error, dropped }, workspaceId);
      // The answer got lost, so the API may have moved it all the same.
      if (!isVerdict(error) && isOpen(workspaceId)) await reload();
    }
  }

  function isOpen(workspaceId: string): boolean {
    return workspace.value?.id === workspaceId;
  }

  /** Gives up every move in the workspace that has not ended, and returns them. */
  function dropPendingMoves(workspaceId: string): TreeMove[] {
    const dropped = pendingMoves.value.filter((move) => move.workspaceId === workspaceId);
    pendingMoves.value = pendingMoves.value.filter((move) => move.workspaceId !== workspaceId);
    return dropped;
  }

  return {
    async moveTo(node, container, beforeId) {
      const before = readWhereabouts(node);
      try {
        await moveNode(node, container, beforeId);
      } catch (failure) {
        await handleLostProject(before);
        throw failure;
      }
      if (tree.value) revealContainer(tree.value, container);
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

/** The names of what `moves` are about, each once. */
function nameMoves(moves: TreeMove[]): string[] {
  return [...new Set(moves.map(({ name }) => name))];
}

/** The names in `dropped` apart from what `failed` was about. */
function nameOthers(failed: TreeMove, dropped: TreeMove[]): string[] {
  return nameMoves(dropped.filter(({ nodeId }) => nodeId !== failed.nodeId));
}
