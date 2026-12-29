import { inboxMessages } from "~/messages/inbox";
import { workItemMessages } from "~/messages/workItems";

interface InboxTexts {
  /** What to call an entry: its work item or page, or for a reminder what the user wrote. */
  nameSource(notification: InboxNotification): string;
  /** Says who did what. */
  describe(notification: InboxNotification): string;
}

/** What the notifications say in the language of the user. Each kind has its case in `describe()`. */
export function useInboxTexts(): InboxTexts {
  const messages = useMessages(inboxMessages);
  const itemTexts = useMessages(workItemMessages);
  const { nameField } = useWorkItemFieldNames();
  const { formatCalendarDate } = useDates();
  const { nameReminder, describeSource } = useReminderTexts();

  /** Any change of a work item that the user follows, as its history says it. */
  function describeChange(actor: string, change: InboxNotification["change"]): string {
    const { notifications } = messages.value;
    const kinds: Partial<Record<string, string>> = itemTexts.value.history.kinds;
    const fields = change?.fields.map(({ key, name }) => name ?? nameField(key) ?? key) ?? [];
    if (change?.kind === "updated" && fields.length > 0) {
      return notifications.fields(actor, fields.join(", "));
    }
    return notifications.other(actor, kinds[change?.kind ?? ""] ?? kinds.updated ?? "");
  }

  return {
    nameSource(notification) {
      const { item, page, reminder } = notification;
      if (item) return nameWorkItem(item);
      return page?.title ?? nameReminder(reminder ?? { note: "" });
    },
    describe({ kind, actor: person, page, comment, change, dueDate, reminder }) {
      const { notifications } = messages.value;
      const actor = person?.name ?? itemTexts.value.details.deletedUser;
      switch (kind) {
        case "assigned_item":
          return notifications.assigned_item(actor);
        case "assigned_comment":
          return notifications.assigned_comment(actor);
        case "mention":
          if (comment) return notifications.mentionInComment(actor);
          // Nobody is known to have written what came from a template or an earlier version.
          if (page) return person ? notifications.mentionOnPage(actor) : notifications.mentioned;
          return notifications.mentionInDescription(actor);
        case "reply":
          return notifications.reply(actor);
        case "status":
          return change?.statusBefore && change.statusAfter
            ? notifications.status(actor, change.statusBefore, change.statusAfter)
            : describeChange(actor, change);
        case "due":
          return dueDate ? notifications.dueOn(formatCalendarDate(dueDate)) : notifications.due;
        case "reminder":
          return describeSource(reminder?.source);
        default:
          return describeChange(actor, change);
      }
    },
  };
}
