import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import type { ItemDates } from "~/utils/workItemSchedule";

/** Returns a function that writes the dates of a work item, or `undefined` for none. */
export function useItemDateTexts(): (dates: ItemDates) => string | undefined {
  const messages = useMessages(workItemScheduleMessages);
  const { formatCalendarDate } = useDates();

  return ({ startDate, dueDate }) => {
    if (startDate && dueDate) {
      return messages.value.span(formatCalendarDate(startDate), formatCalendarDate(dueDate));
    }
    if (startDate) return messages.value.start(formatCalendarDate(startDate));
    return dueDate ? messages.value.due(formatCalendarDate(dueDate)) : undefined;
  };
}
