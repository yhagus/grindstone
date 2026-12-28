import type { DaySpan } from "./civilDays";
import { addDays, countDays, endOfMonth, startOfMonth, startOfWeek } from "./civilDays";
import type { Preferences } from "./preferences";
import type { GanttScale, TimelineScale } from "./savedViews";
import type { WorkItem } from "./workItems";

export type TimeUnit = "day" | "week" | "month" | "quarter" | "year";

/** How a chart over time divides its days. */
export interface ChartScale {
  /** What the columns are, and what stands above them. */
  column: TimeUnit;
  heading: TimeUnit;
  /** How much the chart shows at once. */
  period: TimeUnit;
  /** The least width of a day in pixels. */
  dayWidth: number;
}

/** A work item over its days. Without dates that the user may view, it has no bar. */
export interface ChartBar {
  /** From `toPlaceKey()`. */
  placeKey: string;
  item: WorkItem;
  /** The line of the row in which it lies, counted from 0, so that no two bars share a place. */
  lane: number;
}

export interface ChartRow {
  key: string;
  kind: "heading" | "bars";
  /** How many lines the bars take. */
  laneCount: number;
  /** Whether a line above the bars says something about each column, with the slot `column`. */
  hasColumnTexts?: boolean;
  bars: readonly ChartBar[];
}

/** A line from the end of one bar to the start of another. */
export interface ChartLink {
  key: string;
  fromPlace: string;
  toPlace: string;
  /** Whether the dates say the opposite, which gives the line another look. */
  isContradicted: boolean;
}

/** What `<TimeChart>` exposes. */
export interface TimeChartControl {
  /** What scrolls. */
  frame: HTMLElement | null;
  revealBar(placeKey: string): void;
  centerDay(day: string): void;
  /**
   * The day at a point of the screen. `isOutsideAllowed` takes the nearest one for a point left or right of the
   * days in sight.
   */
  findDay(point: { x: number; y: number }, isOutsideAllowed: boolean): string | undefined;
  /** The width of what covers the days on the left, in pixels. */
  readCoveredWidth(): number;
}

/** From left to right, in pixels from the first day. */
export interface Stretch {
  left: number;
  right: number;
}

/** Where a bar is, in pixels from the first day and from the first row. */
export interface BarPlace extends Stretch {
  /** What a pointer hits. It is wider than a short bar, which stands in the middle of it. */
  target: Stretch;
  /** What is free beside the target for the handles of the dates. */
  room: { before: number; after: number };
  top: number;
  height: number;
  /** Whether it stands for a single date, and not for the days between two. */
  isMark: boolean;
  /** Whether it began before the first day of the chart, and whether it goes on after the last one. */
  isContinued: boolean;
  goesOn: boolean;
}

export const GANTT_SCALES: Record<GanttScale, ChartScale> = {
  day: { column: "day", heading: "month", period: "month", dayWidth: 36 },
  week: { column: "week", heading: "month", period: "quarter", dayWidth: 14 },
  month: { column: "month", heading: "year", period: "year", dayWidth: 4 },
};

/** Here, the scale names the whole period, and each column is a part of it. */
export const TIMELINE_SCALES: Record<TimelineScale, ChartScale> = {
  week: { column: "day", heading: "month", period: "week", dayWidth: 44 },
  month: { column: "week", heading: "month", period: "month", dayWidth: 20 },
  quarter: { column: "month", heading: "year", period: "quarter", dayWidth: 6 },
};

const MONTHS_OF_QUARTER = 3;
/** The size of the sign for a single date, from corner to corner. */
export const MARK_SIZE = 22;
/** How far a line goes straight on before it turns. */
const LINK_STUB = 8;

/** How wide a bar is at least for a pointer, in pixels, however few days it has. */
export function findLeastBarWidth(hasLargeTargets: boolean): number {
  return hasLargeTargets ? 44 : 24;
}

/** The whole day, week, month, quarter or year that has the day in it. */
export function findUnitSpan(
  unit: TimeUnit,
  day: string,
  firstWeekday: Preferences["firstWeekday"],
): DaySpan {
  switch (unit) {
    case "day":
      return { first: day, last: day };
    case "week": {
      const first = startOfWeek(day, firstWeekday);
      return { first, last: addDays(first, 6) };
    }
    case "month":
      return { first: startOfMonth(day), last: endOfMonth(day) };
    case "quarter": {
      const [year, month] = day.split("-").map(Number);
      const start = Math.floor(((month ?? 1) - 1) / MONTHS_OF_QUARTER) * MONTHS_OF_QUARTER + 1;
      const toMonth = (number: number) =>
        `${String(year).padStart(4, "0")}-${String(number).padStart(2, "0")}-01`;
      return { first: toMonth(start), last: endOfMonth(toMonth(start + MONTHS_OF_QUARTER - 1)) };
    }
    case "year": {
      const year = day.slice(0, "2026".length);
      return { first: `${year}-01-01`, last: `${year}-12-31` };
    }
  }
}

/** The days of the span in weeks, months and so on. The first and the last one can be cut off. */
export function splitSpan(
  { first, last }: DaySpan,
  unit: TimeUnit,
  firstWeekday: Preferences["firstWeekday"],
): DaySpan[] {
  const parts: DaySpan[] = [];
  let start = first;
  while (start <= last) {
    const { last: end } = findUnitSpan(unit, start, firstWeekday);
    parts.push({ first: start, last: end < last ? end : last });
    start = addDays(end, 1);
  }
  return parts;
}

/** From the left of the first day to the right of the last one, in pixels. */
export function placeDays(
  span: DaySpan,
  range: DaySpan,
  dayWidth: number,
): { left: number; right: number } {
  const first = span.first > range.first ? span.first : range.first;
  const last = span.last < range.last ? span.last : range.last;
  return {
    left: countDays(range.first, first) * dayWidth,
    right: (countDays(range.first, last) + 1) * dayWidth,
  };
}

/** Where a line leaves the one bar and reaches the other. */
export function drawLink(from: BarPlace, to: BarPlace): string {
  const startY = from.top + from.height / 2;
  const endY = to.top + to.height / 2;
  const turnX = from.right + LINK_STUB;
  if (to.left - LINK_STUB >= turnX) {
    return `M ${from.right} ${startY} H ${turnX} V ${endY} H ${to.left}`;
  }
  // Between the rows, back to before the start of the other bar.
  const betweenY = endY > startY ? to.top - 2 : to.top + to.height + 2;
  return `M ${from.right} ${startY} H ${turnX} V ${betweenY} H ${to.left - LINK_STUB} V ${endY} H ${to.left}`;
}
