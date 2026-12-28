import type { DaySpan } from "./civilDays";
import {
  addDays,
  addMonths,
  countDays,
  endOfMonth,
  hasCommonDay,
  isInSpan,
  startOfMonth,
  startOfWeek,
} from "./civilDays";
import type { Preferences } from "./preferences";
import type { CalendarScale } from "./savedViews";

/** The part of a work item that is in one week of the calendar, as a bar over its days. */
export interface WeekBar<Item> {
  item: Item;
  /** The position of its first day in the week. */
  column: number;
  /** How many days of the week it covers. */
  length: number;
  /** The line in which it lies, counted from 0, so that no two bars share a place. */
  lane: number;
  /** Whether it began in an earlier week, and whether it goes on in a later one. */
  isContinued: boolean;
  goesOn: boolean;
}

/** The days that the calendar is about while it shows `day`, without those that only complete a week. */
export function findPeriod(
  scale: CalendarScale,
  day: string,
  firstWeekday: Preferences["firstWeekday"],
): DaySpan {
  if (scale === "month") return { first: startOfMonth(day), last: endOfMonth(day) };
  const first = startOfWeek(day, firstWeekday);
  return { first, last: addDays(first, 6) };
}

/** The same place in the period before or after. */
export function movePeriod(scale: CalendarScale, day: string, step: -1 | 1): string {
  return scale === "month" ? addMonths(day, step) : addDays(day, 7 * step);
}

/** Puts the earlier ones first, and of those that begin on a day the longer ones. Otherwise, the order stays. */
export function sortBySpan<Item>(
  items: readonly Item[],
  readSpan: (item: Item) => DaySpan | undefined,
): { item: Item; span: DaySpan }[] {
  return items
    .flatMap((item) => {
      const span = readSpan(item);
      return span ? { item, span } : [];
    })
    .toSorted(
      (one, other) =>
        countDays(other.span.first, one.span.first) || countDays(one.span.last, other.span.last),
    );
}

/** `scheduled` as `sortBySpan()` returns it. */
export function layOutWeek<Item>(
  days: readonly string[],
  scheduled: readonly { item: Item; span: DaySpan }[],
): WeekBar<Item>[] {
  const [first] = days;
  const last = days.at(-1);
  if (first === undefined || last === undefined) return [];
  const week = { first, last };
  /** The first column that is free in each lane. */
  const freeFrom: number[] = [];

  return scheduled
    .filter(({ span }) => hasCommonDay(span, week))
    .map(({ item, span }) => {
      const column = Math.max(0, countDays(first, span.first));
      const end = Math.min(days.length - 1, countDays(first, span.last));
      const free = freeFrom.findIndex((from) => from <= column);
      const lane = free >= 0 ? free : freeFrom.length;
      freeFrom[lane] = end + 1;
      return {
        item,
        column,
        length: end - column + 1,
        lane,
        isContinued: span.first < first,
        goesOn: span.last > last,
      };
    });
}

/** Those on a day, in their order. */
export function findOnDay<Item>(
  day: string,
  scheduled: readonly { item: Item; span: DaySpan }[],
): Item[] {
  return scheduled.filter(({ span }) => isInSpan(day, span)).map(({ item }) => item);
}
