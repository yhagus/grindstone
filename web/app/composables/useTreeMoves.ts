import { treeMessages } from "~/messages/tree";

interface TreeMoves {
  /** Moves `node` for a form, which shows the refusal that this throws. */
  moveTo(node: ReachedNode, container: ReachedEntry, beforeId?: string): Promise<void>;
  /**
   * Moves the folder or list `nodeId` and shows that at once. While another move is on its way, it waits
   * for the end of that, because it starts from the result. After a failure, the tree shows the saved order
   * again, those that waited are dropped, and `<TreeNotice>` explains all of that.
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
  const { tree, pendingMoves, isOutdated, reload } = useWorkspaceTree();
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
    // An outdated tree still has the former order.
    const place = isOutdated.value ? 0 : siblings.findIndex((sibling) => sibling.id === id) + 1;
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
    if (!node || !isReachedNode(node) || !container || container.isPathOnly) return;

    revealContainer(container);
    const isSending = pendingMoves.value.length > 0;
    pendingMoves.value = [...pendingMoves.value, { nodeId, name: node.name, ...place }];
    if (!isSending) await sendPendingMoves();
  }

  /** Sends the moves one after the other, until none is left or one fails. */
  async function sendPendingMoves(): Promise<void> {
    let [move] = pendingMoves.value;
    while (move) {
      await sendMove(move);
      [move] = pendingMoves.value;
    }
  }

  async function sendMove({ nodeId, name, containerId, beforeId }: TreeMove): Promise<void> {
    const node = tree.value?.find(nodeId);
    const container = tree.value?.find(containerId);
    // The tree may have changed while this waited.
    if (!node || !isReachedNode(node) || !container || container.isPathOnly) {
      reportProblem({ kind: "not-moved", name, dropped: dropPendingMoves() });
      return;
    }

    const before = readWhereabouts(node);
    try {
      await moveNode(node, container, beforeId);
      pendingMoves.value = pendingMoves.value.slice(1);
      announcePlace(node, container);
    } catch (error) {
      const dropped = dropPendingMoves();
      if (await handleLostProject(before)) return;
      reportProblem({ kind: "not-moved", name, error, dropped });
      // The answer got lost, so the API may have moved it all the same.
      if (!isVerdict(error)) await reload();
    }
  }

  /** Gives up the move that failed and those after it. Returns the names of the latter. */
  function dropPendingMoves(): string[] {
    const [failed, ...waiting] = pendingMoves.value;
    pendingMoves.value = [];
    const others = waiting.filter(({ nodeId }) => nodeId !== failed?.nodeId);
    return [...new Set(others.map(({ name }) => name))];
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
