import { canAdd, listEntries } from "./workspaceTree";
import type { TreeEntry, WorkspaceTree } from "./workspaceTree";

/** The projects, folders and pages in which the user may create a page, in the order of the tree. */
export function listPagePlaces(tree: WorkspaceTree): TreeEntry[] {
  return listEntries(tree).filter((entry) => canAdd(tree, entry, "page"));
}

/**
 * Where a new page goes unless the user says something else: in the open entry, or in the nearest one above
 * that takes it, or else in the first place of the workspace. `undefined` when there is none.
 */
export function findPagePlaceToOffer(
  tree: WorkspaceTree,
  openEntry: TreeEntry | undefined,
): TreeEntry | undefined {
  const way = openEntry ? [...tree.ancestorsOf(openEntry.id), openEntry] : [];
  return way.findLast((entry) => canAdd(tree, entry, "page")) ?? listPagePlaces(tree)[0];
}
