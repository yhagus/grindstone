import { useMediaQuery } from "@vueuse/core";

/** Whether the screen is wide enough for the sidebar of a dashboard, from the same width as `md:`. */
export function useHasSidebar(): ComputedRef<boolean> {
  return useMediaQuery("(min-width: 48rem)");
}
