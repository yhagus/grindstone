import type { WorkItemGroup } from "~/composables/useWorkItemGroups";

import { toPlaceKey } from "./workItemLayouts";
import type { QueryField } from "./workItemQueryFields";
import type { WorkItem } from "./workItems";

/** The two columns that stay in sight, beside one for each property. No custom field has these keys. */
export const CHOICE_COLUMN = "#choice";
export const TITLE_COLUMN = "title";

/** The key of the row with the names of the columns. */
export const HEADER_ROW = "#header";

/** In pixels, like every size of the grid. */
export const HEADING_HEIGHT = 40;

/** A line of the grid below the names of the columns. The rest of a group loads at its `end`. */
export type GridEntry = { key: string; group: WorkItemGroup } & (
  | { kind: "heading"; rowNumber: number }
  | { kind: "row"; rowNumber: number; item: WorkItem }
  | { kind: "end" }
);

/** A property at its place among the columns that scroll. */
export interface GridColumn {
  property: string;
  /** From 1, the columns that stay in sight included. */
  columnNumber: number;
  /** In pixels, from the first column that scrolls. */
  left: number;
  width: number;
}

/**
 * The lines of the groups, one below the other. The numbers of the rows count those that are not loaded yet
 * too. The names of the columns are row 1.
 */
export function listGridEntries(
  groups: readonly WorkItemGroup[],
  isGrouped: boolean,
  closedGroups: ReadonlySet<string>,
): GridEntry[] {
  let lastNumber = 1;
  return groups.flatMap((group): GridEntry[] => {
    const { value, items = [], count, hasMore } = group;
    const start = `${value}/`;
    const heading: GridEntry[] = isGrouped
      ? [{ key: `heading:${start}`, kind: "heading", group, rowNumber: ++lastNumber }]
      : [];
    if (closedGroups.has(value)) return heading;
    const firstNumber = lastNumber + 1;
    lastNumber += Math.max(count, items.length);
    const rows = items.map((item, index): GridEntry => ({
      key: toPlaceKey(value, item.id),
      kind: "row",
      group,
      item,
      rowNumber: firstNumber + index,
    }));
    const end: GridEntry[] = hasMore ? [{ key: `end:${start}`, kind: "end", group }] : [];
    return [...heading, ...rows, ...end];
  });
}

/** How many rows the grid has with everything that is not loaded yet, for screen readers. */
export function countGridRows(
  groups: readonly WorkItemGroup[],
  isGrouped: boolean,
  closedGroups: ReadonlySet<string>,
): number {
  return groups.reduce((sum, { value, count, items = [] }) => {
    const rows = closedGroups.has(value) ? 0 : Math.max(count, items.length);
    return sum + rows + (isGrouped ? 1 : 0);
  }, 1);
}

const NARROW = 112;
const MEDIUM = 148;
const WIDE = 192;
const STANDARD_WIDTHS: Record<string, number> = {
  "status.effect": NARROW,
  priority: NARROW,
  estimate: NARROW,
  start_date: NARROW,
  due_date: NARROW,
  created_at: NARROW,
  labels: WIDE,
  cycles: WIDE,
  modules: WIDE,
  review_link: WIDE,
  parent: WIDE,
};
/** For custom fields, whose texts can be long. */
const KIND_WIDTHS: Partial<Record<QueryField["kind"], number>> = {
  text: WIDE,
  work_item: WIDE,
  number: NARROW,
  date: NARROW,
  flag: NARROW,
};

/** How wide the column of a property is, in pixels. `kind` is that of a custom field. */
export function findColumnWidth(property: string, kind: QueryField["kind"] | undefined): number {
  return STANDARD_WIDTHS[property] ?? (kind && KIND_WIDTHS[kind]) ?? MEDIUM;
}
