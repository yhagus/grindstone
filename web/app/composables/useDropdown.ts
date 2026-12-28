import { onClickOutside } from "@vueuse/core";

/** A dialog that opens from a dropdown stands outside it on the page, but belongs to it. */
const DIALOG = "[role=dialog], [data-slot=dialog-overlay]";

interface Dropdown {
  isExpanded: Ref<boolean>;
  /** Closes it and gives the focus to the toggle, because the content may have held it. */
  close(): void;
  /** Listen to `keydown.esc` of the container with this. */
  handleEscape(event: KeyboardEvent): void;
  /** Listen to `focusout` of the container with this. */
  handleFocusOut(event: FocusEvent): void;
}

/**
 * Opens and closes content that covers what follows it. It closes once the focus or the pointer goes
 * on from `container`, and when another page opens.
 */
export function useDropdown(
  container: Readonly<Ref<HTMLElement | null>>,
  toggle: Readonly<Ref<HTMLElement | null>>,
): Dropdown {
  const route = useRoute();
  const isExpanded = ref(false);

  function close(): void {
    if (!isExpanded.value) return;
    isExpanded.value = false;
    toggle.value?.focus();
  }

  function handleEscape(event: KeyboardEvent): void {
    if (!isExpanded.value) return;
    // An open work item beside it stays.
    event.preventDefault();
    close();
  }

  function handleFocusOut({ relatedTarget }: FocusEvent): void {
    if (!(relatedTarget instanceof Element) || relatedTarget.closest(DIALOG)) return;
    if (!container.value?.contains(relatedTarget)) isExpanded.value = false;
  }

  onClickOutside(
    container,
    () => {
      isExpanded.value = false;
    },
    { ignore: DIALOG.split(", ") },
  );
  watch(() => route.path, close);

  return { isExpanded, close, handleEscape, handleFocusOut };
}
