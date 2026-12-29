import type { Locale } from "./locale";
import type { Preferences } from "./preferences";

/** British English writes the day first, as the date format `medium` does in every language. */
const DATE_LOCALES: Record<Locale, string> = { en: "en-GB", id: "id-ID" };

export function formatDay(
  date: Date,
  locale: Locale,
  format: Preferences["dateFormat"],
  timeZone: string,
): string {
  const zone = toKnownTimeZone(timeZone);
  if (format === "medium") {
    return date.toLocaleDateString(DATE_LOCALES[locale], { dateStyle: "medium", timeZone: zone });
  }

  const options = { day: "2-digit", month: "2-digit", year: "numeric", timeZone: zone } as const;
  const parts = new Intl.DateTimeFormat("en-GB", options).formatToParts(date);
  const read = (name: string) => parts.find(({ type }) => type === name)?.value ?? "";
  const [day, month, year] = [read("day"), read("month"), read("year")];
  if (format === "iso") return `${year}-${month}-${day}`;
  return format === "dmy" ? `${day}/${month}/${year}` : `${month}/${day}/${year}`;
}

export function formatTime(
  date: Date,
  locale: Locale,
  format: Preferences["timeFormat"],
  timeZone: string,
): string {
  return date.toLocaleTimeString(DATE_LOCALES[locale], {
    ...(format === "24h"
      ? { hour: "2-digit", hourCycle: "h23" }
      : { hour: "numeric", hour12: true }),
    minute: "2-digit",
    timeZone: toKnownTimeZone(timeZone),
  });
}

/** Writes a day without a time, which is the same in every time zone, as `options` say. */
export function formatCivilDay(
  day: string,
  locale: Locale,
  options: Pick<Intl.DateTimeFormatOptions, "weekday" | "month" | "year">,
): string {
  return new Date(day).toLocaleDateString(DATE_LOCALES[locale], { ...options, timeZone: "UTC" });
}

/** The day that it is in a time zone, such as "2026-12-31". */
export function readToday(now: Date, timeZone: string): string {
  return toLocalDateTime(now.toISOString(), timeZone).slice(0, "2026-12-31".length);
}

/** The time zone of this device. */
export function readDeviceTimeZone(): string {
  return new Intl.DateTimeFormat().resolvedOptions().timeZone;
}

/** The text of every time zone that a list offers, also of `selected` when this browser lacks it. */
export function nameTimeZones(selected: string): Record<string, string> {
  // Browsers leave UTC out of their list. Another device may know a zone that this one does not.
  const zones = new Set(["UTC", ...Intl.supportedValuesOf("timeZone"), selected]);
  zones.delete("");
  return Object.fromEntries([...zones].map((zone) => [zone, nameTimeZone(zone)]));
}

export function nameTimeZone(zone: string): string {
  return zone.replaceAll("_", " ");
}

/** `undefined`, which means the time zone of the device, for "" and for a name this browser lacks. */
function toKnownTimeZone(timeZone: string): string | undefined {
  if (!timeZone) return undefined;
  try {
    return new Intl.DateTimeFormat("en", { timeZone }).resolvedOptions().timeZone;
  } catch {
    return undefined;
  }
}

/**
 * A timestamp of the API as a field for a date and a time takes it, such as "2026-12-31T18:05". Empty for
 * a text that is no timestamp.
 */
export function toLocalDateTime(timestamp: string, timeZone: string): string {
  const at = Date.parse(timestamp);
  if (Number.isNaN(at)) return "";
  return writeMinute(at + readOffset(at, timeZone));
}

/** The moment at which clocks in `timeZone` show `localDateTime`, or `undefined` when that is incomplete. */
export function fromLocalDateTime(localDateTime: string, timeZone: string): string | undefined {
  const shown = readShownMinute(localDateTime);
  if (shown === undefined) return undefined;
  // The offset of the first guess can be that before a change of the clocks. The second one is right.
  const guess = shown - readOffset(shown, timeZone);
  const at = new Date(shown - readOffset(guess, timeZone));
  return at.toISOString().replace(".000Z", "Z");
}

/**
 * Every moment at which clocks in `timeZone` show the minute of `localDateTime`, in milliseconds and in order.
 * There is none when a change of the clocks skips it, and there are two when it repeats it. `undefined` when
 * the text is incomplete.
 */
export function listLocalMoments(localDateTime: string, timeZone: string): number[] | undefined {
  const shown = readShownMinute(localDateTime);
  if (shown === undefined) return undefined;
  // No place is further than this from UTC, so these are the offsets before and after a change near by.
  const offsets = [shown - DAY_MS, shown + DAY_MS].map((at) => readOffset(at, timeZone));
  return [...new Set(offsets.map((offset) => shown - offset))]
    .filter((at) => at + readOffset(at, timeZone) === shown)
    .toSorted((one, other) => one - other);
}

/** The minute of the text as if it were in UTC. */
function readShownMinute(localDateTime: string): number | undefined {
  const [minute] = LOCAL_MINUTE.exec(localDateTime) ?? [];
  const shown = minute ? Date.parse(`${minute}:00Z`) : Number.NaN;
  return Number.isNaN(shown) ? undefined : shown;
}

const DAY_MS = 86_400_000;
const LOCAL_MINUTE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/;
const MINUTE_LENGTH = "2026-12-31T18:05".length;

function writeMinute(at: number): string {
  return new Date(at).toISOString().slice(0, MINUTE_LENGTH);
}

/** How many milliseconds the clocks in `timeZone` are ahead of UTC at a moment. */
function readOffset(at: number, timeZone: string): number {
  const parts = new Intl.DateTimeFormat("en-GB", {
    timeZone: toKnownTimeZone(timeZone),
    hourCycle: "h23",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).formatToParts(at);
  const read = (name: string) => parts.find(({ type }) => type === name)?.value ?? "";
  const date = `${read("year").padStart(4, "0")}-${read("month")}-${read("day")}`;
  const shown = Date.parse(`${date}T${read("hour")}:${read("minute")}:00Z`);
  return shown - Date.parse(`${writeMinute(at)}:00Z`);
}
