/** The dialogs that a command can open, wherever their buttons are. */
export type FrameDialog = "commands" | "shortcuts" | "preferences" | "sidebar";

interface FrameDialogs {
  /** At most one is open, so that none covers another. */
  openDialog: Readonly<Ref<FrameDialog | undefined>>;
  /** Opens `dialog` in place of the one that is open. */
  showDialog(dialog: FrameDialog): void;
  closeDialog(): void;
  /** Whether `dialog` is open, for `v-model:open`. */
  useDialogModel(dialog: FrameDialog): WritableComputedRef<boolean>;
  /**
   * Gives the focus back to what had it before the first dialog opened. Listen to `closeAutoFocus` of
   * the content of each dialog with this.
   */
  returnFocus(event: Event): void;
}

export function useFrameDialogs(): FrameDialogs {
  const openDialog = useState<FrameDialog | undefined>("frame-dialog", () => undefined);
  const origin = useState<HTMLElement | undefined>("frame-dialog-origin", () => undefined);

  function showDialog(dialog: FrameDialog): void {
    const { activeElement } = document;
    if (!openDialog.value) {
      const hasFocus = activeElement instanceof HTMLElement && activeElement !== document.body;
      origin.value = hasFocus ? activeElement : undefined;
    }
    openDialog.value = dialog;
  }

  function closeDialog(): void {
    openDialog.value = undefined;
  }

  return {
    openDialog: readonly(openDialog),
    showDialog,
    closeDialog,
    useDialogModel: (dialog) =>
      computed({
        get: () => openDialog.value === dialog,
        set(isOpen) {
          if (isOpen) showDialog(dialog);
          else if (openDialog.value === dialog) closeDialog();
        },
      }),
    returnFocus(event) {
      // The dialog that took the place of this one has the focus.
      if (openDialog.value) return event.preventDefault();
      // Otherwise Reka UI knows the button that opened it.
      if (!origin.value?.isConnected) return;
      event.preventDefault();
      origin.value.focus();
    },
  };
}
