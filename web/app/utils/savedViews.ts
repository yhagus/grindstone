import type { LocationQuery } from "vue-router";

import type { components } from "../generated/api";
import { readMyWorkGroup } from "./myWork";
import type { MyWorkGroup } from "./myWork";
import { isSame } from "./storedValue";
import { readExpression, writeExpression, writeSorts } from "./workItemExpressions";
import type { WorkItemExpression, WorkItemSort } from "./workItemExpressions";

/** A tab over work items, with what the user may do with it. */
export type SavedView = components["schemas"]["v1SavedView"];
export type ViewDefinition = components["schemas"]["v1SavedViewDefinition"];
export type ViewLayout = SavedView["layout"];
/** How much a Calendar shows at once. */
export type CalendarScale = "month" | "week";
/** What a column of a Gantt stands for. */
export type GanttScale = "day" | "week" | "month";
/** How much a Timeline shows at once. */
export type TimelineScale = "week" | "month" | "quarter";
/** A kind of relationship that a Gantt draws, and which end of it comes first in time. */
export type DrawnLink = components["schemas"]["SavedViewOptionsDrawnLink"];
export type ViewVisibility = SavedView["visibility"];

export const LONGEST_VIEW_NAME = 100;

/** Which work items to show and how, whether that is saved or not. */
export interface ViewState {
  layout: ViewLayout;
  /** The open group of My Work. `undefined` everywhere else. */
  myWork: MyWorkGroup | undefined;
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
  /** The same for a Gantt. */
  ganttScale: GanttScale;
  /** `undefined` for the kinds that a Gantt draws by itself, and empty for none. */
  ganttLinks: readonly DrawnLink[] | undefined;
  /** Counts only on a Timeline, like the one of a Calendar. */
  timelineScale: TimelineScale;
}

/** What the tab shows that is not saved: every work item that is not archived. My Work begins with a group. */
export const DEFAULT_VIEW: ViewState = {
  layout: "list",
  myWork: undefined,
  query: "",
  archived: false,
  filter: undefined,
  sorts: [],
  groupBy: "",
  properties: undefined,
  calendarScale: "month",
  ganttScale: "week",
  ganttLinks: undefined,
  timelineScale: "month",
};

/** How a layout that always has groups makes them until somebody chooses a field. */
export const DEFAULT_GROUPS = { board: "status", timeline: "assignees" } as const satisfies Partial<
  Record<ViewLayout, string>
>;

/** Empty for a layout that needs no groups. */
export function readDefaultGroup(layout: ViewLayout): string {
  return layout === "board" || layout === "timeline" ? DEFAULT_GROUPS[layout] : "";
}

const LAYOUTS: Record<ViewLayout, true> = {
  list: true,
  board: true,
  calendar: true,
  spreadsheet: true,
  gantt: true,
  timeline: true,
};

/** Stands in the address for what the layout chooses by itself. No field and no kind has such a key. */
const STANDARD_CHOICE = "*";

/** The parts of a view as the address holds them, by the names that they have there. */
export interface ViewTexts {
  view: string;
  work: string;
  search: string;
  show: string;
  filter: string;
  sort: string;
  group: string;
  properties: string;
  calendar: string;
  gantt: string;
  links: string;
  timeline: string;
}

export const VIEW_TEXT_NAMES = [
  "view",
  "work",
  "search",
  "show",
  "filter",
  "sort",
  "group",
  "properties",
  "calendar",
  "gantt",
  "links",
  "timeline",
] as const satisfies (keyof ViewTexts)[];

export function writeView(state: ViewState): ViewTexts {
  return {
    view: state.layout,
    work: state.myWork ?? "",
    search: state.query,
    show: state.archived ? "archived" : "active",
    filter: writeExpression(state.filter) ?? "",
    sort: writeSorts(state.sorts) ?? "",
    group: state.groupBy,
    properties: state.properties?.join(",") ?? STANDARD_CHOICE,
    calendar: state.calendarScale,
    gantt: state.ganttScale,
    links: writeLinks(state.ganttLinks),
    timeline: state.timelineScale,
  };
}

export function readLayout(text: string): ViewLayout {
  return isLayout(text) ? text : DEFAULT_VIEW.layout;
}

function isLayout(text: string): text is ViewLayout {
  return Object.hasOwn(LAYOUTS, text);
}

export function readProperties(text: string): string[] | undefined {
  return text === STANDARD_CHOICE ? undefined : text.split(",").filter(Boolean);
}

export function readCalendarScale(text: string): CalendarScale {
  return text === "week" ? "week" : DEFAULT_VIEW.calendarScale;
}

export function readGanttScale(text: string): GanttScale {
  return text === "day" || text === "month" ? text : DEFAULT_VIEW.ganttScale;
}

export function readTimelineScale(text: string): TimelineScale {
  return text === "week" || text === "quarter" ? text : DEFAULT_VIEW.timelineScale;
}

function writeLinks(links: ViewState["ganttLinks"]): string {
  return links?.map(({ kindId, first }) => `${kindId}:${first}`).join(",") ?? STANDARD_CHOICE;
}

export function readLinks(text: string): DrawnLink[] | undefined {
  if (text === STANDARD_CHOICE) return undefined;
  return text.split(",").flatMap((link): DrawnLink[] => {
    const [kindId, first] = link.split(":");
    return kindId && (first === "outward" || first === "inward") ? [{ kindId, first }] : [];
  });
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
    work: keep("work"),
    search: keep("search"),
    show: keep("show"),
    filter: keep("filter"),
    sort: keep("sort"),
    group: keep("group"),
    properties: keep("properties"),
    calendar: keep("calendar"),
    gantt: keep("gantt"),
    links: keep("links"),
    timeline: keep("timeline"),
  };
}

export function toViewState({ layout, definition, inMyWork }: SavedView): ViewState {
  const { query = "", archived = false, filter, sorts = [], groupBy = "", properties } = definition;
  return {
    layout,
    myWork: inMyWork ? readMyWorkGroup(definition.myWork ?? "") : undefined,
    query,
    archived,
    // Written and read again, so that the same filter always is the same text.
    filter: filter && readExpression(JSON.stringify(filter)),
    sorts,
    groupBy,
    properties,
    calendarScale: readCalendarScale(definition.options?.calendar?.scale ?? ""),
    ganttScale: readGanttScale(definition.options?.gantt?.scale ?? ""),
    ganttLinks: definition.options?.gantt?.links,
    timelineScale: readTimelineScale(definition.options?.timeline?.scale ?? ""),
  };
}

/** The definition to save. What `former` has besides, such as the settings of a layout, stays. */
export function toViewDefinition(state: ViewState, former?: ViewDefinition): ViewDefinition {
  const { myWork, query, archived, filter, sorts, groupBy, properties } = state;
  return {
    ...former,
    myWork: myWork ?? former?.myWork,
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
  { calendarScale, ganttScale, ganttLinks, timelineScale }: ViewState,
  former: ViewDefinition["options"],
): ViewDefinition["options"] {
  const isCalendarKept = readCalendarScale(former?.calendar?.scale ?? "") === calendarScale;
  const isGanttKept =
    readGanttScale(former?.gantt?.scale ?? "") === ganttScale &&
    isSame(former?.gantt?.links, ganttLinks);
  const isTimelineKept = readTimelineScale(former?.timeline?.scale ?? "") === timelineScale;
  if (isCalendarKept && isGanttKept && isTimelineKept) return former;
  return {
    ...former,
    calendar: isCalendarKept ? former?.calendar : { scale: calendarScale },
    gantt: isGanttKept
      ? former?.gantt
      : { scale: ganttScale, links: ganttLinks && [...ganttLinks] },
    timeline: isTimelineKept ? former?.timeline : { scale: timelineScale },
  };
}

/** The IDs of the kinds that a Gantt of the view should draw and that are gone. */
export function listBrokenLinks({ definition, problems }: SavedView): string[] {
  return problems.flatMap((path) => {
    const [, index] = /^definition\.options\.gantt\.links\.(\d+)\./.exec(path) ?? [];
    return index ? (definition.options?.gantt?.links?.[Number(index)]?.kindId ?? []) : [];
  });
}

/** The keys among the visible properties of a view that the user cannot use now. */
export function listBrokenProperties({ definition, problems }: SavedView): string[] {
  return problems.flatMap((path) => {
    const [, part, index] = path.split(".");
    return part === "properties" ? (definition.properties?.[Number(index)] ?? []) : [];
  });
}
