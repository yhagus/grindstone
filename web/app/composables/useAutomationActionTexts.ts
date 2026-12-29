import { automationMessages } from "~/messages/automations";

interface AutomationActionTexts {
  /** What an action of a rule does, with the names of the people but without the text of a comment. */
  describeAction(action: AutomationAction): string;
}

/** Puts the actions of automation rules into words, in the current language. */
export function useAutomationActionTexts(workspaceId: string): AutomationActionTexts {
  const messages = useMessages(automationMessages);
  const { nameOptions } = useAssignablePeople(workspaceId, () => undefined);

  function namePeople(userIds: readonly string[] = []): string {
    const names = nameOptions(userIds);
    return userIds.map((id) => names[id]).join(", ");
  }

  return {
    describeAction({ kind, userIds, days = 0 }) {
      const { assign, notify, comment, dueDate, unknownAction } = messages.value.summary;
      switch (kind) {
        case "assign":
          return assign(namePeople(userIds));
        case "notify":
          return notify(namePeople(userIds));
        case "comment":
          return comment;
        case "set_due_date":
          return dueDate(days);
        default:
          // The API can be newer than this build.
          return unknownAction;
      }
    },
  };
}
