import { automationRunMessages } from "~/messages/automationRuns";
import { inboxMessages } from "~/messages/inbox";
import { workItemMessages } from "~/messages/workItems";

interface InboxTexts {
  /** What to call an entry: its work item, page or intake request, or for a reminder what the user wrote. */
  nameSource(notification: InboxNotification): string;
  /** Says who did what. */
  describe(notification: InboxNotification): string;
}

/** What the notifications say in the language of the user. Each kind has its case in `describe()`. */
export function useInboxTexts(): InboxTexts {
  const messages = useMessages(inboxMessages);
  const itemTexts = useMessages(workItemMessages);
  const runTexts = useMessages(automationRunMessages);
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

  function describeResult(
    actor: string,
    change: InboxNotification["change"],
    approval: InboxNotification["approval"],
  ): string {
    if (!approval) return describeChange(actor, change);
    const { approval_granted, approval_rejected } = messages.value.notifications;
    const say = change?.kind === "approval_rejected" ? approval_rejected : approval_granted;
    return say(actor, approval.fromStatus, approval.toStatus);
  }

  return {
    nameSource(notification) {
      const { item, page, reminder, intakeRequest } = notification;
      if (item) return nameWorkItem(item);
      if (intakeRequest) return intakeRequest.title;
      return page?.title ?? nameReminder(reminder ?? { note: "" });
    },
    describe(notification) {
      const { kind, actor: person, automation, page, comment, change } = notification;
      const { approval, dueDate, reminder, intakeRequest } = notification;
      const { notifications } = messages.value;
      const actor =
        person?.name ??
        automation?.ruleName ??
        (automation?.isHidden ? runTexts.value.hiddenActor : undefined) ??
        itemTexts.value.details.deletedUser;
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
        case "automation":
          return notifications.automation(actor);
        case "approval_requested":
          return approval
            ? notifications.approval_requested(actor, approval.fromStatus, approval.toStatus)
            : describeChange(actor, change);
        case "approval_decided":
          return describeResult(actor, change, approval);
        case "approval_invalidated":
          return approval
            ? notifications.approval_invalidated(actor, approval.fromStatus, approval.toStatus)
            : describeChange(actor, change);
        case "intake_message":
          return notifications.intake_message(actor);
        case "intake_decided":
          return notifications.intake_decided(actor, intakeRequest?.statusName ?? "");
        case "reminder":
          return describeSource(reminder?.source);
        default:
          return describeChange(actor, change);
      }
    },
  };
}
