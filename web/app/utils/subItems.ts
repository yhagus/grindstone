import type { components } from "../generated/api";
import { ApiError } from "./api";
import type { WorkItem } from "./workItems";
import { isPermitted, isReachedNode, listBranch } from "./workspaceTree";
import type { ReachedNode, WorkspaceTree } from "./workspaceTree";

/** The direct sub-items of a work item. Of hidden ones, it has only the number. */
export type SubItemPage = components["schemas"]["v1ListSubItemsResponse"];

/** The sub-items that kept a work item from being completed, or that somebody has to accept first. */
export type UnfinishedSubItems = NonNullable<ApiError["details"][number]["unfinishedSubItems"]>;

function isFinished({ status }: WorkItem): boolean {
  return status.effect === "completed" || status.effect === "cancelled";
}

export function countSubItems({ total, hiddenCount }: SubItemPage): number {
  return total + hiddenCount;
}

/** Whether the user can see that nothing is unfinished. Nobody knows that of sub-items that they may not view. */
export function areAllFinished(page: SubItemPage | undefined): boolean {
  return page !== undefined && page.hiddenCount === 0 && page.finishedCount === page.total;
}

/** The unfinished sub-items that the refusal of a change of the status names, if it is about any. */
export function readUnfinishedSubItems(error: unknown): UnfinishedSubItems | undefined {
  if (!(error instanceof ApiError)) return undefined;
  return error.details.find((detail) => detail.unfinishedSubItems)?.unfinishedSubItems;
}

/** Whether a requirement of the transition asks for finished sub-items, and not only the workflow. */
export function isFinishRequired(error: unknown): boolean {
  if (!(error instanceof ApiError)) return false;
  return error.details.some(
    ({ requirement }) => requirement?.kind === "children_finished" && requirement.id !== undefined,
  );
}

/** Leaves out those that, as `page` shows, are finished by now or belong to another parent. */
export function keepUnfinished(
  { items, total, hiddenCount }: UnfinishedSubItems,
  page: SubItemPage | undefined,
): UnfinishedSubItems {
  if (!page) return { items, total, hiddenCount };
  const isWholeList = page.total <= page.items.length;
  const current = new Map(page.items.map((item) => [item.id, item]));
  const unfinished = items.filter(({ id }) => {
    const item = current.get(id);
    return item ? !isFinished(item) : !isWholeList;
  });
  // The API names only the first ones.
  return { items: unfinished, total: total - items.length + unfinished.length, hiddenCount };
}

/** The lists of the project in which the user may create work items, in the order of the tree. */
export function listCreatableLists(tree: WorkspaceTree, projectId: string): ReachedNode[] {
  const project = tree.find(projectId);
  if (!project) return [];
  return listBranch(tree, project)
    .filter(isReachedNode)
    .filter((node) => node.kind === "list" && isPermitted(tree, node, "work_item.create"));
}
