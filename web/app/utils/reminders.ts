import type { components } from "../generated/api";
import { readToday, toLocalDateTime } from "./dates";
import { HOURS_UNTIL_LATER, toMorning } from "./dayPresets";
import { toWorkItemPath } from "./workItems";
import { toNodePath } from "./workspaceTree";

export type Reminder = components["schemas"]["v1Reminder"];

/** What a reminder is about. Only what the user may see now has more than its kind. */
export type ReminderSource = Pick<
  components["schemas"]["ReminderSource"],
  "kind" | "isAvailable" | "item" | "page"
> & { comment?: { id: string } };

/** Where the source leads, or `undefined` without one that the user can open. */
export function toReminderSourceLink(
  slug: string,
  source: ReminderSource | undefined,
): { path: string; query?: { comment: string } } | undefined {
  const path = findSourcePath(slug, source);
  if (!source || !path) return undefined;
  return source.comment ? { path, query: { comment: source.comment.id } } : { path };
}

function findSourcePath(slug: string, source: ReminderSource | undefined): string | undefined {
  if (source?.item) return toWorkItemPath(slug, source.item.key);
  return source?.page && toNodePath(slug, "page", source.page.id);
}

/** The reminder as it is once the user cannot see the work items or pages with these IDs any more. */
export function hideReminderSource(reminder: Reminder, lostIds: readonly string[]): Reminder {
  const { source } = reminder;
  const id = source?.item?.id ?? source?.page?.id;
  if (!source || !id || !lostIds.includes(id)) return reminder;
  return { ...reminder, source: { kind: source.kind, isAvailable: false } };
}

const LAST_HOUR = 23;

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
    { preset: "tomorrow" as const, localTime: toMorning(today, "tomorrow") },
    { preset: "nextWeek" as const, localTime: toMorning(today, "nextWeek") },
  ];
  if (laterHour > LAST_HOUR) return mornings;
  const laterToday = `${today}T${String(laterHour).padStart(2, "0")}:00`;
  return [{ preset: "laterToday", localTime: laterToday }, ...mornings];
}
