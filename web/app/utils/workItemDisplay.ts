import type { components } from "../generated/api";
import { dropMissing, toRecord } from "./storedValue";

/** How a user likes to see the work items of a workspace. It follows the account. */
export type WorkItemDisplay = components["schemas"]["v1WorkItemDisplay"];
export type WorkItemPresentation = WorkItemDisplay["presentation"];

/** A part of an open work item that the user can fold. The names stay, because the account keeps them. */
export type WorkItemSectionName =
  | "description"
  | "properties"
  | "sub_items"
  | "relationships"
  | "attachments"
  | "time"
  | "approvals"
  | "discussion"
  | "automation_runs"
  | "history";

/** The ID of the element that shows the open work item over a page. */
export const OPEN_WORK_ITEM_ID = "open-work-item";

export const WORK_ITEM_PRESENTATIONS = [
  "panel",
  "modal",
  "page",
] as const satisfies WorkItemPresentation[];

export const WORK_ITEM_DISPLAY_FIELDS = [
  "presentation",
  "propertyOrder",
  "collapsedSections",
] as const satisfies (keyof WorkItemDisplay)[];

/** The same as the API gives to somebody who never changed it. */
export const DEFAULT_WORK_ITEM_DISPLAY: WorkItemDisplay = {
  presentation: "panel",
  propertyOrder: [],
  collapsedSections: [],
};

/** The valid parts of a stored display. */
export function readWorkItemDisplay(stored: unknown): Partial<WorkItemDisplay> {
  const { presentation, propertyOrder, collapsedSections } = toRecord(stored);
  return dropMissing<WorkItemDisplay>({
    presentation: WORK_ITEM_PRESENTATIONS.find((known) => known === presentation),
    propertyOrder: readNames(propertyOrder),
    collapsedSections: readNames(collapsedSections),
  });
}
