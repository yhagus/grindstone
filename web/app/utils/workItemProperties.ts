import { DEFAULT_BOARD_GROUP } from "./savedViews";
import type { ViewLayout } from "./savedViews";
import type { StandardQueryFieldKey } from "./workItemQueryFields";

/**
 * The properties that a list of work items can show beside the key and the title, in the order in which the
 * interface offers them. The API leaves the description and the custom fields out of a list.
 */
export const LISTED_PROPERTIES = [
  "status",
  "status.effect",
  "type",
  "priority",
  "assignees",
  "primary_assignee",
  "labels",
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
    return key !== "status" || !isBoard || (groupBy !== "" && groupBy !== DEFAULT_BOARD_GROUP);
  });
}

export function isListedProperty(key: string): key is ListedProperty {
  return LISTED_PROPERTIES.some((listed) => listed === key);
}
