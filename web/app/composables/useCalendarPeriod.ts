import { useIntervalFn, useNow } from "@vueuse/core";

import type { DaySpan } from "~/utils/civilDays";

interface CalendarPeriod {
  /** The day that it is for the user. */
  today: ComputedRef<string>;
  /** The days that the calendar is about. */
  period: ComputedRef<DaySpan>;
  /** The same days in whole weeks. */
  weeks: ComputedRef<string[][]>;
  /** From the first to the last of the days in `weeks`. */
  range: ComputedRef<DaySpan>;
  /** The day that the user is at. It is always in `weeks`. */
  activeDay: ComputedRef<string>;
  /** Goes to a day. When it is out of sight, the calendar shows its period, and the address names it. */
  goTo(day: string): Promise<void>;
  /** Shows the period before or after, or the present one. */
  step(step: -1 | 1): Promise<void>;
  goToToday(): Promise<void>;
  /** Shows the active day in a month or in a week. */
  changeScale(scale: CalendarScale): Promise<void>;
}

const MINUTE_MS = 60_000;

/**
 * What the calendar shows: the month or week around the day in `?date=`, or around today without one. Days are
 * those of the time zone of the user, and weeks begin as they like it.
 */
export function useCalendarPeriod(): CalendarPeriod {
  const route = useRoute();
  const router = useRouter();
  const { view, editView } = useWorkItemContext();
  const { preferences } = usePreferences();

  const now = useNow({ scheduler: (update) => useIntervalFn(update, MINUTE_MS) });
  const today = computed(() => readToday(now.value, preferences.value.timeZone));
  const namedDay = computed(() => {
    const { date } = route.query;
    return typeof date === "string" && isDay(date) ? date : today.value;
  });
  const firstWeekday = computed(() => preferences.value.firstWeekday);

  function findPeriodOf(day: string): DaySpan {
    return findPeriod(view.calendarScale, day, firstWeekday.value);
  }
  const period = computed(() => findPeriodOf(namedDay.value));
  const weeks = computed(() => listWeeks(period.value, firstWeekday.value));
  const range = computed(() => ({
    first: weeks.value[0]?.[0] ?? period.value.first,
    last: weeks.value.at(-1)?.at(-1) ?? period.value.last,
  }));

  const chosenDay = ref(namedDay.value);
  const activeDay = computed(() => {
    if (isInSpan(chosenDay.value, range.value)) return chosenDay.value;
    return isInSpan(today.value, period.value) ? today.value : period.value.first;
  });

  async function show(day: string): Promise<void> {
    const isPresent = isInSpan(today.value, findPeriodOf(day));
    await router.replace({ query: { ...route.query, date: isPresent ? undefined : day } });
  }

  return {
    today,
    period,
    weeks,
    range,
    activeDay,
    async goTo(day) {
      chosenDay.value = day;
      if (!isInSpan(day, range.value)) await show(day);
    },
    async step(step) {
      const target = findPeriodOf(movePeriod(view.calendarScale, period.value.first, step));
      chosenDay.value = isInSpan(today.value, target) ? today.value : target.first;
      await show(target.first);
    },
    async goToToday() {
      chosenDay.value = today.value;
      await show(today.value);
    },
    async changeScale(scale) {
      const day = activeDay.value;
      chosenDay.value = day;
      // The present period of one scale can be another one of the other.
      await router.replace({ query: { ...route.query, date: day } });
      editView({ calendarScale: scale });
    },
  };
}
