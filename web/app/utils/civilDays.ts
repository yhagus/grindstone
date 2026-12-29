import type { Preferences } from "./preferences";

/**
 * Counting with days as the API has them for work items: texts such as "2026-12-31", without a time and the same
 * in every time zone. Only `readToday()` of `dates.ts` depends on a time zone.
 */

/** From the first to the last day, both included. */
export interface DaySpan {
  first: string;
  last: string;
}

const DAY_MS = 86_400_000;
export const DAYS_OF_WEEK = 7;
/** As `Date` numbers the days of a week. */
const WEEKDAY_NUMBERS: Record<Preferences["firstWeekday"], number> = {
  sunday: 0,
  monday: 1,
  saturday: 6,
};

function toDate(day: string): Date {
  return new Date(`${day}T00:00:00Z`);
}

function toDay(date: Date): string {
  return date.toISOString().slice(0, "2026-12-31".length);
}

/** Whether the text names a day that exists. */
export function isDay(text: string): boolean {
  return (
    /^\d{4}-\d{2}-\d{2}$/.test(text) &&
    !Number.isNaN(toDate(text).getTime()) &&
    toDay(toDate(text)) === text
  );
}

export function addDays(day: string, count: number): string {
  return toDay(new Date(toDate(day).getTime() + count * DAY_MS));
}

/** How many days `to` is after `from`. Negative when it is before. */
export function countDays(from: string, to: string): number {
  return (toDate(to).getTime() - toDate(from).getTime()) / DAY_MS;
}

export function startOfMonth(day: string): string {
  return `${day.slice(0, "2026-12".length)}-01`;
}

/** The same day of another month, or the last one of that when it is shorter. */
export function addMonths(day: string, count: number): string {
  const first = toDate(startOfMonth(day));
  first.setUTCMonth(first.getUTCMonth() + count);
  const target = toDay(first);
  const length = countDays(target, endOfMonth(target)) + 1;
  return addDays(target, Math.min(countDays(startOfMonth(day), day), length - 1));
}

export function endOfMonth(day: string): string {
  const next = toDate(startOfMonth(day));
  next.setUTCMonth(next.getUTCMonth() + 1);
  return addDays(toDay(next), -1);
}

export function startOfWeek(day: string, firstWeekday: Preferences["firstWeekday"]): string {
  const weekday = toDate(day).getUTCDay();
  const passed = (weekday - WEEKDAY_NUMBERS[firstWeekday] + DAYS_OF_WEEK) % DAYS_OF_WEEK;
  return addDays(day, -passed);
}

/** Every day of the span in order. */
export function listDays({ first, last }: DaySpan): string[] {
  return Array.from({ length: countDays(first, last) + 1 }, (_, index) => addDays(first, index));
}

/** Whole weeks that hold every day of the span, each with its seven days. */
export function listWeeks(
  { first, last }: DaySpan,
  firstWeekday: Preferences["firstWeekday"],
): string[][] {
  const start = startOfWeek(first, firstWeekday);
  const count = Math.floor(countDays(start, last) / DAYS_OF_WEEK) + 1;
  return Array.from({ length: count }, (_, index) => {
    const weekStart = addDays(start, index * DAYS_OF_WEEK);
    return listDays({ first: weekStart, last: addDays(weekStart, DAYS_OF_WEEK - 1) });
  });
}

/** Days as texts of this form are in the order of the alphabet. */
export function isInSpan(day: string, { first, last }: DaySpan): boolean {
  return first <= day && day <= last;
}

export function hasCommonDay(one: DaySpan, other: DaySpan): boolean {
  return one.first <= other.last && other.first <= one.last;
}
