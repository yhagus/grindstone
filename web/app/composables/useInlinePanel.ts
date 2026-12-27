import { onKeyStroke } from "@vueuse/core";

interface InlinePanel {
  isOpen: Ref<boolean>;
  open(): Promise<void>;
  /** Closes it and gives the focus back to the trigger. */
  close(): Promise<void>;
}

/**
 * Opens a panel in the place of its trigger, and closes it again, also on Escape. `focusContent` moves
 * the focus into the open panel.
 */
export function useInlinePanel(
  panel: Readonly<Ref<HTMLElement | null>>,
  trigger: Readonly<Ref<HTMLElement | null>>,
  focusContent: (panel: HTMLElement) => void,
): InlinePanel {
  const isOpen = ref(false);

  async function open(): Promise<void> {
    isOpen.value = true;
    await nextTick();
    if (panel.value) focusContent(panel.value);
  }

  async function close(): Promise<void> {
    isOpen.value = false;
    await nextTick();
    trigger.value?.focus();
  }

  onKeyStroke(
    "Escape",
    (event) => {
      // A dialog around the panel stays open.
      event.preventDefault();
      void close();
    },
    { target: panel },
  );

  return { isOpen, open, close };
}
