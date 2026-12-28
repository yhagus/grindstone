import type { components } from "../generated/api";
import { nameWorkItem } from "./workItems";
import { isPermitted, listBranch } from "./workspaceTree";
import type { ReachedEntry, WorkspaceTree } from "./workspaceTree";

/** Something that was deleted, with everything that went to the Trash together with it. */
export type TrashedItem = components["schemas"]["v1TrashItem"];

/** What the API takes, in days. */
export const TRASH_RETENTION = { least: 1, most: 3650 } as const;

const DAY_IN_MS = 24 * 60 * 60 * 1000;

/** What to call it: a work item has a key besides its title. */
export function nameTrashedItem({ key, name }: TrashedItem): string {
  return key === undefined ? name : nameWorkItem({ key, title: name });
}

/** When something that is deleted now would be gone for good. */
export function findPurgeDate(retentionDays: number): string {
  return new Date(Date.now() + retentionDays * DAY_IN_MS).toISOString();
}

/** Where in its project the user may restore a deleted folder or list to, in the order of the tree. */
export function listRestorePlaces(tree: WorkspaceTree, item: TrashedItem): ReachedEntry[] {
  const project = tree.find(item.projectId);
  // A work item returns to its own list and nowhere else.
  if (!project || item.kind === "project" || item.kind === "work_item") return [];
  const permission = `${item.kind}.create` as const;
  return listBranch(tree, project).filter(
    (entry): entry is ReachedEntry =>
      !entry.isPathOnly && entry.kind !== "list" && isPermitted(tree, entry, permission),
  );
}
