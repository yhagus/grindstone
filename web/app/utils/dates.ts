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
