import { DEFAULT_GROUPS } from "./savedViews";
import type { ViewLayout } from "./savedViews";
import type { StandardQueryFieldKey } from "./workItemQueryFields";
import { readWorkItemValues, toWorkItemFieldKey } from "./workItems";
import type { WorkItem } from "./workItems";

/**
 * The properties that a list of work items can show beside the key and the title, in the order in which the
 * interface offers them. Custom fields follow them. The API leaves the description out of a list.
 */
export const LISTED_PROPERTIES = [
  "status",
  "status.effect",
  "type",
  "priority",
  "assignees",
  "primary_assignee",
  "labels",
  "estimate",
  "cycles",
  "modules",
  "start_date",
  "due_date",
  "review_link",
  "project",
  "list",
  "parent",
  "created_by",
  "created_at",
  "updated_at",
] as const satisfies StandardQueryFieldKey[];
export type ListedProperty = (typeof LISTED_PROPERTIES)[number];

/**
 * Those that people change by themselves. A move, a link or a plan, such as a cycle, changes the others, or nobody
 * does.
 */
const EDITED_PROPERTIES: readonly string[] = [
  "type",
  "priority",
  "assignees",
  "primary_assignee",
  "labels",
  "estimate",
  "start_date",
  "due_date",
  "review_link",
] satisfies ListedProperty[];

/** What a row shows of a work item until somebody chooses. */
const ROW_PROPERTIES = [
  "status",
  "type",
  "priority",
  "assignees",
  "due_date",
  "list",
  "parent",
] as const satisfies ListedProperty[];

/** The same for a card. */
const CARD_PROPERTIES = [
  "status",
  "type",
  "list",
  "parent",
  "priority",
  "due_date",
  "assignees",
] as const satisfies ListedProperty[];

/** The properties that a layout shows until somebody chooses, without what the page or the column says already. */
export function listStandardProperties(
  layout: ViewLayout,
  groupBy: string,
  isOneList: boolean,
): readonly ListedProperty[] {
  const isBoard = layout === "board";
  const standard: readonly ListedProperty[] = isBoard ? CARD_PROPERTIES : ROW_PROPERTIES;
  return standard.filter((key) => {
    if (key === "list") return !isOneList;
    // A layout over time says both dates by itself.
    if (key === "due_date") return !["calendar", "gantt", "timeline"].includes(layout);
    return key !== "status" || !isBoard || (groupBy !== "" && groupBy !== DEFAULT_GROUPS.board);
  });
}

export function isListedProperty(key: string): key is ListedProperty {
  return LISTED_PROPERTIES.some((listed) => listed === key);
}

/**
 * Whether the user may view and change the property, as far as the work item says so. It can still be archived.
 */
export function isEditableProperty(item: WorkItem, key: string): boolean {
  if (key === "status") return item.transitions.length > 0;
  if (isListedProperty(key) && !EDITED_PROPERTIES.includes(key)) return false;
  const fields = listFields(readWorkItemValues(item));
  if (!fields.some((field) => toWorkItemFieldKey(field) === key)) return false;
  const editable: readonly string[] = item.editableFields;
  // One editor changes both.
  return editable.includes(key) || (key === "assignees" && editable.includes("primary_assignee"));
}
