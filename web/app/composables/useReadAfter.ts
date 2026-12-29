import { useDocumentVisibility } from "@vueuse/core";

/** The API needs a moment to do what is due. */
const DUE_MARGIN_MS = 2000;
/** How soon to ask again when that is not done yet, or when the clocks differ. Each further pause is twice as long. */
const LATE_CHECK_MS = 15_000;
/** After these, which take a quarter of an hour, only another moment or the return of the user leads to a read. */
const MOST_LATE_CHECKS = 6;
/** A timer of the browser holds no longer time. */
const LONGEST_TIMER_MS = 2 ** 31 - 1;

/**
 * Calls `read` once `findMoment()` has passed, for what no live message tells. It asks again a few times until
 * `read` has brought a later moment, or none. In a tab that nobody sees it asks nothing, so use it beside
 * `useReadOnReturn()`, which reads what was missed there.
 */
export function useReadAfter(
  findMoment: () => string | undefined,
  read: () => Promise<unknown>,
): void {
  const visibility = useDocumentVisibility();
  let timer: number | undefined;
  let lateChecks = 0;
  let isDisposed = false;

  function plan(): void {
    window.clearTimeout(timer);
    const moment = findMoment();
    if (!moment || isDisposed || visibility.value === "hidden") return;
    const remaining = Date.parse(moment) - Date.now();
    if (remaining > 0) {
      timer = window.setTimeout(readAndPlan, Math.min(remaining + DUE_MARGIN_MS, LONGEST_TIMER_MS));
      return;
    }
    if (lateChecks === MOST_LATE_CHECKS) return;
    timer = window.setTimeout(readAndPlan, LATE_CHECK_MS * 2 ** lateChecks);
    lateChecks += 1;
  }

  async function readAndPlan(): Promise<void> {
    await read();
    plan();
  }

  watch(
    [findMoment, visibility],
    () => {
      lateChecks = 0;
      plan();
    },
    { immediate: true },
  );
  onScopeDispose(() => {
    isDisposed = true;
    window.clearTimeout(timer);
  });
}
