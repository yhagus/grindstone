import { useMediaQuery } from "@vueuse/core";

/** Whether controls have the size for a finger, as with the class `touch-target`. */
export function useHasLargeTargets(): ComputedRef<boolean> {
  return useMediaQuery("(width < 48rem), (pointer: coarse)");
}
