import { CalendarDays, ChartGantt, ChartNoAxesGantt, Columns3, List, Table2 } from "@lucide/vue";
import type { Component } from "vue";

import WorkItemBoardLayout from "~/components/WorkItemBoardLayout.vue";
import WorkItemCalendarLayout from "~/components/WorkItemCalendarLayout.vue";
import WorkItemGanttLayout from "~/components/WorkItemGanttLayout.vue";
import WorkItemListLayout from "~/components/WorkItemListLayout.vue";
import WorkItemSpreadsheetLayout from "~/components/WorkItemSpreadsheetLayout.vue";
import WorkItemTimelineLayout from "~/components/WorkItemTimelineLayout.vue";
import type { QueryPlace } from "~/composables/useQueryFieldChoices";
import type { WorkItemQueryBody } from "~/composables/useWorkItemQuery";

import type { ViewLayout } from "./savedViews";

/** Which work items a page asks for, without the part of them that one request is about. */
export type WorkItemQuery = Omit<
  WorkItemQueryBody,
  "groupBy" | "group" | "cursor" | "limit" | "groupLimit" | "fields" | "itemIds"
>;

/** Where a layout shows a work item. One with several values is in several groups. */
export interface WorkItemPlace {
  /** From `toPlaceKey()`. The element around the work item has it as `data-place`. */
  key: string;
  item: WorkItem;
}

/** `groupValue` is empty without groups. */
export function toPlaceKey(groupValue: string, itemId: string): string {
  return `${groupValue}/${itemId}`;
}

/**
 * What every layout gets. It sends the event `shown` with the places of the loaded work items, in the order in
 * which the keyboard goes through them, `failed` with the reason when it cannot load them, or `undefined` once
 * it can, and `refused` with the custom fields that the API does not show to the user. It exposes
 * `WorkItemLayoutControl`. The slot `failure` stands in the place of a refused query, and `empty` in that of no
 * work items. `useWorkItemContext()` has what the page knows of single work items.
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
  /** Shows a newer state of a work item, and moves it to where it belongs now. */
  replaceItem(item: WorkItem): void;
  /** Takes out a work item that is gone for the user. */
  forgetItem(itemId: string): void;
  /** Whether work items follow right after that place that are not loaded yet. */
  hasMoreAfter(placeKey: string): boolean;
  loadMoreAfter(placeKey: string): Promise<void>;
  /** Keeps the work item at that place while the user is at it. Absent when it always moves at once. */
  holdPlace?(placeKey: string | undefined): void;
  /** Scrolls to that place. Absent when every loaded work item is on the page. */
  revealPlace?(placeKey: string): Promise<void>;
  /** Moves the focus to that place. Absent when it goes to the link of the work item. */
  focusPlace?(placeKey: string): Promise<void>;
}

/** The component of each layout. To add one, write it and register it here. */
export const WORK_ITEM_LAYOUTS: Record<ViewLayout, Component> = {
  list: WorkItemListLayout,
  board: WorkItemBoardLayout,
  calendar: WorkItemCalendarLayout,
  spreadsheet: WorkItemSpreadsheetLayout,
  gantt: WorkItemGanttLayout,
  timeline: WorkItemTimelineLayout,
};

export const LAYOUT_ICONS: Record<ViewLayout, Component> = {
  list: List,
  board: Columns3,
  calendar: CalendarDays,
  spreadsheet: Table2,
  gantt: ChartGantt,
  timeline: ChartNoAxesGantt,
};
