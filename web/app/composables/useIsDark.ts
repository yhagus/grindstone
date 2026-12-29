import { usePreferredDark } from "@vueuse/core";

/** Whether the application is dark now, for what cannot take its colors from the tokens in main.css. */
export function useIsDark(): ComputedRef<boolean> {
  const { preferences } = usePreferences();
  const isSystemDark = usePreferredDark();
  return computed(() => {
    const { theme } = preferences.value;
    return theme === "system" ? isSystemDark.value : theme === "dark";
  });
}
