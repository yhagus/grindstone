import { useIntervalFn, useNow } from "@vueuse/core";

import type { DaySpan } from "~/utils/civilDays";

interface ShownPeriod {
  /** The day that it is for the user. */
  today: ComputedRef<string>;
  /** The day in the address, or today without one. */
  namedDay: ComputedRef<string>;
  /** The days around the named one that the layout is about. */
  period: ComputedRef<DaySpan>;
  /** Shows the period of a day. The address names the day unless that is the present period. */
  show(day: string): Promise<void>;
  /** Puts a day into the address, whatever the period is. */
  nameDay(day: string): Promise<void>;
}

const MINUTE_MS = 60_000;

/**
 * Which days a layout over time shows: the period around the day in `?date=`, or around today without one, so
 * that a saved view opens at today. Days are those of the time zone of the user.
 */
export function useShownPeriod(findPeriodOf: (day: string) => DaySpan): ShownPeriod {
  const route = useRoute();
  const router = useRouter();
  const { preferences } = usePreferences();

  const now = useNow({ scheduler: (update) => useIntervalFn(update, MINUTE_MS) });
  const today = computed(() => readToday(now.value, preferences.value.timeZone));
  const namedDay = computed(() => {
    const { date } = route.query;
    return typeof date === "string" && isDay(date) ? date : today.value;
  });

  async function setDay(day: string | undefined): Promise<void> {
    await router.replace({ query: { ...route.query, date: day } });
  }

  return {
    today,
    namedDay,
    period: computed(() => findPeriodOf(namedDay.value)),
    show: (day) => setDay(isInSpan(today.value, findPeriodOf(day)) ? undefined : day),
    nameDay: setDay,
  };
}
