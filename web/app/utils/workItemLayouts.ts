import { CalendarDays, ChartGantt, ChartNoAxesGantt, Columns3, List, Table2 } from "@lucide/vue";
import type { Component } from "vue";

import WorkItemBoardLayout from "~/components/WorkItemBoardLayout.vue";
import WorkItemListLayout from "~/components/WorkItemListLayout.vue";
import type { QueryPlace } from "~/composables/useQueryFieldChoices";
import type { WorkItemQueryBody } from "~/composables/useWorkItemQuery";

import type { ViewLayout } from "./savedViews";

/** Which work items a page asks for, without the part of them that one request is about. */
export type WorkItemQuery = Omit<WorkItemQueryBody, "groupBy" | "group" | "cursor" | "limit">;

/**
 * What every layout gets. It sends the event `shown` with the work items on the screen, in the order in which
 * the keyboard goes through them, and `failed` with the reason when it cannot load them, or `undefined` once it
 * can. It exposes `WorkItemLayoutControl`. The slot `failure` stands in the place of a refused query, and
 * `empty` in that of no work items. `useWorkItemContext()` has what the page knows of single work items.
 */
export interface WorkItemLayoutProps {
  workspaceId: string;
  place: QueryPlace;
  /** Begins the keys of the data that the layout loads. */
  name: string;
  query: WorkItemQuery;
  /** The key of the field to group by. Empty when nobody chose one. */
  groupBy: string;
  /** The keys of the fields to show, in their order. `undefined` for those that suit the layout. */
  properties: readonly string[] | undefined;
  /** Whether the API refused the query for what is in it, which the controls above explain. */
  isRefused: boolean;
}

export interface WorkItemLayoutControl {
  /** Goes to the start, where a new work item appears. */
  showFirstPage(): Promise<void>;
  /** Loads again what is shown, and leaves it as it is when that fails. */
  checkAgain(): Promise<void>;
}

/** The layouts that the interface has. To add one, write its component and register it here. */
export const WORK_ITEM_LAYOUTS: Partial<Record<ViewLayout, Component>> = {
  list: WorkItemListLayout,
  board: WorkItemBoardLayout,
};

export const LAYOUT_ICONS: Record<ViewLayout, Component> = {
  list: List,
  board: Columns3,
  calendar: CalendarDays,
  spreadsheet: Table2,
  gantt: ChartGantt,
  timeline: ChartNoAxesGantt,
};
