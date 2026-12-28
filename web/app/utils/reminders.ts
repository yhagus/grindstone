import type { components } from "../generated/api";
import { addDays } from "./civilDays";
import { readToday, toLocalDateTime } from "./dates";
import { toWorkItemPath } from "./workItems";

export type Reminder = components["schemas"]["v1Reminder"];

/** What a reminder is about. Only what the user may see now has more than its kind. */
export type ReminderSource = Pick<
  components["schemas"]["ReminderSource"],
  "kind" | "isAvailable" | "item"
> & { comment?: { id: string } };

/** Where the source leads, or `undefined` without one that the user can open. */
export function toReminderSourceLink(
  slug: string,
  source: ReminderSource | undefined,
): { path: string; query?: { comment: string } } | undefined {
  if (!source?.item) return undefined;
  const path = toWorkItemPath(slug, source.item.key);
  return source.comment ? { path, query: { comment: source.comment.id } } : { path };
}

/** The reminder as it is once the user cannot see these work items any more. */
export function hideReminderSource(reminder: Reminder, itemIds: readonly string[]): Reminder {
  const { source } = reminder;
  if (!source?.item || !itemIds.includes(source.item.id)) return reminder;
  return { ...reminder, source: { kind: source.kind, isAvailable: false } };
}

const HOURS_UNTIL_LATER = 3;
const LAST_HOUR = 23;
const START_OF_DAY = "09:00";

export type ReminderPreset = "laterToday" | "tomorrow" | "nextWeek";

/**
 * The times to choose with one press, as the clocks in `timeZone` show them. "Later today" is a full hour at least
 * three hours from now, and is missing when that is past midnight.
 */
export function listReminderPresets(
  now: Date,
  timeZone: string,
): { preset: ReminderPreset; localTime: string }[] {
  const today = readToday(now, timeZone);
  const clock = toLocalDateTime(now.toISOString(), timeZone).slice("2099-01-05T".length);
  const [hour = 0, minute = 0] = clock.split(":").map(Number);
  const laterHour = hour + HOURS_UNTIL_LATER + (minute > 0 ? 1 : 0);
  const mornings = [
    { preset: "tomorrow" as const, localTime: `${addDays(today, 1)}T${START_OF_DAY}` },
    { preset: "nextWeek" as const, localTime: `${addDays(today, 7)}T${START_OF_DAY}` },
  ];
  if (laterHour > LAST_HOUR) return mornings;
  const laterToday = `${today}T${String(laterHour).padStart(2, "0")}:00`;
  return [{ preset: "laterToday", localTime: laterToday }, ...mornings];
}
