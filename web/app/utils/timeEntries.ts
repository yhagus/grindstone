import type { components } from "../generated/api";
import { addDays, countDays, isDay } from "./civilDays";
import { listLocalMoments, readToday, toLocalDateTime } from "./dates";

type TimeEntryAnswer = components["schemas"]["v1TimeEntryView"];
export type TimeSpan = components["schemas"]["v1TimeSpan"];
export type OpenTimerItem = components["schemas"]["v1OpenTimerItem"];

/** Work of one person on a work item, as the API answered at `readAt`, a moment of `performance.now()`. */
export type TimeEntry = TimeEntryAnswer & { readAt: number };

/** A running or paused timer of the user. */
export interface OpenTimer {
  item: OpenTimerItem;
  entry: TimeEntry;
}

/** Call this as soon as the answer is there, because a running timer counts on from this moment. */
export function noteReading(entry: TimeEntryAnswer): TimeEntry {
  return { ...entry, readAt: performance.now() };
}

/**
 * The seconds that an entry shows at `now`, a moment of `performance.now()`. The API measured them up to its
 * answer. Only what passed since then is added, so a wrong clock of the device changes nothing.
 */
export function readElapsedSeconds(entry: TimeEntry, now: number): number {
  if (entry.state !== "running") return entry.elapsedSeconds;
  return entry.elapsedSeconds + Math.max(0, Math.floor((now - entry.readAt) / SECOND_MS));
}

/** Seconds as a clock shows them, such as "1:05:09". */
export function writeClock(seconds: number): string {
  const { hours, minutes, rest } = splitSeconds(seconds);
  return `${hours}:${writeTwoDigits(minutes)}:${writeTwoDigits(rest)}`;
}

/** The times that a finished entry counts. A timer can have empty ones, which the API takes from nobody. */
export function listWorkedSpans(entry: TimeEntry): TimeSpan[] {
  return entry.intervals.flatMap(({ startedAt, endedAt }) =>
    endedAt && endedAt !== startedAt ? [{ startedAt, endedAt }] : [],
  );
}

/**
 * A time of work as the fields of a form have it, in the time zone of the form. `start` and `end` are times such
 * as "09:00" or "09:00:17", and `duration` is a text such as "1:30". It decides on which day the end is.
 */
export interface WorkPeriod {
  id: string;
  day: string;
  start: string;
  end: string;
  duration: string;
}

export function createWorkPeriod(day: string): WorkPeriod {
  return { id: crypto.randomUUID(), day, start: "", end: "", duration: "" };
}

export function toWorkPeriod({ startedAt, endedAt }: TimeSpan, timeZone: string): WorkPeriod {
  return {
    id: startedAt,
    day: readToday(new Date(startedAt), timeZone),
    start: toLocalTime(startedAt, timeZone),
    end: toLocalTime(endedAt, timeZone),
    duration: writeDuration((Date.parse(endedAt) - Date.parse(startedAt)) / SECOND_MS),
  };
}

type PeriodField = Exclude<keyof WorkPeriod, "id">;

/**
 * Puts `text` into a field and brings the others in line. Another duration moves the end, and any other change
 * gives another duration. `stored` has the times that the form began with.
 */
export function changeWorkPeriod(
  period: WorkPeriod,
  field: PeriodField,
  text: string,
  timeZone: string,
  stored: readonly TimeSpan[],
): WorkPeriod {
  const changed = { ...period, [field]: text };
  const starts = listStarts(changed, timeZone, stored) ?? [];
  const [startedAt] = starts;
  if (startedAt === undefined) return changed;
  if (field !== "duration" && changed.end) {
    const days = countWholeDays(period, timeZone, stored);
    return { ...changed, duration: findDuration(changed, starts, days, timeZone) };
  }
  const seconds = readDuration(changed.duration);
  if (seconds === undefined) return field === "duration" ? { ...changed, end: "" } : changed;
  return { ...changed, end: toLocalTime(toTimestamp(startedAt, seconds), timeZone) };
}

/**
 * The moments at which the period can start: two in an hour that the clocks repeat, and none in one that they
 * skip. A stored start that the user did not change is always the one it was.
 */
function listStarts(
  period: WorkPeriod,
  timeZone: string,
  stored: readonly TimeSpan[],
): number[] | undefined {
  const known = findStoredSpan(period, stored);
  const before = known && toWorkPeriod(known, timeZone);
  if (known && before?.day === period.day && before.start === period.start) {
    return [Date.parse(known.startedAt)];
  }
  return listMoments(period.day, period.start, timeZone);
}

function findStoredSpan({ id }: WorkPeriod, stored: readonly TimeSpan[]): TimeSpan | undefined {
  return stored.find(({ startedAt }) => startedAt === id);
}

/** The start from which the duration leads to the end. */
function findMatchingStart(
  period: WorkPeriod,
  starts: readonly number[],
  timeZone: string,
): number | undefined {
  const seconds = readDuration(period.duration);
  if (seconds === undefined) return undefined;
  const end = withSeconds(period.end);
  return starts.find(
    (startedAt) => withSeconds(toLocalTime(toTimestamp(startedAt, seconds), timeZone)) === end,
  );
}

/** How often the clocks show the start again before the end, whatever change of the clocks is between. */
function countWholeDays(period: WorkPeriod, timeZone: string, stored: readonly TimeSpan[]): number {
  const seconds = readDuration(period.duration) ?? 0;
  const starts = listStarts(period, timeZone, stored) ?? [];
  const startedAt = findMatchingStart(period, starts, timeZone);
  // The duration is still from before the start or the day went away.
  if (startedAt === undefined) return Math.floor(seconds / DAY_SECONDS);
  const endDay = readToday(new Date(startedAt + seconds * SECOND_MS), timeZone);
  const days = countDays(period.day, endDay);
  const isEarlierInDay = withSeconds(period.end) < withSeconds(period.start);
  return Math.max(0, isEarlierInDay ? days - 1 : days);
}

/** The shortest duration until the clocks show the end of the period next, after `days` whole days. */
function findDuration(
  period: WorkPeriod,
  starts: readonly number[],
  days: number,
  timeZone: string,
): string {
  const durations = starts.flatMap((startedAt) => {
    const endedAt = findEnd(period, startedAt, days, timeZone);
    return typeof endedAt === "number" ? [(endedAt - startedAt) / SECOND_MS] : [];
  });
  return durations.length > 0 ? writeDuration(Math.min(...durations)) : "";
}

/**
 * When the clocks show the end next, after `days` whole days. "skipped" when a change of the clocks takes that
 * time away, because the same time of the next day is not what the user means.
 */
function findEnd(
  { day, start, end }: WorkPeriod,
  startedAt: number,
  days: number,
  timeZone: string,
): number | "skipped" | undefined {
  for (const endDay of [addDays(day, days), addDays(day, days + 1)]) {
    const moments = listMoments(endDay, end, timeZone);
    if (!moments) return undefined;
    const endedAt = moments.find((moment) => moment > startedAt);
    if (endedAt !== undefined) return endedAt;
    if (moments.includes(startedAt)) return undefined;
    const isAfterStart = endDay > day || withSeconds(end) > withSeconds(start);
    if (moments.length === 0 && isAfterStart) return "skipped";
  }
  return undefined;
}

/** The field with a time that the clocks skip on that day, because they go forward. */
export function findSkippedTime(
  period: WorkPeriod,
  timeZone: string,
  stored: readonly TimeSpan[],
): "start" | "end" | undefined {
  const starts = listStarts(period, timeZone, stored);
  if (!starts) return undefined;
  if (starts.length === 0) return "start";
  if (!period.end || readDuration(period.duration) !== undefined) return undefined;
  const isSkipped = starts.some(
    (startedAt) => findEnd(period, startedAt, 0, timeZone) === "skipped",
  );
  return isSkipped ? "end" : undefined;
}

/**
 * What a period means, or `undefined` while it is incomplete. `stored` has the times that the form began with.
 * What the user did not change stays exactly as it is there, also in an hour that the clocks show twice.
 */
export function readWorkPeriod(
  period: WorkPeriod,
  timeZone: string,
  stored: readonly TimeSpan[],
): TimeSpan | undefined {
  const starts = listStarts(period, timeZone, stored) ?? [];
  const known = findStoredSpan(period, stored);
  const isStartKept = known !== undefined && starts.includes(Date.parse(known.startedAt));
  if (isStartKept && toWorkPeriod(known, timeZone).duration === period.duration) return known;
  const startedAt = findMatchingStart(period, starts, timeZone) ?? starts[0];
  const seconds = readDuration(period.duration);
  if (startedAt === undefined || seconds === undefined) return undefined;
  return { startedAt: toTimestamp(startedAt, 0), endedAt: toTimestamp(startedAt, seconds) };
}

/** The day on which a period ends, when that is not the one on which it starts. */
export function findOtherEndDay(
  period: WorkPeriod,
  timeZone: string,
  stored: readonly TimeSpan[],
): string | undefined {
  const span = readWorkPeriod(period, timeZone, stored);
  if (!span) return undefined;
  const day = readToday(new Date(span.endedAt), timeZone);
  return day === period.day ? undefined : day;
}

const SECOND_MS = 1000;
const MINUTE_SECONDS = 60;
const HOUR_SECONDS = 60 * MINUTE_SECONDS;
const DAY_SECONDS = 24 * HOUR_SECONDS;
const MINUTES_ONLY = /^\d{1,5}$/;
const HOURS_AND_MINUTES = /^(\d{1,4}):([0-5]?\d)(?::([0-5]?\d))?$/;

/** The seconds in a text such as "1:30", "1:30:15" or "90", which are minutes. `undefined` when there are none. */
export function readDuration(text: string): number | undefined {
  const written = text.trim();
  if (MINUTES_ONLY.test(written)) return Number(written) * MINUTE_SECONDS || undefined;
  const [, hours, minutes, rest = "0"] = HOURS_AND_MINUTES.exec(written) ?? [];
  if (hours === undefined || minutes === undefined) return undefined;
  const seconds = Number(hours) * HOUR_SECONDS + Number(minutes) * MINUTE_SECONDS + Number(rest);
  return seconds || undefined;
}

function writeDuration(seconds: number): string {
  const { hours, minutes, rest } = splitSeconds(seconds);
  const text = `${hours}:${writeTwoDigits(minutes)}`;
  return rest > 0 ? `${text}:${writeTwoDigits(rest)}` : text;
}

export function splitSeconds(seconds: number): { hours: number; minutes: number; rest: number } {
  return {
    hours: Math.floor(seconds / HOUR_SECONDS),
    minutes: Math.floor((seconds % HOUR_SECONDS) / MINUTE_SECONDS),
    rest: seconds % MINUTE_SECONDS,
  };
}

function writeTwoDigits(value: number): string {
  return String(value).padStart(2, "0");
}

/** The time that clocks in `timeZone` show, with seconds only when there are some. */
function toLocalTime(timestamp: string, timeZone: string): string {
  const time = toLocalDateTime(timestamp, timeZone).slice("2026-12-31T".length);
  const seconds = new Date(timestamp).getUTCSeconds();
  return seconds > 0 ? `${time}:${writeTwoDigits(seconds)}` : time;
}

/** "09:00" as "09:00:00", so that texts of both forms can be compared. */
function withSeconds(time: string): string {
  return time.padEnd("09:00:00".length, ":00");
}

/** The moments at which clocks in `timeZone` show the time on that day, as `listLocalMoments()` has them. */
function listMoments(day: string, time: string, timeZone: string): number[] | undefined {
  if (!isDay(day)) return undefined;
  const [, , seconds = "0"] = time.split(":");
  return listLocalMoments(`${day}T${time}`, timeZone)?.map(
    (minute) => minute + Number(seconds) * SECOND_MS,
  );
}

function toTimestamp(startedAt: number, seconds: number): string {
  return new Date(startedAt + seconds * SECOND_MS).toISOString().replace(".000Z", "Z");
}
