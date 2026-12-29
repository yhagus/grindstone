import type { components } from "../generated/api";
import type { CatalogContent } from "./catalogs";
import { findDifferences, keepFields, rebaseContent } from "./edits";
import { keepPrimaryAssignee, readSavedValues } from "./workItems";
import type { NewWorkItem } from "./workItems";

/** What new work items can start with, in one project or in the whole workspace. */
export type WorkItemTemplate = components["schemas"]["v1WorkItemTemplateView"];

/** What the form of a template edits. A field that is absent in `values` is not filled in. */
export type WorkItemTemplateContent = CatalogContent & {
  description: string;
  values: Partial<NewWorkItem>;
};

/** How many templates a workspace can have for itself, and each of its projects. */
export const MOST_WORK_ITEM_TEMPLATES = 100;

export function readTemplateContent(template: WorkItemTemplate): WorkItemTemplateContent {
  const { name, description, values } = template;
  return { name, description, values: readSavedValues(values) };
}

/**
 * `entered` for a form that starts with `offered`. The primary assignee of the one can be missing among the
 * assignees of the other, and the work item then starts without one.
 */
export function matchPrimaryAssignee(
  offered: Partial<NewWorkItem>,
  entered: Partial<NewWorkItem>,
): Partial<NewWorkItem> {
  const { assignees, primaryAssigneeId } = { ...offered, ...entered };
  if (!assignees || !primaryAssigneeId) return entered;
  const kept = keepPrimaryAssignee(assignees, primaryAssigneeId);
  return kept ? entered : { ...entered, primaryAssigneeId: kept };
}

/** Like `rebaseContent()`, for each value of the template by itself. */
export function rebaseTemplate(
  before: WorkItemTemplateContent,
  edited: WorkItemTemplateContent,
  stored: WorkItemTemplateContent,
): WorkItemTemplateContent {
  const values = rebaseSavedValues(before.values, edited.values, stored.values);
  return { ...rebaseContent(before, edited, stored), values };
}

/** Makes the changes that lead from `before` to `edited` in `stored`, also those that leave a field out. */
export function rebaseSavedValues(
  before: Partial<NewWorkItem>,
  edited: Partial<NewWorkItem>,
  stored: Partial<NewWorkItem>,
): Partial<NewWorkItem> {
  const merged: Partial<NewWorkItem> = { ...stored, ...findDifferences(before, edited) };
  const isRemoved = (field: string) => field in before && !(field in edited);
  return keepFields(merged, (field) => !isRemoved(field));
}
