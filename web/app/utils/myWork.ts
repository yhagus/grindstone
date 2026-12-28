import type { components } from "../generated/api";
import type { ViewLayout } from "./savedViews";

export type MyWorkCounts = components["schemas"]["v1MyWorkCounts"];

/** The parts of the personal work, in the order of their links. The API knows them by these names, and so does the address. */
export const MY_WORK_GROUPS = [
  "today",
  "overdue",
  "upcoming",
  "no_due_date",
  "created",
  "subscribed",
  "delegated",
  "completed",
] as const;
export type MyWorkGroup = (typeof MY_WORK_GROUPS)[number];
export const DEFAULT_MY_WORK_GROUP: MyWorkGroup = "today";

/** The layouts that help to plan a day. */
export const MY_WORK_LAYOUTS: readonly ViewLayout[] = ["list", "board", "calendar"];

/** By which name the counts have each group. */
export const MY_WORK_COUNT_KEYS: Record<MyWorkGroup, keyof MyWorkCounts> = {
  today: "today",
  overdue: "overdue",
  upcoming: "upcoming",
  no_due_date: "noDueDate",
  created: "created",
  subscribed: "subscribed",
  delegated: "delegated",
  completed: "completed",
};

/** The group that a text in the address or in a saved view names. Everything else means the first one. */
export function readMyWorkGroup(text: string): MyWorkGroup {
  return MY_WORK_GROUPS.find((group) => group === text) ?? DEFAULT_MY_WORK_GROUP;
}
