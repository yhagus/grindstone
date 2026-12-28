import { addDays } from "./civilDays";

// What a snooze and a reminder offer with one press. Both mean the same by "later" and "in the morning".

export const HOURS_UNTIL_LATER = 3;
const START_OF_DAY = "09:00";
const DAYS_UNTIL = { tomorrow: 1, nextWeek: 7 } as const;

/** The start of tomorrow or of the same day next week, as clocks show it, such as "2099-01-06T09:00". */
export function toMorning(today: string, day: keyof typeof DAYS_UNTIL): string {
  return `${addDays(today, DAYS_UNTIL[day])}T${START_OF_DAY}`;
}
