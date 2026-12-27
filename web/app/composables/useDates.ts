interface Dates {
  /** A day without a time, such as "2026-12-31", which is the same in every time zone. */
  formatCalendarDate(day: string): string;
  /** The day of a timestamp of the API, such as "31 Dec 2026". */
  formatDate(timestamp: string): string;
  /** The day and the time of a timestamp of the API, such as "31 Dec 2026, 18:05". */
  formatDateTime(timestamp: string): string;
}

/** Writes dates in the language, the time zone and the formats of the user. */
export function useDates(): Dates {
  const { locale } = useLocale();
  const { preferences } = usePreferences();

  function formatDate(timestamp: string): string {
    const { dateFormat, timeZone } = preferences.value;
    return formatDay(new Date(timestamp), locale.value, dateFormat, timeZone);
  }

  return {
    formatCalendarDate: (day) =>
      formatDay(new Date(day), locale.value, preferences.value.dateFormat, "UTC"),
    formatDate,
    formatDateTime(timestamp) {
      const { timeFormat, timeZone } = preferences.value;
      const time = formatTime(new Date(timestamp), locale.value, timeFormat, timeZone);
      return `${formatDate(timestamp)}, ${time}`;
    },
  };
}
