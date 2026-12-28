import { useIntervalFn, useNow } from "@vueuse/core";

const MINUTE_MS = 60_000;
/** The clock of the device can be ahead. This long after midnight, the day has changed for the API too. */
const CLOCK_MARGIN_MS = 30_000;

/**
 * Calls `reload` once another day begins for the user, at midnight or because they chose another time zone. The
 * live connection has no message about that, although what is due today is something else then.
 */
export function useDayChange(reload: () => Promise<unknown>): void {
  const { accountPreferences } = useNuxtApp().$settings;
  const { preferences } = usePreferences();

  const now = useNow({ scheduler: (update) => useIntervalFn(update, MINUTE_MS) });
  const timeZone = computed(() => preferences.value.timeZone);
  const today = computed(() =>
    readToday(new Date(now.value.getTime() - CLOCK_MARGIN_MS), timeZone.value),
  );

  watch([today, timeZone], async () => {
    // The API reckons with the time zone that the account has.
    await accountPreferences.save();
    await reload();
  });
}
