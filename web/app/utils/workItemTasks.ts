import type { WorkItem } from "./workItems";
import type { WorkspacePermission } from "./workspaceRoles";

/** What somebody can do with a whole work item and its sub-items. `trash` moves them to the Trash. */
export const WORK_ITEM_TASKS = ["archive", "unarchive", "trash"] as const;
export type WorkItemTask = (typeof WORK_ITEM_TASKS)[number];

/** The permission for each task, on the work item and on every sub-item that goes along. */
export const TASK_PERMISSIONS = {
  archive: "work_item.archive",
  unarchive: "work_item.archive",
  trash: "work_item.delete",
} as const satisfies Record<WorkItemTask, WorkspacePermission>;

/** A work item for which a task did not happen, and why. */
export interface TaskFailure {
  item: WorkItem;
  error: unknown;
}

/** What came of a task, as far as it happened. */
export interface TaskOutcome {
  task: WorkItemTask;
  done: readonly WorkItem[];
  /** Those that were not there any more when it was their turn. */
  gone: readonly WorkItem[];
}

/** Whether the task would change anything about the work item. */
export function isTaskOpen(task: WorkItemTask, { archivedAt }: WorkItem): boolean {
  switch (task) {
    case "archive":
      return archivedAt === undefined;
    case "unarchive":
      return archivedAt !== undefined;
    case "trash":
      return true;
  }
}

/**
 * The work items with each parent before its sub-items, as far as the parent is among them. A sub-item then
 * goes along with its parent, and returns together with it.
 */
export function orderParentsFirst(items: readonly WorkItem[]): WorkItem[] {
  const itemsById = new Map(items.map((item) => [item.id, item]));

  function countParents(item: WorkItem): number {
    let count = 0;
    let parent = itemsById.get(item.parent?.id ?? "");
    // Two answers of different age could name each other as the parent.
    while (parent && count < items.length) {
      count += 1;
      parent = itemsById.get(parent.parent?.id ?? "");
    }
    return count;
  }

  return items.toSorted((one, other) => countParents(one) - countParents(other));
}
