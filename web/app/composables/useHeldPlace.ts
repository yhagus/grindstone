import { useEventListener } from "@vueuse/core";

/** Marks what belongs to a place but is not inside it, such as the editor of a cell. */
export const PLACE_EDITOR = "data-place-editor";

/**
 * The key of the place that the user is at: the one with the focus or its open editor, or else the one of the
 * open work item. A layout keeps it where it is, although the work item may belong elsewhere since an edit.
 */
export function useHeldPlace(
  frame: Readonly<Ref<HTMLElement | null>>,
  openPlaceKey: () => string | undefined,
): ComputedRef<string | undefined> {
  const focusedKey = ref<string>();

  function followFocus(): void {
    const { activeElement } = document;
    // Another tab or window has the focus, and the user comes back to the same place.
    if (!document.hasFocus() || activeElement?.closest(`[${PLACE_EDITOR}]`)) return;
    const place = frame.value?.contains(activeElement)
      ? activeElement?.closest<HTMLElement>("[data-place]")
      : undefined;
    focusedKey.value = place?.dataset.place;
  }
  // The next element has the focus only after the event about the one before.
  useEventListener(document, ["focusin", "focusout"], () => setTimeout(followFocus));

  watch(
    openPlaceKey,
    (current, before) => {
      // The focus returns to the place of what was open.
      if (!current) focusedKey.value ??= before;
    },
    { flush: "sync" },
  );

  return computed(() => focusedKey.value ?? openPlaceKey());
}
