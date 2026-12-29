import { reminderMessages } from "~/messages/reminders";

interface ReminderTexts {
  /** What to call a reminder: its note, or else what it is about. */
  nameReminder(reminder: Pick<Reminder, "note" | "source">): string;
  /** Says what the reminder is about, as far as the user may know that now. */
  describeSource(source: ReminderSource | undefined): string;
}

/** What reminders say in the language of the user. */
export function useReminderTexts(): ReminderTexts {
  const messages = useMessages(reminderMessages);

  return {
    nameReminder({ note, source }) {
      if (note) return note;
      if (source?.item) return nameWorkItem(source.item);
      return source?.page?.title ?? messages.value.about.nothing;
    },
    describeSource(source) {
      const { about } = messages.value;
      if (!source) return about.nothing;
      const isComment = source.kind === "comment";
      if (source.item) {
        const item = nameWorkItem(source.item);
        return isComment ? about.comment(item) : about.workItem(item);
      }
      if (source.page) {
        const { title } = source.page;
        return isComment ? about.commentOnPage(title) : about.page(title);
      }
      if (isComment) return about.unavailableComment;
      return source.kind === "page" ? about.unavailablePage : about.unavailableWorkItem;
    },
  };
}
