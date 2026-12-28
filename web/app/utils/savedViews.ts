import type { LocationQuery } from "vue-router";

import type { components } from "../generated/api";
import { readExpression, writeExpression, writeSorts } from "./workItemExpressions";
import type { WorkItemExpression, WorkItemSort } from "./workItemExpressions";

/** A tab over work items, with what the user may do with it. */
export type SavedView = components["schemas"]["v1SavedView"];
export type ViewDefinition = components["schemas"]["v1SavedViewDefinition"];
export type ViewLayout = SavedView["layout"];
/** How much a Calendar shows at once. */
export type CalendarScale = "month" | "week";
export type ViewVisibility = SavedView["visibility"];

export const LONGEST_VIEW_NAME = 100;

/** Which work items to show and how, whether that is saved or not. */
export interface ViewState {
  layout: ViewLayout;
  /** A part of the title, or a whole key. */
  query: string;
  archived: boolean;
  filter: WorkItemExpression | undefined;
  /** Without any, the newest come first. */
  sorts: readonly WorkItemSort[];
  /** The key of a field, empty when nobody chose one. */
  groupBy: string;
  /** The keys of the fields to show, in this order. `undefined` for those that the layout shows by itself. */
  properties: readonly string[] | undefined;
  /** Counts only on a Calendar, but stays while another layout is shown. */
  calendarScale: CalendarScale;
}

/** What the tab shows that is not saved: every work item that is not archived. */
export const DEFAULT_VIEW: ViewState = {
  layout: "list",
  query: "",
  archived: false,
  filter: undefined,
  sorts: [],
  groupBy: "",
  properties: undefined,
  calendarScale: "month",
};

/** How a Board groups the work items until somebody chooses a field. */
export const DEFAULT_BOARD_GROUP = "status";

const LAYOUTS: Record<ViewLayout, true> = {
  list: true,
  board: true,
  calendar: true,
  spreadsheet: true,
  gantt: true,
  timeline: true,
};

/** Stands in the address for the properties that the layout shows by itself. No field has such a key. */
const STANDARD_PROPERTIES = "*";

/** The parts of a view as the address holds them, by the names that they have there. */
export interface ViewTexts {
  view: string;
  search: string;
  show: string;
  filter: string;
  sort: string;
  group: string;
  properties: string;
  calendar: string;
}

export const VIEW_TEXT_NAMES = [
  "view",
  "search",
  "show",
  "filter",
  "sort",
  "group",
  "properties",
  "calendar",
] as const satisfies (keyof ViewTexts)[];

export function writeView(state: ViewState): ViewTexts {
  return {
    view: state.layout,
    search: state.query,
    show: state.archived ? "archived" : "active",
    filter: writeExpression(state.filter) ?? "",
    sort: writeSorts(state.sorts) ?? "",
    group: state.groupBy,
    properties: state.properties?.join(",") ?? STANDARD_PROPERTIES,
    calendar: state.calendarScale,
  };
}

export function readLayout(text: string): ViewLayout {
  return isLayout(text) ? text : DEFAULT_VIEW.layout;
}

function isLayout(text: string): text is ViewLayout {
  return Object.hasOwn(LAYOUTS, text);
}

export function readProperties(text: string): string[] | undefined {
  return text === STANDARD_PROPERTIES ? undefined : text.split(",").filter(Boolean);
}

export function readCalendarScale(text: string): CalendarScale {
  return text === "week" ? "week" : DEFAULT_VIEW.calendarScale;
}

/** What the address shows: each part that it names, and the others as `saved` has them. */
export function readViewTexts(address: LocationQuery, saved: ViewTexts): ViewTexts {
  const texts = { ...saved };
  for (const name of VIEW_TEXT_NAMES) {
    const text = address[name];
    if (typeof text === "string") texts[name] = text;
  }
  return texts;
}

/** The parts of `texts` that differ from `saved`, for the address. The others leave it. */
export function findViewChanges(
  texts: ViewTexts,
  saved: ViewTexts,
): Record<keyof ViewTexts, string | undefined> {
  const keep = (name: keyof ViewTexts) => (texts[name] === saved[name] ? undefined : texts[name]);
  return {
    view: keep("view"),
    search: keep("search"),
    show: keep("show"),
    filter: keep("filter"),
    sort: keep("sort"),
    group: keep("group"),
    properties: keep("properties"),
    calendar: keep("calendar"),
  };
}

export function toViewState({ layout, definition }: SavedView): ViewState {
  const { query = "", archived = false, filter, sorts = [], groupBy = "", properties } = definition;
  return {
    layout,
    query,
    archived,
    // Written and read again, so that the same filter always is the same text.
    filter: filter && readExpression(JSON.stringify(filter)),
    sorts,
    groupBy,
    properties,
    calendarScale: readCalendarScale(definition.options?.calendar?.scale ?? ""),
  };
}

/** The definition to save. What `former` has besides, such as the settings of a layout, stays. */
export function toViewDefinition(state: ViewState, former?: ViewDefinition): ViewDefinition {
  const { query, archived, filter, sorts, groupBy, properties } = state;
  return {
    ...former,
    query,
    archived,
    filter,
    sorts: [...sorts],
    groupBy,
    properties: properties && [...properties],
    options: toViewOptions(state, former?.options),
  };
}

/** Holds a setting of a layout only once somebody chose it. */
function toViewOptions(
  { calendarScale }: ViewState,
  former: ViewDefinition["options"],
): ViewDefinition["options"] {
  const isKept = readCalendarScale(former?.calendar?.scale ?? "") === calendarScale;
  return isKept ? former : { ...former, calendar: { scale: calendarScale } };
}

/** The keys among the visible properties of a view that the user cannot use now. */
export function listBrokenProperties({ definition, problems }: SavedView): string[] {
  return problems.flatMap((path) => {
    const [, part, index] = path.split(".");
    return part === "properties" ? (definition.properties?.[Number(index)] ?? []) : [];
  });
}
