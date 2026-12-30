import type { WorkItemPart } from "~/composables/useWorkItemPages";

import { colorLuminance, STATUS_COLORS } from "./colors";
import { holdsSeveral, listValueIds } from "./customFields";
import type { CustomFieldValue } from "./customFields";
import type { QueryField } from "./workItemQueryFields";
import { isLaterState, readWorkItemValues, toCustomFieldPath } from "./workItems";
import type { NewWorkItem, WorkItem } from "./workItems";

/** A move of a card from one column to another. The API names a column by the value of its work items. */
export interface CardMove {
  from: string;
  to: string;
}

/** Where the moves of one card lead that the loaded groups may not know of yet. */
export interface MovedCard {
  /** The columns that it left, and those that it is in instead. */
  left: readonly string[];
  entered: readonly string[];
  /** The state after the last move. Absent while the request is on its way. */
  saved?: WorkItem;
}

/**
 * What a work item has in the column `value` of a Board by `field`. `undefined` when nobody can give it that,
 * because it is no value of a work item, such as a cycle, nobody sets the field by hand or it always has a value.
 */
export function toColumnValues(field: QueryField, value: string): Partial<NewWorkItem> | undefined {
  if (field.custom) {
    return { [toCustomFieldPath(field.key)]: toCustomValue(field.custom.type, value) };
  }
  switch (field.key) {
    case "status":
      return value ? { statusId: value } : undefined;
    case "type":
      return value ? { typeId: value } : undefined;
    case "priority":
      return { priorityId: value };
    case "estimate":
      return { estimateId: value };
    case "start_date":
      return { startDate: value };
    case "due_date":
      return { dueDate: value };
    case "labels":
      return { labelIds: value ? [value] : [] };
    case "assignees":
      return { assignees: value ? [value] : [] };
    case "primary_assignee":
      return value
        ? { assignees: [value], primaryAssigneeId: value }
        : { primaryAssigneeId: value };
    default:
      return undefined;
  }
}

function toCustomValue(
  type: NonNullable<QueryField["custom"]>["type"],
  value: string,
): CustomFieldValue {
  if (holdsSeveral(type)) return value ? [value] : [];
  if (value === "") return null;
  return type === "checkbox" ? value === "true" : value;
}

/**
 * What changes when a card goes from one column to another. Where a work item has several values, only that of
 * the column changes, and the column without a value takes all of them away.
 */
export function toCardChange(
  item: WorkItem,
  field: QueryField,
  { from, to }: CardMove,
): Partial<NewWorkItem> | undefined {
  const target = toColumnValues(field, to);
  if (!target) return undefined;
  const present = readWorkItemValues(item);

  if (field.custom) {
    const path = toCustomFieldPath(field.key);
    if (!holdsSeveral(field.custom.type)) return target;
    return { [path]: swap(listValueIds(present[path] ?? null), from, to) };
  }
  switch (field.key) {
    case "labels":
      return present.labelIds && { labelIds: swap(present.labelIds, from, to) };
    case "assignees": {
      if (!present.assignees) return undefined;
      const assignees = swap(present.assignees, from, to);
      const { primaryAssigneeId: primaryId } = present;
      // The API refuses a primary assignee who is no longer assigned, so the next one takes over.
      const losesPrimary = Boolean(primaryId) && !assignees.includes(primaryId ?? "");
      return losesPrimary ? { assignees, primaryAssigneeId: to } : { assignees };
    }
    case "primary_assignee": {
      const isAssigned = !present.assignees || present.assignees.includes(to);
      return to === "" || isAssigned
        ? { primaryAssigneeId: to }
        : { assignees: [...(present.assignees ?? []), to], primaryAssigneeId: to };
    }
    default:
      return target;
  }
}

function swap(ids: readonly string[], from: string, to: string): string[] {
  return to === "" ? [] : [...new Set([...ids.filter((id) => id !== from), to])];
}

/** Adds a move of `item` to those before it, as long as nobody else changed the card since. */
export function addCardMove(
  before: MovedCard | undefined,
  item: WorkItem,
  { from, to }: CardMove,
): MovedCard {
  const isOver = before?.saved && isLaterState(item, before.saved);
  const { left, entered } = before && !isOver ? before : { left: [], entered: [] };
  return {
    left: [...new Set([...left, from])].filter((value) => value !== to),
    entered: [...new Set([...entered, to])].filter((value) => value !== from),
  };
}

/**
 * The columns with every card where the user put it, also before the loaded groups say so. A move is over once
 * its card has left the former columns, or somebody changed it again.
 */
export function placeMovedCards<Group extends WorkItemPart>(
  groups: readonly Group[],
  moves: ReadonlyMap<string, MovedCard>,
): readonly Group[] {
  let placed = groups;
  for (const [itemId, { left, entered, saved }] of moves) {
    const item = placed
      .filter(({ value }) => left.includes(value))
      .flatMap(({ items = [] }) => items)
      .find(({ id }) => id === itemId);
    if (!item || (saved && isLaterState(item, saved))) continue;
    placed = placed.map((group) => {
      const isThere = group.items?.some(({ id }) => id === itemId);
      if (isThere && left.includes(group.value)) {
        const items = group.items?.filter(({ id }) => id !== itemId);
        return { ...group, items, count: Math.max(0, group.count - 1) };
      }
      if (isThere || !entered.includes(group.value)) return group;
      return { ...group, items: group.items && [item, ...group.items], count: group.count + 1 };
    });
  }
  return placed;
}

/** The tint of a column and the color of its count, as variables for its style. */
export function toColumnTone({
  color,
  status,
}: {
  color?: string;
  status?: Pick<WorkItem["status"], "effect">;
}): Record<string, string> {
  if (!color || status?.effect === "not_started")
    return { "--status": "var(--muted-foreground)", "--tint": "10%" };
  // A pale or very dark custom fill cannot also serve as text on its tint.
  const luminance = colorLuminance(color);
  const lightCount = luminance <= 0.15 ? color : "var(--foreground)";
  const darkCount = luminance >= 0.28 ? color : "var(--foreground)";
  const yellow = color === STATUS_COLORS.yellow;
  return {
    "--status": color,
    "--tint": yellow ? "15%" : "5%",
    "--count": yellow
      ? "var(--warning-text)"
      : color === STATUS_COLORS.green
        ? "var(--success-text)"
        : `light-dark(${lightCount}, ${darkCount})`,
  };
}
