import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

interface RecurringWorkItemTexts {
  /** The list with the way to it, also when it is in the Trash. */
  nameList(tree: WorkspaceTree, list: RecurringWorkItem["list"]): string;
  /** The pattern in words, such as "Every Monday and Thursday". */
  describeRecurrence(recurrence: Recurrence): string;
  /** The same with the time of day. */
  describeSchedule(schedule: RecurringWorkItem): string;
  /** The next date in the time zone of the schedule, or why there is none. */
  describeNext(schedule: RecurringWorkItem): string;
}

/** Writes in the current language when a schedule is due. */
export function useRecurringWorkItemTexts(): RecurringWorkItemTexts {
  const messages = useMessages(recurringWorkItemMessages);
  const { locale } = useLocale();
  const { namePlace } = useTreeNames();
  const { formatWeekday, formatLocalDateTime, formatTimeOfDay } = useDates();

  function nameWeekdays(weekdays: readonly string[] = []): string {
    const names = sortWeekdays(weekdays).map((weekday) =>
      formatWeekday(toWeekdayExample(weekday), "long"),
    );
    return new Intl.ListFormat(locale.value, { type: "conjunction" }).format(names);
  }

  function describeCustom({ unit, interval = 1, weekdays, day = 1 }: Recurrence): string {
    const { words } = messages.value;
    if (unit === "week") return words.everyWeeks(interval, nameWeekdays(weekdays));
    return unit === "month" ? words.everyMonths(interval, day) : words.everyDays(interval);
  }

  function describeRecurrence(recurrence: Recurrence): string {
    const { words } = messages.value;
    const { pattern, weekdays, day = 1, quarterMonth } = recurrence;
    switch (pattern) {
      case "daily":
        return words.daily;
      case "weekly":
        return words.weekly(nameWeekdays(weekdays));
      case "monthly":
        return words.monthly(day);
      case "quarterly":
        return words.quarterly(day, nameQuarterMonth(quarterMonth));
      case "custom":
        return describeCustom(recurrence);
    }
  }

  function nameQuarterMonth(quarterMonth: number | undefined): string {
    const { quarterMonths } = messages.value.words;
    if (quarterMonth === 2 || quarterMonth === 3) return quarterMonths[quarterMonth];
    return quarterMonths[1];
  }

  function nameList(tree: WorkspaceTree, { id, name, isAvailable }: RecurringWorkItem["list"]) {
    const entry = tree.find(id);
    if (entry) return namePlace(tree, entry);
    return isAvailable ? name : messages.value.trashedList(name);
  }

  return {
    nameList,
    describeRecurrence,
    describeSchedule: ({ recurrence, timeOfDay }) =>
      messages.value.words.at(describeRecurrence(recurrence), formatTimeOfDay(timeOfDay)),
    describeNext({ isPaused, next }) {
      if (next) return formatLocalDateTime(next.localTime);
      return isPaused ? messages.value.states.paused : messages.value.states.over;
    },
  };
}
