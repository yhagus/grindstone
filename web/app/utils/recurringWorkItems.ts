import type { components } from "../generated/api";
import { rejectedFields } from "./api";
import { DAYS_OF_WEEK } from "./civilDays";
import { rebaseContent } from "./edits";
import { listCreatableLists } from "./subItems";
import { readSavedValues, toSavedValues } from "./workItems";
import type { NewWorkItem } from "./workItems";
import { rebaseSavedValues } from "./workItemTemplates";
import { findArchivedProject } from "./workspaceTree";
import type { ReachedNode, WorkspaceTree } from "./workspaceTree";

/** A schedule on which a list gets new work items. */
export type RecurringWorkItem = components["schemas"]["v1RecurringWorkItemView"];
/** What became of one date of a schedule. */
export type RecurringWorkItemOccurrence = components["schemas"]["v1RecurringWorkItemOccurrence"];
export type OccurrencePage = components["schemas"]["v1ListRecurringWorkItemOccurrencesResponse"];
export type OccurrenceFailureReason = NonNullable<RecurringWorkItemOccurrence["failure"]>["reason"];
export type RecurringDate = components["schemas"]["v1RecurringDate"];
export type Recurrence = components["schemas"]["v1Recurrence"];
export type RecurrencePattern = Recurrence["pattern"];
export type RecurrenceUnit = NonNullable<Recurrence["unit"]>;
export type NewRecurringWorkItem =
  components["schemas"]["RecurringWorkItemServiceCreateRecurringWorkItemBody"];
export type RecurringWorkItemChange = Omit<
  components["schemas"]["RecurringWorkItemServiceUpdateRecurringWorkItemBody"],
  "updatedAt"
>;
export type RecurrencePreviewRequest =
  components["schemas"]["RecurringWorkItemServicePreviewRecurringWorkItemBody"];

/** What somebody needs for the page of the schedules, in the workspace or in one of its places. */
export const MANAGE_RECURRING_WORK_ITEMS = "recurring_work_item.manage";

/** Where the page of a schedule shows what became of its dates. */
export const OCCURRENCES_ID = "occurrences";

/** The days of a week in the order of the API. */
export const WEEKDAYS = [
  "monday",
  "tuesday",
  "wednesday",
  "thursday",
  "friday",
  "saturday",
  "sunday",
] as const;
export type Weekday = (typeof WEEKDAYS)[number];

/** A day that is this weekday, to name it with. */
const WEEKDAY_EXAMPLES: Record<Weekday, string> = {
  monday: "2024-01-01",
  tuesday: "2024-01-02",
  wednesday: "2024-01-03",
  thursday: "2024-01-04",
  friday: "2024-01-05",
  saturday: "2024-01-06",
  sunday: "2024-01-07",
};

/** Every month has this many days. A later day of the month is not in each. */
const SHORTEST_MONTH = 28;
export const LONGEST_MONTH = 31;
/** The most days, weeks or months between two dates of a custom pattern. */
export const LONGEST_INTERVAL = 365;

/** The inputs of every pattern. What the chosen one does not use stays for when the user goes back. */
export interface RecurrenceContent {
  pattern: RecurrencePattern;
  weekdays: readonly Weekday[];
  /** The numbers are texts, as their inputs have them. */
  day: string;
  quarterMonth: string;
  interval: string;
  unit: RecurrenceUnit;
}

/** What the form of a schedule edits. */
export interface RecurringWorkItemContent {
  /** Empty until one is chosen. */
  listId: string;
  name: string;
  recurrence: RecurrenceContent;
  timeZone: string;
  /** `YYYY-MM-DD` */
  startDate: string;
  /** Empty for no end. */
  endDate: string;
  /** `HH:MM` */
  timeOfDay: string;
  /** What each work item starts with. An absent field is up to the list. */
  values: Partial<NewWorkItem>;
}

/** The fields of the form as the API names them when it refuses one. `values` has names of its own. */
export type RecurringWorkItemField =
  | "listId"
  | "name"
  | "recurrence.weekdays"
  | "recurrence.day"
  | "recurrence.quarterMonth"
  | "recurrence.interval"
  | "timeZone"
  | "startDate"
  | "endDate"
  | "timeOfDay";

/** The weekday of a day such as "2026-12-31". */
export function readWeekday(day: string): Weekday {
  const daysSinceSunday = new Date(day).getUTCDay();
  return WEEKDAYS[(daysSinceSunday + DAYS_OF_WEEK - 1) % DAYS_OF_WEEK] ?? "monday";
}

export function toWeekdayExample(weekday: Weekday): string {
  return WEEKDAY_EXAMPLES[weekday];
}

/** The weekdays as a calendar shows them that begins with `first`. */
export function orderWeekdays(first: Weekday): Weekday[] {
  const start = WEEKDAYS.indexOf(first);
  return [...WEEKDAYS.slice(start), ...WEEKDAYS.slice(0, start)];
}

/** `chosen` in the order of the API, so that another order is no edit. */
export function sortWeekdays(chosen: readonly string[]): Weekday[] {
  return WEEKDAYS.filter((weekday) => chosen.includes(weekday));
}

type RecurrenceKind = Pick<Recurrence, "pattern" | "unit">;

export function usesWeekdays({ pattern, unit }: RecurrenceKind): boolean {
  return pattern === "weekly" || (pattern === "custom" && unit === "week");
}

export function usesDayOfMonth({ pattern, unit }: RecurrenceKind): boolean {
  const isCustomMonth = pattern === "custom" && unit === "month";
  return pattern === "monthly" || pattern === "quarterly" || isCustomMonth;
}

/** Whether the last day of a shorter month stands in for the chosen one. */
export function meansMonthEnd(recurrence: RecurrenceKind & { day?: number }): boolean {
  return usesDayOfMonth(recurrence) && (recurrence.day ?? 0) > SHORTEST_MONTH;
}

/** What a new schedule starts with on `today`, in the time zone in which that is the day. */
export function startRecurringWorkItem(
  listId: string,
  today: string,
  timeZone: string,
): RecurringWorkItemContent {
  return {
    listId,
    name: "",
    recurrence: startRecurrence(today),
    timeZone,
    startDate: today,
    endDate: "",
    timeOfDay: "09:00",
    values: {},
  };
}

function startRecurrence(startDate: string): RecurrenceContent {
  return {
    pattern: "weekly",
    weekdays: [readWeekday(startDate)],
    day: String(Number(startDate.slice("2026-12-".length))),
    quarterMonth: "1",
    interval: "2",
    unit: "week",
  };
}

export function readRecurringWorkItemContent(
  schedule: RecurringWorkItem,
): RecurringWorkItemContent {
  const { list, name, recurrence, timeZone, startDate, endDate, timeOfDay, values } = schedule;
  const start = startRecurrence(startDate);
  return {
    listId: list.id,
    name,
    recurrence: {
      pattern: recurrence.pattern,
      // The API sends an empty list for a pattern without weekdays.
      weekdays: recurrence.weekdays?.length ? sortWeekdays(recurrence.weekdays) : start.weekdays,
      day: String(recurrence.day ?? start.day),
      quarterMonth: String(recurrence.quarterMonth ?? start.quarterMonth),
      interval: String(recurrence.interval ?? start.interval),
      unit: recurrence.unit ?? start.unit,
    },
    timeZone,
    startDate,
    endDate,
    timeOfDay,
    values: readSavedValues(values),
  };
}

/** The pattern with only what it uses, because the API refuses anything else. */
export function toRecurrence(content: RecurrenceContent): Recurrence {
  const { pattern, unit } = content;
  const isCustom = pattern === "custom";
  return {
    pattern,
    weekdays: usesWeekdays(content) ? sortWeekdays(content.weekdays) : undefined,
    day: usesDayOfMonth(content) ? Number(content.day) : undefined,
    quarterMonth: pattern === "quarterly" ? Number(content.quarterMonth) : undefined,
    interval: isCustom ? readInterval(content.interval) : undefined,
    unit: isCustom ? unit : undefined,
  };
}

/** Zero for what is no possible interval, which the API then refuses beside its field. */
function readInterval(text: string): number {
  const interval = Number(text);
  const isPossible = Number.isInteger(interval) && interval >= 1 && interval <= LONGEST_INTERVAL;
  return isPossible ? interval : 0;
}

export function toPreviewRequest(content: RecurringWorkItemContent): RecurrencePreviewRequest {
  const { listId, recurrence, timeZone, startDate, endDate, timeOfDay } = content;
  return {
    listId,
    recurrence: toRecurrence(recurrence),
    timeZone,
    startDate,
    endDate,
    timeOfDay,
  };
}

export function toNewRecurringWorkItem(content: RecurringWorkItemContent): NewRecurringWorkItem {
  return {
    ...toPreviewRequest(content),
    name: content.name,
    values: toSavedValues(content.values),
  };
}

export function toRecurringWorkItemChange({
  recurrence,
  values,
  ...others
}: Partial<RecurringWorkItemContent>): RecurringWorkItemChange {
  return {
    ...others,
    recurrence: recurrence && toRecurrence(recurrence),
    // They replace all former ones.
    values: values && toSavedValues(values),
  };
}

/** Like `rebaseContent()`, for each value of the work items by itself. */
export function rebaseRecurringWorkItem(
  before: RecurringWorkItemContent,
  edited: RecurringWorkItemContent,
  stored: RecurringWorkItemContent,
): RecurringWorkItemContent {
  const values = rebaseSavedValues(before.values, edited.values, stored.values);
  return { ...rebaseContent(before, edited, stored), values };
}

/**
 * The lists that can get a schedule from the user, in the order of the tree. The API asks for the right to
 * create work items there too, because these are created with their access.
 */
export function listSchedulableLists(tree: WorkspaceTree): ReachedNode[] {
  return tree.projects
    .flatMap(({ id }) => listCreatableLists(tree, id))
    .filter(({ permissions }) => permissions.includes(MANAGE_RECURRING_WORK_ITEMS));
}

/** Why the user can do less with a schedule than usual. */
export type ScheduleObstacle = "archived" | "trashed" | "creation";

/** Finds what stands in the way. In an archived project, a schedule can only be paused. */
export function findScheduleObstacle(
  tree: WorkspaceTree,
  { list }: RecurringWorkItem,
): ScheduleObstacle | undefined {
  const place = tree.find(list.id) ?? tree.find(list.projectId);
  if (place && findArchivedProject(tree, place)) return "archived";
  if (!list.isAvailable) return "trashed";
  // Somebody may have added the list since the tree was loaded. The API then decides.
  if (place?.id !== list.id) return undefined;
  return place.permissions.includes("work_item.create") ? undefined : "creation";
}

/** Whether the user can edit the schedule. That is also how it gets out of a list in the Trash. */
export function canEditSchedule(obstacle: ScheduleObstacle | undefined): boolean {
  return !obstacle || obstacle === "trashed";
}

/** The page of the schedules, below which each has its own. */
export function toRecurringWorkItemsPath(slug: string): string {
  return `/${slug}/recurring-work-items`;
}

export function toRecurringWorkItemPath(slug: string, scheduleId: string): string {
  return `${toRecurringWorkItemsPath(slug)}/${scheduleId}`;
}

/** Whether the API refused what the work items of a schedule start with. */
export function refusesValues(error: unknown): boolean {
  return rejectedFields(error).some((path) => /^values\b/.test(path));
}
