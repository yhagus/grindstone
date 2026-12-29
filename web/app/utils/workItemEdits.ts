import type { QueryPlace } from "~/composables/useQueryFieldChoices";

import type { components } from "../generated/api";
import { isRefusal } from "./api";
import type { ApiError } from "./api";
import { listValueIds } from "./customFields";
import type { CustomField, CustomFieldValue } from "./customFields";
import type { ApprovalState } from "./transitionRequirements";
import { LISTED_PROPERTIES } from "./workItemProperties";
import type { WorkItem } from "./workItems";

export type WorkItemEditsBody = components["schemas"]["WorkItemServiceUpdateWorkItemsBody"];
type WorkItemChanges = WorkItemEditsBody["changes"];

/** The standard properties that several work items can get together, in the order on offer. */
export const BULK_PROPERTIES = [
  "status",
  "priority",
  "type",
  "assignees",
  "primary_assignee",
  "labels",
  "estimate",
  "start_date",
  "due_date",
] as const satisfies readonly (typeof LISTED_PROPERTIES)[number][];
type BulkProperty = (typeof BULK_PROPERTIES)[number];

/** What happens with the value. `set` replaces it, and `add` and `remove` leave the others alone. */
export type BulkMode = "add" | "remove" | "set" | "clear";

/** One change for all of the chosen work items. `value` counts for every mode but `clear`. */
export interface BulkChange {
  /** The key by which views name the property. */
  property: string;
  mode: BulkMode;
  value: CustomFieldValue;
}

/** What came of an edit of several work items. */
export interface EditOutcome {
  /** As the API returned them. The user may not view one without a key any more. */
  items: readonly WorkItem[];
  changedCount: number;
}

/** A work item that stopped the whole edit, and every reason of the API. */
export interface EditRefusal {
  item: WorkItem;
  details: readonly ApiError["details"][number][];
}

function isBulkProperty(property: string): property is BulkProperty {
  return BULK_PROPERTIES.some((key) => key === property);
}

/** Whether a custom field can get one value for several work items. References differ for each of them. */
export function fitsBulkEdit({ type }: CustomField): boolean {
  return type !== "work_items";
}

/** What can be done with the property. The first one is the start. */
export function listBulkModes(property: string): readonly BulkMode[] {
  if (property === "status" || property === "type") return ["set"];
  if (property === "assignees" || property === "labels") return ["add", "remove", "set", "clear"];
  return ["set", "clear"];
}

export function isCompleteChange({ mode, value }: BulkChange): boolean {
  if (mode === "clear") return true;
  return Array.isArray(value) ? value.length > 0 : value !== null && value !== "";
}

/**
 * Whether the user may give the work item another value of the property on its own. `canEditProperty` counts
 * the assignees as editable too when only the primary one is, because one editor has both.
 */
export function isEditableInBulk(
  item: WorkItem,
  property: string,
  canEditProperty: (item: WorkItem, property: string) => boolean,
): boolean {
  const editable: readonly string[] = item.editableFields;
  return canEditProperty(item, property) && (property === "status" || editable.includes(property));
}

/** Whether there is anything about the work item that the user may change together with that of others. */
export function isBulkEditable(
  item: WorkItem,
  canEditProperty: (item: WorkItem, property: string) => boolean,
): boolean {
  return [...BULK_PROPERTIES, ...Object.keys(item.customFields ?? {})].some((property) =>
    isEditableInBulk(item, property, canEditProperty),
  );
}

/** The work items that cannot take the status, as far as the user can see. */
export function listWithoutTransition(items: readonly WorkItem[], statusId: string): WorkItem[] {
  return items.filter(
    (item) =>
      item.statusId !== statusId &&
      !item.transitions.some(({ toStatusId }) => toStatusId === statusId),
  );
}

/** The narrowest place with all the work items, so that only what fits them is on offer. */
export function findCommonPlace(items: readonly WorkItem[], place: QueryPlace): QueryPlace {
  const [first] = items;
  if (!first) return place;
  if (items.every(({ listId }) => listId === first.listId)) return { listId: first.listId };
  if (items.every(({ projectId }) => projectId === first.projectId)) {
    return place.folderId ? place : { projectId: first.projectId };
  }
  return place;
}

/** The request that makes `changes` to `items`, all or none. */
export function toEditsBody(
  items: readonly WorkItem[],
  changes: readonly BulkChange[],
  isConfirmed: boolean,
): WorkItemEditsBody {
  const merged: WorkItemChanges = {};
  for (const change of changes) Object.assign(merged, toChange(change, merged.customFields));
  const movesStatus = merged.statusId !== undefined;
  if (movesStatus && isConfirmed) merged.confirmed = true;
  if (merged.primaryAssigneeId === undefined && losesEveryPrimary(items, changes)) {
    merged.primaryAssigneeId = "";
  }
  return {
    items: items.map(({ id, updatedAt, statusId }) => ({
      id,
      updatedAt,
      expectedStatusId: movesStatus ? statusId : undefined,
    })),
    changes: merged,
  };
}

function toChange(
  { property, mode, value }: BulkChange,
  customFields: WorkItemChanges["customFields"],
): WorkItemChanges {
  const isCleared = mode === "clear";
  const ids = isCleared ? [] : listValueIds(value);
  const text = isCleared || typeof value !== "string" ? "" : value;
  if (!isBulkProperty(property)) {
    return { customFields: { ...customFields, [property]: isCleared ? null : value } };
  }
  switch (property) {
    case "status":
      return { statusId: text };
    case "priority":
      return { priorityId: text };
    case "estimate":
      return { estimateId: text };
    case "type":
      return { typeId: text };
    case "primary_assignee":
      return { primaryAssigneeId: text };
    case "start_date":
      return { startDate: text };
    case "due_date":
      return { dueDate: text };
    case "labels":
      if (mode === "add") return { addLabelIds: ids };
      return mode === "remove" ? { removeLabelIds: ids } : { labelIds: ids };
    case "assignees":
      if (mode === "add") return { addAssigneeIds: ids };
      return mode === "remove" ? { removeAssigneeIds: ids } : { assignees: ids };
  }
}

/**
 * Whether each primary assignee among the work items goes with the change. The API wants to hear that nobody
 * takes their place. When some of them would stay, saying so would take them away too, and the user decides.
 */
function losesEveryPrimary(items: readonly WorkItem[], changes: readonly BulkChange[]): boolean {
  const change = changes.find(({ property }) => property === "assignees");
  if (!change || change.mode === "add") return false;
  const named = change.mode === "clear" ? [] : listValueIds(change.value);
  const primaryIds = items.flatMap(
    ({ assignees = [] }) => assignees.find(({ isPrimary }) => isPrimary)?.id ?? [],
  );
  return (
    primaryIds.length > 0 &&
    primaryIds.every((id) => named.includes(id) === (change.mode === "remove"))
  );
}

/** The work items that stopped the edit of `items`, in their order. Empty for every other error. */
export function readEditRefusals(error: unknown, items: readonly WorkItem[]): EditRefusal[] {
  if (!isRefusal(error, "WORK_ITEM_EDITS_REFUSED")) return [];
  return items.flatMap((item, index) => {
    const details = error.details.filter(({ field }) => Number(field.split(".")[1]) === index);
    return details.length > 0 ? { item, details } : [];
  });
}

/** The approval that the work item lacks for the new status, if that is among the reasons. */
export function findLackingApproval({
  details,
}: EditRefusal): { approvalState?: ApprovalState } | undefined {
  return details.find(({ requirement }) => requirement?.kind === "approval")?.requirement;
}

/** Whether somebody else changed the work item, so that its present state has to be loaded first. */
export function isStaleRefusal({ details }: EditRefusal): boolean {
  return details.some(
    ({ errorCode }) => errorCode === "WORK_ITEM_CHANGED" || errorCode === "STATUS_CHANGED",
  );
}

/** Whether the work item only waits for the user to accept its unfinished sub-items. */
export function awaitsConfirmation({ details }: EditRefusal): boolean {
  return details.every(({ errorCode }) => errorCode === "TRANSITION_CONFIRMATION_REQUIRED");
}
