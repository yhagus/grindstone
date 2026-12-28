import { moduleMessages } from "~/messages/modules";

/** Says in the current language when a module starts and is due, as far as it has these dates. */
export function useModulePeriod(): {
  describePeriod(module: Pick<Module, "startDate" | "dueDate">): string;
} {
  const messages = useMessages(moduleMessages);
  const { formatCalendarDate } = useDates();

  return {
    describePeriod({ startDate, dueDate }) {
      const { period, from, until, noDates } = messages.value;
      if (startDate && dueDate) {
        return period(formatCalendarDate(startDate), formatCalendarDate(dueDate));
      }
      if (startDate) return from(formatCalendarDate(startDate));
      return dueDate ? until(formatCalendarDate(dueDate)) : noDates;
    },
  };
}
