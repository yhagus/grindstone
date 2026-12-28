import type { DaySpan } from "./civilDays";
import { addDays } from "./civilDays";
import { dropMissing } from "./storedValue";
import type { WorkItem, WorkItemValues } from "./workItems";

/** The dates of a work item, or a change of them. Empty for none, and absent when the user may not view it. */
export type ItemDates = Partial<Pick<WorkItemValues, "startDate" | "dueDate">>;

export const DATE_FIELDS = ["startDate", "dueDate"] as const satisfies (keyof ItemDates)[];
export type DateField = (typeof DATE_FIELDS)[number];

export const DATE_PROPERTIES = {
  startDate: "start_date",
  dueDate: "due_date",
} as const satisfies Record<DateField, string>;

/** Whether the user may change the date, as `canEditProperty()` of the page says it. */
export type CanEditDate = (field: DateField) => boolean;

export function readDates({ startDate, dueDate }: WorkItem): ItemDates {
  return dropMissing<ItemDates>({ startDate, dueDate });
}

/** The days of a work item: from the start to the due date, or the day of its only date. */
export function readDaySpan({ startDate, dueDate }: ItemDates): DaySpan | undefined {
  const first = startDate || dueDate;
  const last = dueDate || startDate;
  return first && last ? { first, last } : undefined;
}

function changeSetDates(dates: ItemDates, change: (day: string) => string): ItemDates {
  const changed: ItemDates = {};
  for (const field of DATE_FIELDS) {
    const day = dates[field];
    if (day) changed[field] = change(day);
  }
  return changed;
}

/** Moves every date that is set by the same number of days, so that the length stays. */
export function shiftDates(dates: ItemDates, days: number): ItemDates {
  return changeSetDates(dates, (day) => addDays(day, days));
}

/** Takes away every date that is set. */
export function clearDates(dates: ItemDates): ItemDates {
  return changeSetDates(dates, () => "");
}

/** Whether the user may move the work item as a whole. One without dates needs only one that they may set. */
export function canShift(dates: ItemDates, canEdit: CanEditDate): boolean {
  const set = DATE_FIELDS.filter((field) => dates[field]);
  return set.length > 0 ? set.every(canEdit) : DATE_FIELDS.some(canEdit);
}

/** Gives a work item without dates its first one: the day it is due, or the start when only that can change. */
export function scheduleOn(day: string, canEdit: CanEditDate): ItemDates {
  return canEdit("dueDate") ? { dueDate: day } : { startDate: day };
}

export function hasSameDates(one: ItemDates, other: ItemDates): boolean {
  return DATE_FIELDS.every((field) => (one[field] ?? "") === (other[field] ?? ""));
}

/** The ID of the text that says why the dates of a work item did not change. */
export function toRefusalId(itemId: string): string {
  return `refused-dates-${itemId}`;
}
