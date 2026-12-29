interface Dates {
  /** A day without a time, such as "2026-12-31", which is the same in every time zone. */
  formatCalendarDate(day: string): string;
  /** The same with the day of the week, such as "Thursday, 31 Dec 2026". */
  formatWeekdayDate(day: string): string;
  /** The day of the week, such as "Thu" or "Thursday". */
  formatWeekday(day: string, style: "short" | "long"): string;
  /** The month of a day, such as "December 2026". */
  formatMonth(day: string): string;
  /** The month without its year, such as "Dec". */
  formatShortMonth(day: string): string;
  /** The day of a timestamp of the API, such as "31 Dec 2026". */
  formatDate(timestamp: string): string;
  /** The day and the time of a timestamp of the API, such as "31 Dec 2026, 18:05". */
  formatDateTime(timestamp: string): string;
  /** What clocks show, such as "2026-12-31T18:05", without a move to another time zone: "Thursday, 31 Dec 2026, 18:05". */
  formatLocalDateTime(localTime: string): string;
  /** A time of any day, such as "18:05". */
  formatTimeOfDay(timeOfDay: string): string;
  /** From one timestamp to another. The second has a day of its own only when that is another one. */
  formatDateTimeRange(from: string, to: string): string;
}

/** Writes dates in the language, the time zone and the formats of the user. */
export function useDates(): Dates {
  const { locale } = useLocale();
  const { preferences } = usePreferences();

  function formatDate(timestamp: string): string {
    const { dateFormat, timeZone } = preferences.value;
    return formatDay(new Date(timestamp), locale.value, dateFormat, timeZone);
  }

  function formatClock(timestamp: string): string {
    const { timeFormat, timeZone } = preferences.value;
    return formatTime(new Date(timestamp), locale.value, timeFormat, timeZone);
  }

  const formatDateTime = (timestamp: string): string =>
    `${formatDate(timestamp)}, ${formatClock(timestamp)}`;

  const formatCalendarDate = (day: string): string =>
    formatDay(new Date(day), locale.value, preferences.value.dateFormat, "UTC");
  const formatWeekday = (day: string, style: "short" | "long"): string =>
    formatCivilDay(day, locale.value, { weekday: style });

  const formatWeekdayDate = (day: string): string =>
    `${formatWeekday(day, "long")}, ${formatCalendarDate(day)}`;

  /** The clock of a local time, which is written as if it were UTC to keep it as it is. */
  function formatLocalClock(localTime: string): string {
    const { timeFormat } = preferences.value;
    return formatTime(new Date(`${localTime}Z`), locale.value, timeFormat, "UTC");
  }

  return {
    formatCalendarDate,
    formatWeekdayDate,
    formatWeekday,
    formatMonth: (day) => formatCivilDay(day, locale.value, { month: "long", year: "numeric" }),
    formatShortMonth: (day) => formatCivilDay(day, locale.value, { month: "short" }),
    formatDate,
    formatDateTime,
    formatLocalDateTime(localTime) {
      const day = localTime.slice(0, "2026-12-31".length);
      return `${formatWeekdayDate(day)}, ${formatLocalClock(localTime)}`;
    },
    formatTimeOfDay: (timeOfDay) => formatLocalClock(`2026-12-31T${timeOfDay}`),
    formatDateTimeRange(from, to) {
      const isOneDay = formatDate(from) === formatDate(to);
      return `${formatDateTime(from)} – ${isOneDay ? formatClock(to) : formatDateTime(to)}`;
    },
  };
}
