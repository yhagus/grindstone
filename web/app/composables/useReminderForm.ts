/** What the form for a reminder opens with. Without anything, it sets one that stands alone. */
export interface ReminderRequest {
  /** What a new reminder is about. */
  source?: ReminderSource;
  /** The reminder to change. */
  reminder?: Reminder;
}

/** Opens `<ReminderDialog>`, which every page of a workspace has. Input that is in it already stays. */
export function useReminderForm(): { openReminder(request?: ReminderRequest): void } {
  const request = useReminderRequest();
  const { showDialog } = useFrameDialogs();
  return {
    openReminder(asked = {}) {
      showDialog("reminder");
      // Another object each time, so that the same request counts again.
      request.value = { ...asked };
    },
  };
}

/** The last request, for the dialog that answers it. */
export function useReminderRequest(): Ref<ReminderRequest | undefined> {
  return useState<ReminderRequest | undefined>("reminder-request", () => undefined);
}

/** The reminder that the dialog set or changed last. The list of reminders watches it. */
export function useSavedReminder(): Ref<Reminder | undefined> {
  return useState<Reminder | undefined>("saved-reminder", () => undefined);
}
