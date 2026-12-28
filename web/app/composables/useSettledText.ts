import { watchDebounced } from "@vueuse/core";

/** Longer than the pause between the repeats of a held key. */
const SETTLE_MS = 300;

/** What `read` returns once it stays the same, so that a live region says only the last of many quick changes. */
export function useSettledText(read: () => string | undefined): Readonly<Ref<string>> {
  const text = ref("");
  watchDebounced(
    read,
    (current) => {
      text.value = current ?? "";
    },
    { debounce: SETTLE_MS },
  );
  return readonly(text);
}
