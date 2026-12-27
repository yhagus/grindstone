import { isPermitted, isReachedNode, listAncestors } from "./workspaceTree";
import type { ReachedEntry, ReachedNode, TreeEntry, WorkspaceTree } from "./workspaceTree";

/** A place in a project or folder: directly before `beforeId`, or else at the end. */
export interface TreePlace {
  containerId: string;
  beforeId?: string;
}

/** A place that a folder or list is on its way to. */
export interface TreeMove extends TreePlace {
  workspaceId: string;
  nodeId: string;
  /** What to call it when nothing in the tree says that any more. */
  name: string;
}

/** Whether the user may change the place of `node` at all. */
export function isMovable(tree: WorkspaceTree, node: ReachedNode): boolean {
  const container = tree.find(node.containerId);
  const permission = `${node.kind}.update` as const;
  if (!container || !isPermitted(tree, node, permission)) return false;
  return isPermitted(tree, container, permission);
}

/** Whether the user can put `node` into another place, in its folder or elsewhere in its project. */
export function canMove(tree: WorkspaceTree, node: ReachedNode): boolean {
  const container = tree.find(node.containerId);
  if (!container || !isMovable(tree, node)) return false;
  return tree.childrenOf(container.id).length > 1 || listDestinations(tree, node).length > 1;
}

/**
 * The project and the folders that can hold `node`, in the order of the tree: where it is now and
 * wherever the user may create such a thing, except in itself and below.
 */
export function listDestinations(tree: WorkspaceTree, node: ReachedNode): ReachedEntry[] {
  const destinations: ReachedEntry[] = [];

  function visit(container: TreeEntry): void {
    if (container.kind === "list" || container.id === node.id) return;
    const isAllowed =
      container.id === node.containerId || isPermitted(tree, container, `${node.kind}.create`);
    if (!container.isPathOnly && isAllowed) destinations.push(container);
    tree.childrenOf(container.id).forEach(visit);
  }

  const project = tree.find(node.projectId);
  if (project) visit(project);
  return destinations;
}

interface OpenPlaces {
  /** What `node` can go directly before. The API refuses a place before something hidden. */
  before: ReachedEntry[];
  /** Whether the last place is another one than it has now. */
  hasEnd: boolean;
}

/** The places in `containerId` that `node` does not have already. */
export function listOpenPlaces(
  tree: WorkspaceTree,
  node: ReachedNode,
  containerId: string,
): OpenPlaces {
  const siblings = tree.childrenOf(containerId);
  const index = siblings.findIndex(({ id }) => id === node.id);
  const isHere = index !== -1;
  const next = isHere ? siblings[index + 1] : undefined;
  return {
    before: siblings.filter(
      (sibling): sibling is ReachedEntry =>
        !sibling.isPathOnly && sibling !== next && sibling.id !== node.id,
    ),
    hasEnd: !isHere || next !== undefined,
  };
}

/** Whether `node` can go to `place`. The dialog, the menu and dragging offer the same places. */
export function isOpenPlace(tree: WorkspaceTree, node: ReachedNode, place: TreePlace): boolean {
  const { containerId, beforeId } = place;
  if (!listDestinations(tree, node).some(({ id }) => id === containerId)) return false;
  const { before, hasEnd } = listOpenPlaces(tree, node, containerId);
  return beforeId ? before.some(({ id }) => id === beforeId) : hasEnd;
}

/**
 * The next open place above (`-1`) or below (`1`) `node` in its folder. It skips a place directly before
 * something hidden, because the API refuses that.
 */
export function findNeighbourPlace(
  tree: WorkspaceTree,
  node: ReachedNode,
  step: -1 | 1,
): TreePlace | undefined {
  if (!isMovable(tree, node)) return undefined;
  const { containerId } = node;
  const siblings = tree.childrenOf(containerId);
  const index = siblings.findIndex(({ id }) => id === node.id);
  if (step === -1) {
    const previous = siblings.slice(0, index).findLast(({ isPathOnly }) => !isPathOnly);
    return previous && { containerId, beforeId: previous.id };
  }
  if (index === siblings.length - 1) return undefined;
  // Directly before the next one is where it is now.
  const following = siblings.slice(index + 2).find(({ isPathOnly }) => !isPathOnly);
  return { containerId, beforeId: following?.id };
}

/** Where a dragged folder or list goes in relation to the line of the tree under the pointer. */
export type DropSide = "before" | "into" | "after";

export interface DropTarget {
  side: DropSide;
  place: TreePlace;
}

/** The part of a folder's line at its top and at its bottom that means beside it, not into it. */
const FOLDER_EDGE = 0.25;

/**
 * Where `node` goes when it is dropped on the line of `target`. `height` is the pointer's place on that
 * line, from 0 at its top to 1 at its bottom. `undefined` when it cannot go there.
 */
export function findDropTarget(
  tree: WorkspaceTree,
  node: ReachedNode,
  target: TreeEntry,
  isExpanded: boolean,
  height: number,
): DropTarget | undefined {
  if (target.id === node.id) return undefined;

  const into: DropTarget = { side: "into", place: { containerId: target.id } };
  const { containerId } = target;
  const candidates: DropTarget[] = [];
  if (containerId) {
    const edge = target.kind === "folder" ? FOLDER_EDGE : 0.5;
    if (height < edge) {
      candidates.push({ side: "before", place: { containerId, beforeId: target.id } });
    } else if (height >= 1 - edge) {
      candidates.push({ side: "after", place: findPlaceAfter(tree, node, target, isExpanded) });
    }
  }
  if (target.kind !== "list") candidates.push(into);
  return candidates.find(({ place }) => isOpenPlace(tree, node, place));
}

/** The place that the lower edge of the line of `target` points to. */
function findPlaceAfter(
  tree: WorkspaceTree,
  node: ReachedNode,
  target: TreeEntry,
  isExpanded: boolean,
): TreePlace {
  const contents = tree.childrenOf(target.id).filter(({ id }) => id !== node.id);
  // The first thing in an open folder follows its line.
  if (isExpanded && contents[0]) return { containerId: target.id, beforeId: contents[0].id };

  const containerId = target.containerId ?? target.projectId;
  const siblings = tree.childrenOf(containerId).filter(({ id }) => id !== node.id);
  const index = siblings.findIndex(({ id }) => id === target.id);
  return { containerId, beforeId: siblings[index + 1]?.id };
}

/**
 * `tree` as it is once `move` is done, for the time until the API has answered. It only puts what is in
 * `tree` into another place, so nothing that is gone from it comes back.
 */
export function previewMove(tree: WorkspaceTree, move: TreeMove): WorkspaceTree {
  const { nodeId, containerId, beforeId } = move;
  const node = tree.find(nodeId);
  const isInItself =
    containerId === nodeId || tree.ancestorsOf(containerId).some(({ id }) => id === nodeId);
  if (!node || !isReachedNode(node) || !tree.find(containerId) || isInItself) return tree;

  const siblings = tree.childrenOf(containerId).filter(({ id }) => id !== nodeId);
  const index = beforeId ? siblings.findIndex(({ id }) => id === beforeId) : siblings.length;
  if (index === -1) return tree;

  const moved: ReachedNode = { ...node, containerId };
  const arranged = siblings.toSpliced(index, 0, moved);
  const find = (id: string) => (id === nodeId ? moved : tree.find(id));
  return {
    ...tree,
    find,
    childrenOf: (id) =>
      id === containerId ? arranged : tree.childrenOf(id).filter((child) => child.id !== nodeId),
    ancestorsOf: (id) => listAncestors(find, id),
  };
}
