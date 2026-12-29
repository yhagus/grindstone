/** Writes durations in the language of the user. */
export function useDurations(): {
  /** Such as "1 hr 25 min", with seconds only when there are some. */
  formatDuration(seconds: number): string;
} {
  const { locale } = useLocale();

  function formatUnit(value: number, unit: "hour" | "minute" | "second"): string {
    return value.toLocaleString(locale.value, { style: "unit", unit, unitDisplay: "short" });
  }

  return {
    formatDuration(seconds) {
      const { hours, minutes, rest } = splitSeconds(seconds);
      const parts = [
        hours > 0 && formatUnit(hours, "hour"),
        minutes > 0 && formatUnit(minutes, "minute"),
        rest > 0 && formatUnit(rest, "second"),
      ].filter(Boolean);
      return parts.length > 0 ? parts.join(" ") : formatUnit(0, "minute");
    },
  };
}
