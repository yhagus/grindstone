import type { TimeUnit } from "~/utils/timeChart";

interface ChartPeriod extends ReturnType<typeof useShownPeriod> {
  /** Names the period, such as "March 2026". */
  title: ComputedRef<string>;
  /** Shows the period before or after the present one. */
  step(direction: -1 | 1): Promise<void>;
}

/** Which week, month, quarter or year a chart over time shows, as the address says it. */
export function useChartPeriod(readUnit: () => TimeUnit): ChartPeriod {
  const { preferences } = usePreferences();
  const { formatMonth, formatCalendarDate } = useDates();
  const findPeriodOf = (day: string) =>
    findUnitSpan(readUnit(), day, preferences.value.firstWeekday);
  const shown = useShownPeriod(findPeriodOf);

  return {
    ...shown,
    title: computed(() => {
      const { first, last } = shown.period.value;
      switch (readUnit()) {
        case "month":
          return formatMonth(first);
        case "year":
          return first.slice(0, "2026".length);
        default:
          return `${formatCalendarDate(first)} – ${formatCalendarDate(last)}`;
      }
    }),
    async step(direction) {
      const { first, last } = shown.period.value;
      const day = direction === 1 ? addDays(last, 1) : findPeriodOf(addDays(first, -1)).first;
      await shown.show(day);
    },
  };
}
