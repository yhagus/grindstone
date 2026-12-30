/**
 * The dialogs that a command can open, wherever their buttons are. "leave" asks about unsaved edits.
 * "cycle-closure" closes the cycle of the page or transfers its unfinished work.
 * "move-item" moves the open work item, and "move-items" those chosen in a list, which "edit-items" changes. The same holds for the names
 * that start with a `WorkItemTask`. Open "tree" with `openTreeDialog()` of `useTreeDialog()`, which says what it is about,
 * and "create-work-item" with `openCreation()` of `useWorkItemCreation()`. "saved-view" is what
 * `<WorkItemViewDialog>` asks about the tabs of a list. "intake-form" asks who can use an intake form without an account.
 * "snooze" asks until when to set notifications aside.
 * Open "reminder" with `openReminder()` of `useReminderForm()`.
 */
export type FrameDialog =
  | "commands"
  | "shortcuts"
  | "preferences"
  | "sidebar"
  | "leave"
  | "tree"
  | "create-work-item"
  | "saved-view"
  | "intake-form"
  | "move-item"
  | "move-items"
  | "edit-items"
  | "cycle-closure"
  | "snooze"
  | "reminder"
  | `${WorkItemTask}-${"item" | "items"}`;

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
    // A dialog that is closing still has the focus, and `origin` is where it was before that one.
    if (!openDialog.value && !origin.value?.isConnected) {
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
      const element = origin.value;
      origin.value = undefined;
      // Nothing had the focus.
      if (!element) return;
      event.preventDefault();
      if (element.isConnected) element.focus();
      // It is gone, for example with the drawer that held it.
      else document.getElementById("main-content")?.focus({ preventScroll: true });
    },
  };
}
