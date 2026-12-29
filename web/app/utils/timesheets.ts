import type { components } from "../generated/api";
import {
  DAYS_OF_WEEK,
  addDays,
  addMonths,
  countDays,
  endOfMonth,
  isDay,
  isInSpan,
  listWeeks,
  startOfMonth,
  startOfWeek,
} from "./civilDays";
import type { DaySpan } from "./civilDays";
import type { Preferences } from "./preferences";

/** The recorded time of a period, as far as the user may view it. */
export type Timesheet = components["schemas"]["v1Timesheet"];
export type WorkedTime = components["schemas"]["v1WorkedTime"];
export type TimesheetItem = components["schemas"]["TimesheetItemTime"];
/** A timesheet as a file, or one that is on its way. */
export type TimesheetExport = components["schemas"]["v1TimesheetExportView"];
export type TimesheetExportRequest =
  components["schemas"]["TimesheetServiceCreateTimesheetExportBody"];

/** What a timesheet is about, as the API takes it. */
export type TimesheetQuery = Omit<TimesheetExportRequest, "format" | "timeZone">;

/** Without it, people see only the time that they recorded themselves. */
export const VIEW_TIME_OF_OTHERS = "time_entry.view_others";

/** The periods on offer beside a free one. The address knows them by these names. */
export const TIMESHEET_PRESETS = ["this-week", "last-week", "this-month", "last-month"] as const;
export type TimesheetPreset = (typeof TIMESHEET_PRESETS)[number];
export const DEFAULT_TIMESHEET_PRESET: TimesheetPreset = "this-week";
export type TimesheetPeriodChoice = TimesheetPreset | "custom";

/** The API refuses longer periods. */
export const MOST_TIMESHEET_DAYS = 366;
/** For longer periods, the user chooses between columns for the weeks alone and for the days too. */
const MOST_DAYS_AT_ONCE = 31;

/** What a long timesheet has columns for. The address knows them by these names. */
export const TIMESHEET_DETAILS = ["weeks", "days"] as const;
export type TimesheetDetail = (typeof TIMESHEET_DETAILS)[number];
export const DEFAULT_TIMESHEET_DETAIL: TimesheetDetail = "weeks";

export function findPresetSpan(
  preset: TimesheetPreset,
  today: string,
  firstWeekday: Preferences["firstWeekday"],
): DaySpan {
  const isLast = preset === "last-week" || preset === "last-month";
  if (preset === "this-week" || preset === "last-week") {
    const first = addDays(startOfWeek(today, firstWeekday), isLast ? -DAYS_OF_WEEK : 0);
    return { first, last: addDays(first, DAYS_OF_WEEK - 1) };
  }
  const first = addMonths(startOfMonth(today), isLast ? -1 : 0);
  return { first, last: endOfMonth(first) };
}

/** The preset that means exactly these days at the moment. */
export function findPresetOf(
  { first, last }: DaySpan,
  today: string,
  firstWeekday: Preferences["firstWeekday"],
): TimesheetPreset | undefined {
  return TIMESHEET_PRESETS.find((preset) => {
    const span = findPresetSpan(preset, today, firstWeekday);
    return span.first === first && span.last === last;
  });
}

/** Whether the API can report about these days. */
export function isReportable({ first, last }: DaySpan): boolean {
  if (!isDay(first) || !isDay(last)) return false;
  const days = countDays(first, last) + 1;
  return days >= 1 && days <= MOST_TIMESHEET_DAYS;
}

/** Whether the period has too many days to show each of them unasked. */
export function isLongPeriod({ first, last }: DaySpan): boolean {
  return countDays(first, last) >= MOST_DAYS_AT_ONCE;
}

/** The period of the same length before or after this one. A whole month leads to a whole month. */
export function stepSpan({ first, last }: DaySpan, step: -1 | 1): DaySpan {
  if (first === startOfMonth(first) && last === endOfMonth(first)) {
    const month = addMonths(first, step);
    return { first: month, last: endOfMonth(month) };
  }
  const shift = step * (countDays(first, last) + 1);
  return { first: addDays(first, shift), last: addDays(last, shift) };
}

/** A column of the table: one day, or the sum of the week that starts with it. */
export interface TimesheetColumn {
  kind: "day" | "week";
  start: string;
}

/**
 * The columns of a timesheet before the overall total: its days, each week of them followed by its sum, which a
 * single week leaves to the overall total. A long period has only the weeks unless `detail` asks for the days.
 */
export function listTimesheetColumns(
  { from, to, firstWeekday }: Timesheet,
  detail: TimesheetDetail,
): TimesheetColumn[] {
  const span = { first: from, last: to };
  const weeks = listWeeks(span, firstWeekday);
  const hasDays = detail === "days" || !isLongPeriod(span);
  return weeks.flatMap((week) => {
    const days = week
      .filter((day) => hasDays && isInSpan(day, span))
      .map((day): TimesheetColumn => ({ kind: "day", start: day }));
    const sums = week
      .slice(0, hasDays && weeks.length === 1 ? 0 : 1)
      .map((start): TimesheetColumn => ({ kind: "week", start }));
    return [...days, ...sums];
  });
}

/** The recorded seconds in each of the columns. The API leaves out days and weeks without any. */
export function readColumnSeconds(
  { days, weeks }: WorkedTime,
  columns: readonly TimesheetColumn[],
): number[] {
  const secondsOf = {
    day: new Map(days.map(({ date, seconds }) => [date, seconds])),
    week: new Map(weeks.map(({ startDate, seconds }) => [startDate, seconds])),
  };
  return columns.map(({ kind, start }) => secondsOf[kind].get(start) ?? 0);
}
