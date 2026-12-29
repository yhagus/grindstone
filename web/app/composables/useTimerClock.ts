import { createSharedComposable, useIntervalFn } from "@vueuse/core";

/** Often enough that no second is left out. */
const TICK_MS = 500;
/** The two clocks of the browser never differ by this much in a moment without a reason. */
const JUMP_MS = 2000;

/**
 * The moment of `performance.now()`, which goes on in short steps. Every timer on the page shares it. It only
 * moves what the user sees: the API alone measures time.
 */
export const useTimerClock = createSharedComposable((): Readonly<Ref<number>> => {
  const now = ref(performance.now());
  useIntervalFn(() => {
    now.value = performance.now();
  }, TICK_MS);
  return readonly(now);
});

/** How far the clock of the device is ahead of the one that nobody can set. */
function readDifference(): number {
  return Date.now() - performance.now();
}

/**
 * Calls `listener` after the device slept or its clock was set. `performance.now()` can stand still in the
 * meantime, so a running timer has to be read again.
 */
export function useClockJump(listener: () => void): void {
  const now = useTimerClock();
  let difference = readDifference();
  watch(now, () => {
    const current = readDifference();
    if (Math.abs(current - difference) < JUMP_MS) return;
    difference = current;
    listener();
  });
}
