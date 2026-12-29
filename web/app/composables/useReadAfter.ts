/** The API needs a moment to do what is due. */
const DUE_MARGIN_MS = 2000;
/** How soon to ask again when that is not done yet, or when the clocks differ. */
const LATE_CHECK_MS = 15_000;
/** A timer of the browser holds no longer time. */
const LONGEST_TIMER_MS = 2 ** 31 - 1;

/**
 * Calls `read` once `findMoment()` has passed, for what no live message tells. It goes on asking until `read`
 * has brought a later moment, or none.
 */
export function useReadAfter(
  findMoment: () => string | undefined,
  read: () => Promise<unknown>,
): void {
  let timer: number | undefined;
  let isDisposed = false;

  function plan(): void {
    window.clearTimeout(timer);
    const moment = findMoment();
    if (!moment || isDisposed) return;
    const remaining = Date.parse(moment) - Date.now();
    const delay = remaining > 0 ? remaining + DUE_MARGIN_MS : LATE_CHECK_MS;
    timer = window.setTimeout(readAndPlan, Math.min(delay, LONGEST_TIMER_MS));
  }

  async function readAndPlan(): Promise<void> {
    await read();
    plan();
  }

  watch(findMoment, plan, { immediate: true });
  onScopeDispose(() => {
    isDisposed = true;
    window.clearTimeout(timer);
  });
}
