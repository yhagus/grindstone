import { isPermitted } from "./workspaceTree";
import type { ReachedEntry, ReachedNode, TreeEntry, WorkspaceTree } from "./workspaceTree";

/** Whether the user can put `node` into another place, in its folder or elsewhere in its project. */
export function canMove(tree: WorkspaceTree, node: ReachedNode): boolean {
  const container = tree.find(node.containerId);
  const permission = `${node.kind}.update` as const;
  if (!container || !isPermitted(tree, node, permission)) return false;
  if (!isPermitted(tree, container, permission)) return false;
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
