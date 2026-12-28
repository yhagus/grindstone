/**
 * A panel with a form in the place of its trigger, as `useInlinePanel()`. The form can come later than the
 * panel, once `isLoaded` says that it has what it needs. It then takes the focus that waits in the panel.
 */
export function useEditPanel(
  panel: Readonly<Ref<HTMLElement | null>>,
  trigger: Readonly<Ref<HTMLElement | null>>,
  isLoaded: () => boolean,
): ReturnType<typeof useInlinePanel> {
  watch(
    isLoaded,
    () => {
      if (panel.value && document.activeElement === panel.value) focusContent(panel.value);
    },
    { flush: "post" },
  );

  return useInlinePanel(panel, trigger, focusContent);
}

/** Leads to the form, or to the panel while there is none, which needs a `tabindex` for this. */
function focusContent(panel: HTMLElement): void {
  (panel.querySelector("input") ?? panel).focus();
}
